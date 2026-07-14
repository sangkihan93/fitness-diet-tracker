package meals

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

type createMealLogRequest struct {
	UserID   string  `json:"user_id"`
	Name     string  `json:"name"`
	MealType string  `json:"meal_type"`
	Calories int     `json:"calories"`
	ProteinG float64 `json:"protein_g"`
	CarbsG   float64 `json:"carbs_g"`
	FatG     float64 `json:"fat_g"`
	Notes    string  `json:"notes,omitempty"`
}

func (h *Handler) CreateMealLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload createMealLogRequest
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	mealLog := MealLog{
		UserID:   payload.UserID,
		Name:     payload.Name,
		MealType: payload.MealType,
		Calories: payload.Calories,
		ProteinG: payload.ProteinG,
		CarbsG:   payload.CarbsG,
		FatG:     payload.FatG,
		Notes:    payload.Notes,
	}

	createdMealLog, err := h.service.CreateMealLog(r.Context(), mealLog)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdMealLog); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) FindMealLogsByUserID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")

	mealLogs, err := h.service.FindMealLogsByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(mealLogs); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
