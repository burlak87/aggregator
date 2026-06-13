package service

import (
	"context"
	"log"

	"aggregator/internal/repository"
)

// ShadowWorker сканирует вакансии в БД и помечает теневые (is_shadow=true),
// не удаляя их. Запускается как отдельный фоновый шаг после парсинга.
type ShadowWorker struct {
	repo    *repository.JobRepo
	checker *ShadowChecker
}

func NewShadowWorker(repo *repository.JobRepo) *ShadowWorker {
	return &ShadowWorker{repo: repo, checker: NewShadowChecker()}
}

// Run проверяет все вакансии и обновляет признак is_shadow.
// Возвращает количество помеченных теневыми.
func (w *ShadowWorker) Run(ctx context.Context) (int, error) {
	jobs, err := w.repo.ReadAll(ctx)
	if err != nil {
		return 0, err
	}

	marked := 0
	for _, j := range jobs {
		res := w.checker.CheckJob(j)
		if res.IsShadow == j.IsShadow {
			continue // состояние не изменилось — пропускаем запись
		}
		if err := w.repo.MarkShadow(ctx, j.ID, res.IsShadow, res.Reason); err != nil {
			log.Printf("shadow: mark id=%s err=%v", j.ID, err)
			continue
		}
		if res.IsShadow {
			marked++
		}
	}

	log.Printf("shadow: scanned %d vacancies, marked %d as shadow", len(jobs), marked)
	return marked, nil
}
