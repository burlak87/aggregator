package service

import (
	"reflect"
	"testing"
)

func TestMatchSkills(t *testing.T) {
	// пример из TASK-019: резюме [golang, postgresql, docker], вакансия [golang, redis, kafka]
	res := MatchSkills(
		[]string{"golang", "postgresql", "docker"},
		[]string{"golang", "redis", "kafka"},
	)
	if res.Score <= 0 {
		t.Errorf("score должен быть > 0, got %v", res.Score)
	}
	if !reflect.DeepEqual(res.MatchedSkills, []string{"golang"}) {
		t.Errorf("matched: ожидали [golang], got %v", res.MatchedSkills)
	}
	if !reflect.DeepEqual(res.MissingSkills, []string{"kafka", "redis"}) {
		t.Errorf("missing: ожидали [kafka redis], got %v", res.MissingSkills)
	}
	// 1 из 3 -> 33.3
	if res.Score < 33.0 || res.Score > 33.4 {
		t.Errorf("score: ожидали ~33.3, got %v", res.Score)
	}
}

func TestMatchSkillsSynonyms(t *testing.T) {
	// 'go' и 'postgres' нормализуются в golang/postgresql
	res := MatchSkills([]string{"Go", "Postgres", "K8s"}, []string{"golang", "postgresql", "kubernetes"})
	if res.Score != 100 {
		t.Errorf("синонимы должны давать 100%%, got %v (matched=%v)", res.Score, res.MatchedSkills)
	}
	if len(res.MissingSkills) != 0 {
		t.Errorf("missing должен быть пуст, got %v", res.MissingSkills)
	}
}

func TestMatchSkillsEmptyVacancy(t *testing.T) {
	res := MatchSkills([]string{"golang"}, nil)
	if res.Score != 0 || len(res.MatchedSkills) != 0 || len(res.MissingSkills) != 0 {
		t.Errorf("пустая вакансия -> нулевой результат, got %+v", res)
	}
}

func TestMatchSkillsFullMatch(t *testing.T) {
	res := MatchSkills([]string{"golang", "docker", "redis"}, []string{"golang", "docker"})
	if res.Score != 100 {
		t.Errorf("все навыки вакансии покрыты -> 100, got %v", res.Score)
	}
}
