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

// TASK-043: вакансия из TG-канала с упоминанием telegram НЕ помечается как shadow.
func TestShadowCheckerTelegramSourceNoFalsePositive(t *testing.T) {
	c := NewShadowChecker()

	res := c.CheckJob(repository.Job{
		Title:       "Senior Go Developer",
		Company:     "Acme",
		Description: "Удалённая работа. Подробности и отклик пишите нам в telegram: @acme_hr. Стек Go, PostgreSQL, опыт работы с распределёнными системами.",
		Salary:      300000,
		SourceType:  SourceTypeTelegram,
	})
	if res.IsShadow {
		t.Errorf("вакансия из TG-канала помечена как shadow: score=%d reason=%q", res.Score, res.Reason)
	}
}

// website-источник с тем же текстом получает штраф за «связь через мессенджер».
func TestShadowCheckerTelegramOnWebsiteScored(t *testing.T) {
	c := NewShadowChecker()

	web := c.CheckJob(repository.Job{
		Title: "Job", Company: "", Description: "пишите в telegram", Salary: 0, SourceType: SourceTypeWebsite,
	})
	tg := c.CheckJob(repository.Job{
		Title: "Job", Company: "", Description: "пишите в telegram", Salary: 0, SourceType: SourceTypeTelegram,
	})
	if web.Score <= tg.Score {
		t.Errorf("website должен набирать больше очков за мессенджер: web=%d tg=%d", web.Score, tg.Score)
	}
}

// TASK-043: пустой title + русские скам-фразы помечается как shadow.
func TestShadowCheckerRussianScamMarked(t *testing.T) {
	c := NewShadowChecker()

	res := c.CheckJob(repository.Job{
		Title:       "Работа",
		Company:     "",
		Description: "лёгкий заработок, без опыта от 5000 рублей в день, гарантированный доход",
		Salary:      0,
		SourceType:  SourceTypeWebsite,
	})
	if !res.IsShadow {
		t.Errorf("русская скам-вакансия не помечена: score=%d reason=%q", res.Score, res.Reason)
	}
}
