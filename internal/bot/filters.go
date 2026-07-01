package bot

import "sync"

// ChatFilter — выбранные пользователем в боте фильтры выдачи (per-chat).
type ChatFilter struct {
	Market     string // cis | global
	WorkFormat string // remote | office
}

// filterStore хранит выбранные фильтры по chat_id в памяти процесса.
// Потокобезопасен. Для multi-instance можно заменить на Redis-реализацию.
type filterStore struct {
	mu sync.RWMutex
	m  map[int64]ChatFilter
}

func newFilterStore() *filterStore {
	return &filterStore{m: make(map[int64]ChatFilter)}
}

func (s *filterStore) get(chatID int64) ChatFilter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[chatID]
}

func (s *filterStore) setMarket(chatID int64, market string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.m[chatID]
	f.Market = market
	s.m[chatID] = f
}

func (s *filterStore) setFormat(chatID int64, format string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.m[chatID]
	f.WorkFormat = format
	s.m[chatID] = f
}
