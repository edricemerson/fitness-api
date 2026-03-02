package app

import (
	"encoding/json"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/service"
	"net/http"
)

type LogHandler struct {
	Service *service.LogService
}

// CreateLog godoc
// @Summary Create Exercise Log
// @Description Create a new exercise log for authenticated user (exercise must belong to user)
// @Tags Logs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object true "Log Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /api/logs [post]
func (h *LogHandler) Create(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value("user_id")
	if userIDValue == nil {
		respondJSON(w, 401, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	userID := userIDValue.(int)

	var req struct {
		ExerciseID int `json:"exercise_id"`
		SetCount   int `json:"set_count"`
		RepCount   int `json:"rep_count"`
		Weight     int `json:"weight"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, 400, map[string]string{"message": "invalid request"})
		return
	}

	logData, err := h.Service.Create(userID, req.ExerciseID, req.SetCount, req.RepCount, req.Weight)
	if err != nil {
		respondJSON(w, 403, map[string]string{"message": err.Error()})
		return
	}

	respondJSON(w, 201, map[string]interface{}{
		"message": "log created successfully",
		"data":    logData,
	})
}

// GetLogs godoc
// @Summary Get Exercise Logs
// @Description Retrieve all exercise logs of authenticated user
// @Tags Logs
// @Produce json
// @Security BearerAuth
// @Success 200 {array} entity.Log
// @Failure 401 {object} map[string]string
// @Router /api/logs [get]
func (h *LogHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value("user_id")
	if userIDValue == nil {
		respondJSON(w, 401, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	userID := userIDValue.(int)

	logs, err := h.Service.GetAll(userID)
	if err != nil {
		respondJSON(w, 500, map[string]string{
			"message": "failed to fetch logs",
		})
		return
	}

	respondJSON(w, 200, logs)
}
