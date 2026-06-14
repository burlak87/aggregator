package bot

import (
	"context"
	"log"
	"strings"

	"aggregator/internal/repository"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const searchLimit = 5

// Bot — Telegram-бот поиска вакансий.
type Bot struct {
	api   *bot.Bot
	jobs  *repository.JobRepo
	users *repository.UserRepo
}

// New создаёт бота и регистрирует обработчики команд.
func New(token string, jobs *repository.JobRepo, users *repository.UserRepo) (*Bot, error) {
	b := &Bot{jobs: jobs, users: users}

	opts := []bot.Option{
		bot.WithDefaultHandler(b.defaultHandler),
	}
	api, err := bot.New(token, opts...)
	if err != nil {
		return nil, err
	}
	b.api = api

	api.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypePrefix, b.handleStart)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/search", bot.MatchTypePrefix, b.handleSearch)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/filter", bot.MatchTypePrefix, b.handleFilter)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/settings", bot.MatchTypePrefix, b.handleSettings)

	return b, nil
}

// Start запускает long-polling до отмены контекста.
func (b *Bot) Start(ctx context.Context) {
	log.Println("telegram bot: started")
	b.api.Start(ctx)
	log.Println("telegram bot: stopped")
}

func (b *Bot) handleStart(ctx context.Context, _ *bot.Bot, update *models.Update) {
	text := "👋 Привет! Я бот-агрегатор вакансий.\n\n" +
		"• /search <стек> — поиск вакансий (например, /search golang)\n" +
		"• /filter — выбрать фильтры\n" +
		"• /settings — настройки уведомлений\n\n" +
		"Чтобы выдача стала персональной, привяжите Telegram к аккаунту на сайте (вход через Telegram)."
	b.send(ctx, update.Message.Chat.ID, text, nil)
}

func (b *Bot) handleSearch(ctx context.Context, _ *bot.Bot, update *models.Update) {
	stack := strings.TrimSpace(strings.TrimPrefix(update.Message.Text, "/search"))
	if stack == "" {
		b.send(ctx, update.Message.Chat.ID, "Укажите стек: /search golang", nil)
		return
	}

	market := b.marketForUser(ctx, update)
	jobs, _, err := b.jobs.List(ctx, repository.ListParams{
		Stacks:  []string{stack},
		Market:  market,
		SortBy:  "published_at",
		Page:    1,
		PerPage: searchLimit,
	})
	if err != nil {
		b.send(ctx, update.Message.Chat.ID, "Ошибка поиска, попробуйте позже.", nil)
		return
	}
	if len(jobs) == 0 {
		b.send(ctx, update.Message.Chat.ID, "По запросу «"+stack+"» ничего не найдено.", nil)
		return
	}

	for _, j := range jobs {
		text, markup := formatVacancyCard(j)
		b.send(ctx, update.Message.Chat.ID, text, markup)
	}
}

func (b *Bot) handleFilter(ctx context.Context, _ *bot.Bot, update *models.Update) {
	markup := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "СНГ", CallbackData: "market:cis"}, {Text: "Глобальный", CallbackData: "market:global"}},
			{{Text: "Удалёнка", CallbackData: "format:remote"}, {Text: "Офис", CallbackData: "format:office"}},
		},
	}
	b.send(ctx, update.Message.Chat.ID, "Выберите фильтры (затем используйте /search <стек>):", markup)
}

func (b *Bot) handleSettings(ctx context.Context, _ *bot.Bot, update *models.Update) {
	user := b.userByUpdate(ctx, update)
	if user == nil {
		b.send(ctx, update.Message.Chat.ID, "Привяжите аккаунт через вход по Telegram на сайте, чтобы менять настройки уведомлений.", nil)
		return
	}
	b.send(ctx, update.Message.Chat.ID, "Настройки уведомлений доступны в профиле на сайте. (Здесь появится управление подписками.)", nil)
}

func (b *Bot) defaultHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	b.send(ctx, update.Message.Chat.ID, "Неизвестная команда. Доступно: /start, /search, /filter, /settings", nil)
}

// marketForUser возвращает рынок для выдачи: персональный для привязанного
// пользователя, иначе cis по умолчанию.
func (b *Bot) marketForUser(ctx context.Context, update *models.Update) string {
	if u := b.userByUpdate(ctx, update); u != nil {
		// персонализация: зарегистрированным показываем по их предпочтению
		// (market_preference появится в профиле; пока cis)
		return "cis"
	}
	return "cis"
}

// userByUpdate ищет привязанного пользователя по telegram_id отправителя.
func (b *Bot) userByUpdate(ctx context.Context, update *models.Update) *userRef {
	if update.Message == nil || update.Message.From == nil {
		return nil
	}
	u, err := b.users.GetByTelegramID(ctx, update.Message.From.ID)
	if err != nil || u == nil {
		return nil
	}
	return &userRef{ID: u.ID}
}

type userRef struct{ ID string }

func (b *Bot) send(ctx context.Context, chatID int64, text string, markup *models.InlineKeyboardMarkup) {
	params := &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeMarkdown,
	}
	if markup != nil {
		params.ReplyMarkup = markup
	}
	if _, err := b.api.SendMessage(ctx, params); err != nil {
		log.Printf("telegram bot: send error: %v", err)
	}
}
