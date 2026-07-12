package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

	"aggregator/internal/repository"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const searchLimit = 5

// Bot — Telegram-бот поиска вакансий.
type Bot struct {
	api     *bot.Bot
	jobs    *repository.JobRepo
	users   *repository.UserRepo
	saved   *repository.SavedSearchRepo
	filters *filterStore
}

// New создаёт бота и регистрирует обработчики команд.
func New(token string, jobs *repository.JobRepo, users *repository.UserRepo, saved *repository.SavedSearchRepo) (*Bot, error) {
	b := &Bot{jobs: jobs, users: users, saved: saved, filters: newFilterStore()}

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
	api.RegisterHandler(bot.HandlerTypeMessageText, "/top", bot.MatchTypePrefix, b.handleTop)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/saved", bot.MatchTypePrefix, b.handleSaved)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/alerts", bot.MatchTypePrefix, b.handleSettings)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/filter", bot.MatchTypePrefix, b.handleFilter)
	api.RegisterHandler(bot.HandlerTypeMessageText, "/settings", bot.MatchTypePrefix, b.handleSettings)

	// Inline-кнопки: выбор фильтров и управление уведомлениями.
	api.RegisterHandler(bot.HandlerTypeCallbackQueryData, "market:", bot.MatchTypePrefix, b.handleMarketCallback)
	api.RegisterHandler(bot.HandlerTypeCallbackQueryData, "format:", bot.MatchTypePrefix, b.handleFormatCallback)
	api.RegisterHandler(bot.HandlerTypeCallbackQueryData, "notify:", bot.MatchTypePrefix, b.handleNotifyCallback)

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
		"• /top — лучшие вакансии по рейтингу\n" +
		"• /saved — сохранённые поиски и алерты\n" +
		"• /filter — выбрать фильтры\n" +
		"• /alerts — настройки уведомлений\n\n" +
		"Чтобы выдача стала персональной, привяжите Telegram к аккаунту на сайте (вход через Telegram)."
	b.send(ctx, update.Message.Chat.ID, text, nil)
}

func (b *Bot) handleSearch(ctx context.Context, _ *bot.Bot, update *models.Update) {
	stack := strings.TrimSpace(strings.TrimPrefix(update.Message.Text, "/search"))
	if stack == "" {
		b.send(ctx, update.Message.Chat.ID, "Укажите стек: /search golang", nil)
		return
	}

	chatID := update.Message.Chat.ID
	f := b.filters.get(chatID)
	market := f.Market
	if market == "" {
		market = b.marketForUser(ctx, update)
	}
	jobs, _, err := b.jobs.List(ctx, repository.ListParams{
		Stacks:     []string{stack},
		Market:     market,
		WorkFormat: f.WorkFormat,
		SortBy:     "published_at",
		Page:       1,
		PerPage:    searchLimit,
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

func (b *Bot) handleTop(ctx context.Context, _ *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	f := b.filters.get(chatID)
	market := f.Market
	if market == "" {
		market = b.marketForUser(ctx, update)
	}
	jobs, _, err := b.jobs.List(ctx, repository.ListParams{
		Market:     market,
		WorkFormat: f.WorkFormat,
		SortBy:     "rank",
		Page:       1,
		PerPage:    searchLimit,
	})
	if err != nil {
		b.send(ctx, chatID, "Не удалось загрузить топ вакансий.", nil)
		return
	}
	if len(jobs) == 0 {
		b.send(ctx, chatID, "Пока нет вакансий для текущих фильтров.", nil)
		return
	}
	for _, j := range jobs {
		text, markup := formatVacancyCard(j)
		b.send(ctx, chatID, text, markup)
	}
}

func (b *Bot) handleSaved(ctx context.Context, _ *bot.Bot, update *models.Update) {
	user := b.userByUpdate(ctx, update)
	if user == nil {
		b.send(ctx, update.Message.Chat.ID, "Привяжите аккаунт через вход по Telegram на сайте, чтобы видеть сохранённые поиски.", nil)
		return
	}
	searches, err := b.saved.ListByUser(ctx, user.ID)
	if err != nil {
		b.send(ctx, update.Message.Chat.ID, "Не удалось загрузить сохранённые поиски.", nil)
		return
	}
	if len(searches) == 0 {
		b.send(ctx, update.Message.Chat.ID, "Сохранённых поисков пока нет. Создайте фильтр на странице вакансий и нажмите «Подписаться на фильтр».", nil)
		return
	}
	var text strings.Builder
	text.WriteString("*Сохранённые поиски*\n")
	for i, s := range searches {
		if i >= 10 {
			break
		}
		tg := "Telegram выкл"
		if s.Telegram {
			tg = "Telegram вкл"
		}
		fmt.Fprintf(&text, "\n%d. %s\n%s · %s", i+1, escapeMD(s.Label), escapeMD(s.URL), tg)
	}
	b.send(ctx, update.Message.Chat.ID, text.String(), nil)
}

func (b *Bot) handleFilter(ctx context.Context, _ *bot.Bot, update *models.Update) {
	markup := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "СНГ", CallbackData: "market:cis"}, {Text: "Глобальный", CallbackData: "market:global"}},
			{{Text: "Удалёнка", CallbackData: "format:remote"}, {Text: "Офис", CallbackData: "format:office"}},
		},
	}
	b.send(ctx, update.Message.Chat.ID, filterSummary(b.filters.get(update.Message.Chat.ID)), markup)
}

// filterSummary описывает текущий выбор фильтров для подсказки пользователю.
func filterSummary(f ChatFilter) string {
	market := f.Market
	if market == "" {
		market = "по умолчанию"
	}
	format := f.WorkFormat
	if format == "" {
		format = "любой"
	}
	return "Текущие фильтры — рынок: " + market + ", формат: " + format +
		"\nВыберите фильтры (затем используйте /search <стек>):"
}

func (b *Bot) handleSettings(ctx context.Context, _ *bot.Bot, update *models.Update) {
	user := b.userByUpdate(ctx, update)
	if user == nil {
		b.send(ctx, update.Message.Chat.ID, "Привяжите аккаунт через вход по Telegram на сайте, чтобы менять настройки уведомлений.", nil)
		return
	}
	enabled := true
	if s, err := b.users.GetNotificationSettings(ctx, user.ID); err == nil {
		enabled = s.WeeklyVacancies
	}
	state := "включены ✅"
	if !enabled {
		state = "выключены ❌"
	}
	markup := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "Включить", CallbackData: "notify:on"}, {Text: "Отписаться", CallbackData: "notify:off"}},
		},
	}
	b.send(ctx, update.Message.Chat.ID, "Еженедельные уведомления о вакансиях: "+state, markup)
}

// handleMarketCallback сохраняет выбранный рынок для чата.
func (b *Bot) handleMarketCallback(ctx context.Context, _ *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil {
		return
	}
	market := strings.TrimPrefix(cq.Data, "market:")
	b.filters.setMarket(cq.Message.Message.Chat.ID, market)
	b.answerCallback(ctx, cq.ID, "Рынок: "+market)
}

// handleFormatCallback сохраняет выбранный формат работы для чата.
func (b *Bot) handleFormatCallback(ctx context.Context, _ *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil {
		return
	}
	format := strings.TrimPrefix(cq.Data, "format:")
	b.filters.setFormat(cq.Message.Message.Chat.ID, format)
	b.answerCallback(ctx, cq.ID, "Формат: "+format)
}

// handleNotifyCallback включает/выключает еженедельные уведомления привязанного пользователя.
func (b *Bot) handleNotifyCallback(ctx context.Context, _ *bot.Bot, update *models.Update) {
	cq := update.CallbackQuery
	if cq == nil {
		return
	}
	user := b.userByCallback(ctx, cq)
	if user == nil {
		b.answerCallback(ctx, cq.ID, "Сначала привяжите аккаунт через вход по Telegram на сайте.")
		return
	}
	settings, err := b.users.GetNotificationSettings(ctx, user.ID)
	if err != nil {
		b.answerCallback(ctx, cq.ID, "Не удалось получить настройки, попробуйте позже.")
		return
	}
	settings.WeeklyVacancies = strings.TrimPrefix(cq.Data, "notify:") == "on"
	if err := b.users.UpdateNotificationSettings(ctx, user.ID, settings); err != nil {
		b.answerCallback(ctx, cq.ID, "Не удалось сохранить настройки, попробуйте позже.")
		return
	}
	if settings.WeeklyVacancies {
		b.answerCallback(ctx, cq.ID, "Уведомления включены ✅")
	} else {
		b.answerCallback(ctx, cq.ID, "Вы отписались от уведомлений ❌")
	}
}

func (b *Bot) answerCallback(ctx context.Context, callbackID, text string) {
	_, err := b.api.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: callbackID,
		Text:            text,
	})
	if err != nil {
		log.Printf("telegram bot: answer callback error: %v", err)
	}
}

func (b *Bot) defaultHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	b.send(ctx, update.Message.Chat.ID, "Неизвестная команда. Доступно: /start, /search, /top, /saved, /filter, /alerts", nil)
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

// userByCallback ищет привязанного пользователя по отправителю callback-запроса.
func (b *Bot) userByCallback(ctx context.Context, cq *models.CallbackQuery) *userRef {
	u, err := b.users.GetByTelegramID(ctx, cq.From.ID)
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
