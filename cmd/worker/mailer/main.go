package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/joho/godotenv"
)

func main() {
	test := flag.Bool("test", false, "отправить тестовое письмо и выйти")
	to := flag.String("to", "", "получатель тестового письма (по умолчанию SMTP_FROM)")
	weekly := flag.Bool("weekly", false, "поставить еженедельную подборку в очередь и выйти")
	weeklyTG := flag.Bool("weekly-telegram", false, "разослать еженедельную подборку в Telegram и выйти")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	sender := service.NewSMTPSender(cfg.SMTP)

	if *test {
		recipient := *to
		if recipient == "" {
			recipient = cfg.SMTP.From
		}
		if !sender.Configured() || recipient == "" {
			log.Fatal("SMTP не настроен: задайте SMTP_HOST/SMTP_FROM (и --to)")
		}
		err := sender.Send(service.Notification{
			Channel: "email",
			To:      recipient,
			Subject: "Job Aggregator — тестовое письмо",
			Body:    "<h2>Это тестовое письмо</h2><p>SMTP настроен корректно.</p>",
		})
		if err != nil {
			log.Fatalf("send test email: %v", err)
		}
		log.Printf("тестовое письмо отправлено на %s", recipient)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if *weeklyTG {
		if cfg.TelegramBotToken == "" {
			log.Fatal("TELEGRAM_BOT_TOKEN не задан — рассылка в Telegram невозможна")
		}
		tgSender, err := service.NewTelegramSender(cfg.TelegramBotToken)
		if err != nil {
			log.Fatalf("telegram sender: %v", err)
		}
		pool, err := db.NewClientPostgres(ctx, 5, *cfg)
		if err != nil {
			log.Fatalf("connect postgres: %v", err)
		}
		defer pool.Close()
		digest := service.NewTelegramDigest(repository.NewUserRepo(pool), repository.NewJobRepo(pool), tgSender, os.Getenv("APP_URL"))
		n, err := digest.Run(ctx)
		if err != nil {
			log.Fatalf("weekly telegram digest: %v", err)
		}
		log.Printf("еженедельная подборка в Telegram: отправлено %d уведомлений", n)
		return
	}

	// Режим воркера: разбираем Redis-очередь писем.

	rdb, err := db.NewClientRedis(ctx, *cfg)
	if err != nil {
		log.Fatalf("redis required for mailer worker: %v", err)
	}
	defer rdb.Close()

	queue := service.NewMailQueue(rdb, sender)

	if *weekly {
		pool, err := db.NewClientPostgres(ctx, 5, *cfg)
		if err != nil {
			log.Fatalf("connect postgres: %v", err)
		}
		defer pool.Close()
		digest := service.NewWeeklyDigest(repository.NewUserRepo(pool), repository.NewJobRepo(pool), queue, os.Getenv("APP_URL"))
		n, err := digest.Run(ctx)
		if err != nil {
			log.Fatalf("weekly digest: %v", err)
		}
		log.Printf("еженедельная подборка: поставлено %d писем в очередь", n)
		return
	}

	if !sender.Configured() {
		log.Println("WARNING: SMTP не настроен — письма из очереди будут падать с ошибкой")
	}
	if err := queue.Worker(ctx); err != nil {
		log.Printf("mailer worker: %v", err)
		os.Exit(1)
	}
}
