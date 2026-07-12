package service

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"
	"net/mail"
	"net/smtp"
	"strings"

	"aggregator/pkg/config"
)

// SMTPSender отправляет письма через SMTP-сервер (реализует Sender).
type SMTPSender struct {
	cfg config.SMTPConfig
}

func NewSMTPSender(cfg config.SMTPConfig) *SMTPSender {
	return &SMTPSender{cfg: cfg}
}

// Configured сообщает, заданы ли SMTP-настройки.
func (s *SMTPSender) Configured() bool {
	return s.cfg.Host != "" && s.cfg.From != ""
}

func (s *SMTPSender) Send(n Notification) error {
	if !s.Configured() {
		return fmt.Errorf("smtp is not configured")
	}

	// Конверт (MAIL FROM) — только чистый адрес, без display-name.
	fromAddr, err := mail.ParseAddress(s.cfg.From)
	if err != nil {
		fromAddr = &mail.Address{Address: s.cfg.From}
	}

	msg := buildMIME(fromAddr, n.To, n.Subject, n.Body)
	addr := s.cfg.Host + ":" + s.cfg.Port

	var auth smtp.Auth
	if s.cfg.User != "" {
		auth = smtp.PlainAuth("", s.cfg.User, s.cfg.Password, s.cfg.Host)
	}
	return smtp.SendMail(addr, auth, fromAddr.Address, []string{n.To}, []byte(msg))
}

// buildMIME собирает HTML-письмо (RFC 5322 + MIME). Заголовки From/Subject
// корректно кодируются (RFC 2047) — допускают кириллицу/display-name.
func buildMIME(from *mail.Address, to, subject, htmlBody string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from.String())
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", subject))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	b.WriteString("\r\n")
	b.WriteString(htmlBody)
	return b.String()
}

// --- шаблоны писем ---

const (
	NotifWeeklyVacancies = "weekly_vacancies"
	NotifStatusChange    = "status_change"
	NotifFollowUp        = "follow_up"
	NotifPremiumExpiry   = "premium_expiry"
)

type VacancyBrief struct {
	Title   string
	Company string
	URL     string
}

var (
	tmplWeekly = template.Must(template.New("weekly").Parse(`
<h2>Новые вакансии для вас</h2>
<p>Подборка свежих вакансий по вашим фильтрам:</p>
<ul>
{{range .Vacancies}}<li><a href="{{.URL}}">{{.Title}}</a> — {{.Company}}</li>{{end}}
</ul>
<p><a href="{{.AppURL}}">Все вакансии</a></p>`))

	tmplStatus = template.Must(template.New("status").Parse(`
<h2>Статус отклика изменён</h2>
<p>Вакансия «{{.Title}}» ({{.Company}}) — новый статус: <b>{{.Status}}</b>.</p>`))

	tmplFollowUp = template.Must(template.New("followup").Parse(`
<h2>Напоминание о follow-up</h2>
<p>Вы откликнулись на «{{.Title}}» ({{.Company}}) {{.DaysAgo}} дн. назад. Возможно, стоит написать работодателю.</p>`))

	tmplExpiry = template.Must(template.New("expiry").Parse(`
<h2>Ваша подписка Premium скоро истечёт</h2>
<p>Premium-доступ заканчивается через {{.DaysLeft}} дн. Чтобы не потерять аналитику,
AI-инструменты и расширенные лимиты, продлите подписку.</p>
<p><a href="{{.AppURL}}/profile">Продлить Premium</a></p>`))
)

// RenderWeeklyVacancies формирует письмо со свежими вакансиями.
func RenderWeeklyVacancies(vacancies []VacancyBrief, appURL string) (subject, body string, err error) {
	var buf bytes.Buffer
	err = tmplWeekly.Execute(&buf, map[string]any{"Vacancies": vacancies, "AppURL": appURL})
	return "Новые вакансии на этой неделе", buf.String(), err
}

// RenderStatusChange формирует письмо о смене статуса отклика.
func RenderStatusChange(title, company, status string) (subject, body string, err error) {
	var buf bytes.Buffer
	err = tmplStatus.Execute(&buf, map[string]any{"Title": title, "Company": company, "Status": status})
	return "Статус вашего отклика изменён", buf.String(), err
}

// RenderFollowUp формирует письмо-напоминание о follow-up.
func RenderFollowUp(title, company string, daysAgo int) (subject, body string, err error) {
	var buf bytes.Buffer
	err = tmplFollowUp.Execute(&buf, map[string]any{"Title": title, "Company": company, "DaysAgo": daysAgo})
	return "Напоминание о follow-up", buf.String(), err
}

// RenderPremiumExpiry формирует письмо о скором истечении Premium.
func RenderPremiumExpiry(daysLeft int, appURL string) (subject, body string, err error) {
	var buf bytes.Buffer
	err = tmplExpiry.Execute(&buf, map[string]any{"DaysLeft": daysLeft, "AppURL": appURL})
	return "Ваша подписка Premium скоро истечёт", buf.String(), err
}
