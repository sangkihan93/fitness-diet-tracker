package meals

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type InMemoryRepository struct {
	mu     sync.Mutex
	logs   []MealLog
	nextID int
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		logs:   []MealLog{},
		nextID: 1,
	}
}

func (r *InMemoryRepository) Create(ctx context.Context, mealLog MealLog) (MealLog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()

	if mealLog.ID == "" {
		mealLog.ID = fmt.Sprintf("meal-%d", r.nextID)
		r.nextID++
	}

	if mealLog.CreatedAt.IsZero() {
		mealLog.CreatedAt = now
	}

	if mealLog.EatenAt.IsZero() {
		mealLog.EatenAt = now
	}

	r.logs = append(r.logs, mealLog)

	return mealLog, nil
}

func (r *InMemoryRepository) FindByUserID(ctx context.Context, userID string) ([]MealLog, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	matchingLogs := []MealLog{}

	for _, mealLog := range r.logs {
		if mealLog.UserID == userID {
			matchingLogs = append(matchingLogs, mealLog)
		}
	}

	return matchingLogs, nil
}
