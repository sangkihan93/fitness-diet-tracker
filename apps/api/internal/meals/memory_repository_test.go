package meals

import (
	"context"
	"testing"
)

func TestInMemoryRepositoryCreate(t *testing.T) {
	repository := NewInMemoryRepository()

	input := MealLog{
		UserID:   "user-123",
		Name:     "Chicken Bowl",
		MealType: "dinner",
		Calories: 650,
		ProteinG: 45,
		CarbsG:   60,
		FatG:     22,
	}

	createdLog, err := repository.Create(context.Background(), input)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if createdLog.ID == "" {
		t.Fatal("expected ID to be assigned")
	}

	if createdLog.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be set")
	}

	if createdLog.EatenAt.IsZero() {
		t.Fatal("expected EatenAt to be set")
	}

	if createdLog.UserID != input.UserID {
		t.Errorf("expected user ID %q, got %q", input.UserID, createdLog.UserID)
	}

	if createdLog.Name != input.Name {
		t.Errorf("expected name %q, got %q", input.Name, createdLog.Name)
	}

	if createdLog.Calories != input.Calories {
		t.Errorf("expected calories %d, got %d", input.Calories, createdLog.Calories)
	}

	if createdLog.ProteinG != input.ProteinG {
		t.Errorf("expected protein %.1f, got %.1f", input.ProteinG, createdLog.ProteinG)
	}

	if createdLog.CarbsG != input.CarbsG {
		t.Errorf("expected carbs %.1f, got %.1f", input.CarbsG, createdLog.CarbsG)
	}

	if createdLog.FatG != input.FatG {
		t.Errorf("expected fat %.1f, got %.1f", input.FatG, createdLog.FatG)
	}
}

func TestInMemoryRepositoryFindByUserID(t *testing.T) {
	repository := NewInMemoryRepository()

	_, err := repository.Create(context.Background(), MealLog{
		UserID:   "user-123",
		Name:     "Chicken Bowl",
		MealType: "dinner",
		Calories: 650,
		ProteinG: 45,
		CarbsG:   60,
		FatG:     22,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repository.Create(context.Background(), MealLog{
		UserID:   "user-456",
		Name:     "Greek Yogurt Parfait",
		MealType: "breakfast",
		Calories: 350,
		ProteinG: 25,
		CarbsG:   40,
		FatG:     8,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	logs, err := repository.FindByUserID(context.Background(), "user-123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}

	if logs[0].UserID != "user-123" {
		t.Errorf("expected user ID %q, got %q", "user-123", logs[0].UserID)
	}

	if logs[0].Name != "Chicken Bowl" {
		t.Errorf("expected meal name %q, got %q", "Chicken Bowl", logs[0].Name)
	}
}

func TestInMemoryRepositoryFindByUserIDReturnsEmptyListWhenNoLogsMatch(t *testing.T) {
	repository := NewInMemoryRepository()

	_, err := repository.Create(context.Background(), MealLog{
		UserID:   "user-456",
		Name:     "Greek Yogurt Parfait",
		MealType: "breakfast",
		Calories: 350,
		ProteinG: 25,
		CarbsG:   40,
		FatG:     8,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	logs, err := repository.FindByUserID(context.Background(), "user-123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(logs) != 0 {
		t.Fatalf("expected 0 logs, got %d", len(logs))
	}
}
