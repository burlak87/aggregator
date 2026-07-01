package repository

import (
	"context"
	"testing"
)

func TestInterviewRepo(t *testing.T) {
	_, pool := newTestRepo(t)
	repo := NewInterviewRepo(pool)
	ctx := context.Background()

	var id string
	err := pool.QueryRow(ctx, `
		INSERT INTO interview_questions (company, stack, question_text, question_type, difficulty, asked_count)
		VALUES ('', 'inttest-stack', 'Что такое замыкание?', 'theory', 'middle', 5)
		RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM interview_questions WHERE stack = 'inttest-stack'`)
	})

	list, err := repo.List(ctx, QuestionFilter{Stack: "inttest-stack"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].QuestionText != "Что такое замыкание?" {
		t.Fatalf("unexpected list: %+v", list)
	}

	// Фильтр по сложности отсекает.
	if l, _ := repo.List(ctx, QuestionFilter{Stack: "inttest-stack", Difficulty: "senior"}); len(l) != 0 {
		t.Fatalf("difficulty filter failed: %+v", l)
	}

	// GetByID инкрементит asked_count.
	q, err := repo.GetByID(ctx, id)
	if err != nil || q == nil {
		t.Fatalf("GetByID: %v / %v", q, err)
	}
	q2, _ := repo.GetByID(ctx, id)
	if q2.AskedCount <= q.AskedCount {
		t.Fatalf("asked_count not incremented: %d -> %d", q.AskedCount, q2.AskedCount)
	}

	top, err := repo.Top(ctx, "inttest-stack", 5)
	if err != nil || len(top) != 1 {
		t.Fatalf("Top: %v / %+v", err, top)
	}
}
