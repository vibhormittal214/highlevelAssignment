package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/bankflow/backend/internal/middleware"
	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/services"
	"github.com/go-chi/chi/v5"
)

type ScheduleHandler struct {
	scheduleService *services.ScheduleService
}

func NewScheduleHandler(scheduleService *services.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{scheduleService: scheduleService}
}

func (h *ScheduleHandler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	schedules, err := h.scheduleService.ListSchedules(r.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(schedules)
}

func (h *ScheduleHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	var req models.CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
		return
	}

	scheduleID, err := h.scheduleService.CreateSchedule(r.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.ScheduleIDResponse{ScheduleID: scheduleID})
}

func (h *ScheduleHandler) CancelSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	scheduleID := chi.URLParam(r, "id")
	if scheduleID == "" {
		models.ErrNotFound.WriteJSON(w)
		return
	}

	err := h.scheduleService.CancelSchedule(r.Context(), scheduleID, userID)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Schedule cancelled successfully."})
}
