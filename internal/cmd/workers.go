package cmd

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"aggregator/internal/provider"
	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// RunWorkers поднимает фоновые сервисы внутри основного процесса:
//   - разбор Redis-очереди писем (доставка алертов о смене статуса и дайджестов);
//   - периодический backfill деталей для вакансий без описания (с переоценкой shadow);
//   - опциональный полный shadow-rescan (SHADOW_RESCAN=1);
//   - еженедельный email-дайджест новых вакансий.
//
// Всё опционально и деградирует мягко: без Redis/SMTP рассылка просто отключается.
func RunWorkers(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) error {
	jobs := repository.NewJobRepo(pool)
	users := repository.NewUserRepo(pool)
	sender := service.NewSMTPSender(cfg.SMTP)
	queue := service.NewMailQueue(rdb, sender)
	mailReady := rdb != nil && sender.Configured()
	var telegramSender service.Sender
	if cfg.TelegramBotToken != "" {
		tg, err := service.NewTelegramSender(cfg.TelegramBotToken)
		if err != nil {
			log.Printf("workers: telegram sender disabled: %v", err)
		} else {
			telegramSender = tg
		}
	}
	alertReady := rdb != nil && (mailReady || telegramSender != nil)

	// 1) Воркер очереди писем.
	if mailReady {
		go func() {
			if err := queue.Worker(ctx); err != nil {
				log.Printf("workers: mail queue worker: %v", err)
			}
		}()
	} else {
		log.Println("workers: рассылка писем отключена (нужны Redis и SMTP)")
	}

	aggWorker := service.NewAggregatorWorker(jobs, repository.NewSourceRepo(pool), rdb, parseStacks())

	// Опциональный AI-фолбэк извлечения навыков при backfill (AI_ENRICH_SKILLS=1).
	if os.Getenv("AI_ENRICH_SKILLS") == "1" {
		aiClient := provider.NewAIClient(provider.AIConfig{
			GeminiAPIKey: cfg.GeminiAPIKey,
			GroqAPIKey:   cfg.GroqAPIKey,
			ProxyURL:     cfg.ProxyURL,
		})
		if aiClient.Configured() {
			aggWorker.SkillExtract = service.NewAIFeatures(aiClient).ExtractSkills
			log.Println("workers: AI-извлечение навыков при backfill включено")
		} else {
			log.Println("workers: AI_ENRICH_SKILLS=1, но AI не настроен — пропускаем")
		}
	}

	shadowWorker := service.NewShadowWorker(jobs)

	// Автоотклики (Premium): создаём отклики по настройкам пользователей.
	// Отключаемо через AUTO_APPLY_ENABLED=0; скорость — AUTO_APPLY_INTERVAL (>=12s по ТЗ).
	var autoApply *service.AutoApplyService
	if os.Getenv("AUTO_APPLY_ENABLED") != "0" {
		autoApply = service.NewAutoApplyService(repository.NewAutoApplyRepo(pool), repository.NewSubscriptionRepo(pool))
		if d := workerDuration("AUTO_APPLY_INTERVAL", 12*time.Second); d > 0 {
			autoApply.ApplyInterval = d
		}
	}

	digest := service.NewWeeklyDigest(users, jobs, queue, cfg.FrontendURL)
	alerts := service.NewJobAlertService(users, repository.NewResumeRepo(pool), jobs, repository.NewSavedSearchRepo(pool), queue, telegramSender, rdb, cfg.FrontendURL, workerInt("ALERT_MATCH_THRESHOLD", 0))
	expiry := service.NewExpiryNotifier(repository.NewSubscriptionRepo(pool), queue, cfg.FrontendURL, workerDuration("EXPIRY_NOTICE_BEFORE", 72*time.Hour))

	maintInterval := workerDuration("WORKER_INTERVAL", time.Hour)
	digestInterval := workerDuration("WEEKLY_DIGEST_INTERVAL", 7*24*time.Hour)
	backfillBatch := workerInt("BACKFILL_BATCH", 100)
	fullRescan := os.Getenv("SHADOW_RESCAN") == "1"

	maintenance := func() {
		if n, err := aggWorker.BackfillDetails(ctx, backfillBatch); err != nil {
			log.Printf("workers: backfill: %v", err)
		} else if n > 0 {
			log.Printf("workers: backfilled %d vacancies", n)
		}
		// Полный rescan по запросу: на существующих данных без описаний он может
		// массово скрыть вакансии, поэтому по умолчанию выключен (shadow ставится
		// при вставке и при backfill).
		if fullRescan {
			if n, err := shadowWorker.Run(ctx); err != nil {
				log.Printf("workers: shadow rescan: %v", err)
			} else {
				log.Printf("workers: shadow rescan marked %d", n)
			}
		}
		// Автоотклики по настройкам пользователей (квота ≤200/день на пользователя).
		if autoApply != nil {
			if n, err := autoApply.RunAll(ctx); err != nil {
				log.Printf("workers: auto-apply: %v", err)
			} else if n > 0 {
				log.Printf("workers: auto-apply created %d applications", n)
			}
		}
		// Триггерные алерты о свежих подходящих вакансиях (нужны Redis + SMTP и/или Telegram).
		if alertReady {
			if n, err := alerts.RunOnce(ctx); err != nil {
				log.Printf("workers: job alerts: %v", err)
			} else if n > 0 {
				log.Printf("workers: job alerts sent %d", n)
			}
		}
		if mailReady {
			// Уведомления о скором истечении Premium (критерий #4 TASK-037).
			if n, err := expiry.Run(ctx); err != nil {
				log.Printf("workers: expiry notice: %v", err)
			} else if n > 0 {
				log.Printf("workers: premium expiry notices sent %d", n)
			}
		}
	}

	// Первый прогон вскоре после старта — чтобы данные начали наполняться без ожидания тика.
	go func() {
		select {
		case <-ctx.Done():
		case <-time.After(30 * time.Second):
			maintenance()
		}
	}()

	maint := time.NewTicker(maintInterval)
	defer maint.Stop()
	weekly := time.NewTicker(digestInterval)
	defer weekly.Stop()

	log.Printf("workers: started, maint=%s, digest=%s, backfill_batch=%d, mail=%v",
		maintInterval, digestInterval, backfillBatch, mailReady)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-maint.C:
			maintenance()
		case <-weekly.C:
			if !mailReady {
				continue
			}
			if n, err := digest.Run(ctx); err != nil {
				log.Printf("workers: weekly digest: %v", err)
			} else {
				log.Printf("workers: weekly digest queued %d emails", n)
			}
		}
	}
}

func workerDuration(env string, def time.Duration) time.Duration {
	if v := os.Getenv(env); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return def
}

func workerInt(env string, def int) int {
	if v := os.Getenv(env); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}
