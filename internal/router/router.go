package router

import (
	"net/http"
	"os"
	"strings"

	"aggregator/internal/handler"
	"aggregator/internal/provider"
	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Deps — зависимости, нужные для сборки роутера.
type Deps struct {
	Pool      *pgxpool.Pool
	Redis     *redis.Client
	JWTSecret string
	BotToken  string
	Config    *config.Config
}

// New собирает gin-движок: middleware (Logger, Recovery, CORS), health-check
// и все HTTP-маршруты (auth, vacancies, applications).
func New(d Deps) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), cors.New(corsConfig()))

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	handler.NewReadinessHandler(d.Pool, d.Redis, d.Config, d.JWTSecret).RegisterRoutes(engine)

	authService := service.NewAuthService(repository.NewUserRepo(d.Pool), d.JWTSecret, d.BotToken)
	handler.NewAuthHandler(authService).RegisterRoutes(engine)

	if d.Config != nil {
		handler.NewOAuthHandler(authService, d.Config).RegisterRoutes(engine)
	}

	subRepo := repository.NewSubscriptionRepo(d.Pool)

	jobRepo := repository.NewJobRepo(d.Pool)
	sourceRepo := repository.NewSourceRepo(d.Pool)
	handler.NewVacancyHandler(service.NewRestService(jobRepo)).RegisterRoutes(engine,
		handler.OptionalAuth(authService),
		handler.CheckDailyLimit(d.Redis, subRepo, handler.DailyViewLimit()),
	)
	handler.NewSourceHandler(sourceRepo).RegisterRoutes(engine)

	appRepo := repository.NewApplicationRepo(d.Pool)
	userRepo := repository.NewUserRepo(d.Pool)
	var appNotifier *service.ApplicationNotifier
	if d.Config != nil {
		mailSender := service.NewSMTPSender(d.Config.SMTP)
		mailQueue := service.NewMailQueue(d.Redis, mailSender)
		appNotifier = service.NewApplicationNotifier(userRepo, appRepo, mailQueue, d.Config.FrontendURL)
	}
	calendarBaseURL := ""
	if d.Config != nil {
		calendarBaseURL = d.Config.OAuthRedirectBase
	}
	handler.NewApplicationHandler(appRepo, userRepo, authService, appNotifier, calendarBaseURL).RegisterRoutes(engine)

	resumeRepo := repository.NewResumeRepo(d.Pool)
	handler.NewResumeHandler(resumeRepo, authService, os.Getenv("RESUME_STORAGE_PATH")).RegisterRoutes(engine)

	handler.NewMatchHandler(jobRepo, resumeRepo, authService).RegisterRoutes(engine)

	handler.NewAnalyticsHandler(repository.NewAnalyticsRepo(d.Pool), d.Redis, authService, subRepo).RegisterRoutes(engine)

	handler.NewUserHandler(repository.NewUserRepo(d.Pool), subRepo, repository.NewSavedSearchRepo(d.Pool), repository.NewAchievementRepo(d.Pool), authService).RegisterRoutes(engine)

	// Автоотклики (Premium): настройки, ручной запуск, автозаполнение анкеты.
	autoApplyRepo := repository.NewAutoApplyRepo(d.Pool)
	autoApplySvc := service.NewAutoApplyService(autoApplyRepo, subRepo)
	handler.NewAutoApplyHandler(autoApplySvc, autoApplyRepo, jobRepo, repository.NewUserRepo(d.Pool), authService, subRepo).RegisterRoutes(engine)

	if d.Config != nil {
		paymentSvc := service.NewPaymentService(
			d.Config.YooMoney,
			repository.NewUserRepo(d.Pool),
			subRepo,
			repository.NewPaymentRepo(d.Pool),
		)
		handler.NewYooMoneyHandler(paymentSvc, d.Config.YooMoney.AdminToken).RegisterRoutes(engine)
	}

	if d.Config != nil {
		aiClient := provider.NewAIClient(provider.AIConfig{
			GeminiAPIKey: d.Config.GeminiAPIKey,
			GroqAPIKey:   d.Config.GroqAPIKey,
			ProxyURL:     d.Config.ProxyURL,
		})
		aiFeatures := service.NewAIFeatures(aiClient)
		handler.NewAIHandler(aiFeatures, jobRepo, resumeRepo, repository.NewResumeAdaptationRepo(d.Pool), repository.NewApplicationRepo(d.Pool), authService, subRepo, d.Redis, os.Getenv("RESUME_STORAGE_PATH")).RegisterRoutes(engine)
		handler.NewInterviewHandler(repository.NewInterviewRepo(d.Pool), aiFeatures, authService, subRepo).RegisterRoutes(engine)
	}

	return engine
}

// corsConfig разрешает запросы с frontend origin (CORS_ORIGINS, через запятую).
func corsConfig() cors.Config {
	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173"
	}

	c := cors.DefaultConfig()
	c.AllowOrigins = strings.Split(origins, ",")
	c.AllowHeaders = append(c.AllowHeaders, "Authorization")
	c.AllowCredentials = true
	return c
}
