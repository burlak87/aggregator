package service

import (
	"context"
	"fmt"
	"strings"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

// statusLabels — человекочитаемые названия статусов отклика для писем.
var statusLabels = map[string]string{
	models.StatusSent:      "Отправлено",
	models.StatusViewed:    "Просмотрено",
	models.StatusInterview: "Собеседование",
	models.StatusOffer:     "Оффер",
	models.StatusRejected:  "Отклонено",
}

func statusLabel(status string) string {
	if l, ok := statusLabels[status]; ok {
		return l
	}
	return status
}

// ApplicationNotifier шлёт пользователю письмо при смене статуса отклика в трекере.
// Зависимости опциональны: при nil-получателе уведомления тихо отключены, поэтому
// вызов безопасен и при незаданных Redis/SMTP.
type ApplicationNotifier struct {
	users  *repository.UserRepo
	apps   *repository.ApplicationRepo
	queue  *MailQueue
	appURL string
}

func NewApplicationNotifier(users *repository.UserRepo, apps *repository.ApplicationRepo, queue *MailQueue, appURL string) *ApplicationNotifier {
	return &ApplicationNotifier{users: users, apps: apps, queue: queue, appURL: appURL}
}

// NotifyStatusChange ставит письмо в очередь, уважая настройку StatusChange
// пользователя и наличие email. Best-effort: вызывается вне HTTP-пути.
func (n *ApplicationNotifier) NotifyStatusChange(ctx context.Context, userID, appID, newStatus string) error {
	if n == nil || n.queue == nil || n.users == nil || n.apps == nil {
		return nil
	}

	settings, err := n.users.GetNotificationSettings(ctx, userID)
	if err != nil {
		return err
	}
	if !settings.StatusChange {
		return nil // пользователь отписался от уведомлений о смене статуса
	}

	user, err := n.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil || strings.TrimSpace(user.Email) == "" {
		return nil // некуда слать (например, telegram-only аккаунт)
	}

	view, err := n.apps.GetByIDWithVacancy(ctx, userID, appID)
	if err != nil {
		return err
	}
	if view == nil {
		return nil
	}

	return n.queue.Enqueue(ctx, statusChangeEmail(n.appURL, user.Email, view, newStatus))
}

// statusChangeEmail собирает письмо об изменении статуса (чистая функция — тестируется без БД).
func statusChangeEmail(appURL, to string, v *repository.ApplicationView, status string) Notification {
	title := strings.TrimSpace(v.VacancyTitle)
	if title == "" {
		title = "вакансия"
	}

	subject := fmt.Sprintf("Статус отклика обновлён: %s", statusLabel(status))

	var b strings.Builder
	b.WriteString("<h2>Статус отклика изменён</h2>")
	fmt.Fprintf(&b, "<p>Вакансия: <b>%s</b>", title)
	if c := strings.TrimSpace(v.VacancyCompany); c != "" {
		fmt.Fprintf(&b, " — %s", c)
	}
	b.WriteString("</p>")
	fmt.Fprintf(&b, "<p>Новый статус: <b>%s</b></p>", statusLabel(status))
	if appURL != "" {
		fmt.Fprintf(&b, `<p><a href="%s">Открыть трекер</a></p>`, appURL)
	}

	return Notification{Channel: "email", To: to, Subject: subject, Body: b.String()}
}
