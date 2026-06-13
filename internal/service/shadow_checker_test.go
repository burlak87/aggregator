package service

import (
	"testing"

	"aggregator/internal/repository"
)

func TestShadowCheckerFakeVacancy(t *testing.T) {
	c := NewShadowChecker()

	// нет компании + нет зарплаты + требование большого опыта + короткое описание
	res := c.CheckJob(repository.Job{
		Title:       "Менеджер",
		Company:     "",
		Description: "Требуется опыт от 5 лет.",
		Salary:      0,
	})
	if !res.IsShadow {
		t.Errorf("ожидали is_shadow=true, score=%d reason=%q", res.Score, res.Reason)
	}
}

func TestShadowCheckerRealVacancy(t *testing.T) {
	c := NewShadowChecker()

	res := c.CheckJob(repository.Job{
		Title:       "Senior Go Developer",
		Company:     "Acme Corp",
		Description: "Мы ищем опытного Go-разработчика для работы над высоконагруженными сервисами. Стек: Go, PostgreSQL, Kafka, Docker, Kubernetes. Полный соцпакет.",
		Salary:      300000,
	})
	if res.IsShadow {
		t.Errorf("нормальная вакансия помечена как shadow: score=%d reason=%q", res.Score, res.Reason)
	}
}

func TestShadowCheckerSuspiciousKeywords(t *testing.T) {
	c := NewShadowChecker()

	res := c.CheckJob(repository.Job{
		Title:       "Work from home",
		Company:     "Anon",
		Description: "easy money, 100% guaranteed income working from home just one hour a day!!!",
		Salary:      0,
	})
	if !res.IsShadow {
		t.Errorf("вакансия с подозрительными формулировками не помечена: score=%d", res.Score)
	}
}
