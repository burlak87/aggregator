package service

import "log"

// Notification — одно уведомление пользователю.
type Notification struct {
	Channel string // email | telegram
	To      string // адрес/идентификатор получателя
	Subject string
	Body    string
}

// Sender отправляет уведомления по каналу.
type Sender interface {
	Send(n Notification) error
}

// SenderService — диспетчер уведомлений. Пока логирует отправку;
// реальные транспорты (SMTP — TASK-021, Telegram — TASK-023) подключаются
// как реализации Sender по каналам.
type SenderService struct {
	transports map[string]Sender
}

func NewSenderService() *SenderService {
	return &SenderService{transports: map[string]Sender{}}
}

// Register привязывает транспорт к каналу (например, "email", "telegram").
func (s *SenderService) Register(channel string, sender Sender) {
	s.transports[channel] = sender
}

func (s *SenderService) Send(n Notification) error {
	if t, ok := s.transports[n.Channel]; ok {
		return t.Send(n)
	}
	// Нет зарегистрированного транспорта — логируем (заглушка до TASK-021/023).
	log.Printf("notification [%s] to=%s subject=%q (no transport registered)", n.Channel, n.To, n.Subject)
	return nil
}
