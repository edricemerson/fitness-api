package app

import (
	"encoding/json"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/service"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ExerciseHandler struct {
	Service *service.ExerciseService
}

func NewExerciseHandler(s *service.ExerciseService) *ExerciseHandler {
	return &ExerciseHandler{Service: s}
}

// CreateExercise godoc
// @Summary Create Exercise
// @Description Create new exercise under a workout (must be owner)
// @Tags Exercises
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object true "Exercise Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /api/exercises [post]
func (h *ExerciseHandler) Create(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value("user_id")
	if userIDValue == nil {
		respondJSON(w, 401, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		respondJSON(w, 401, map[string]string{
			"message": "invalid user context",
		})
		return
	}

	var req struct {
		WorkoutID   int    `json:"workout_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, 400, map[string]string{"message": "invalid request"})
		return
	}

	exercise, err := h.Service.Create(userID, req.WorkoutID, req.Name, req.Description)
	if err != nil {
		respondJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}

	respondJSON(w, 201, map[string]interface{}{
		"message": "exercise created successfully",
		"data":    exercise,
	})
}

// DeleteExercise godoc
// @Summary Delete Exercise
// @Description Delete exercise if user is owner
// @Tags Exercises
// @Produce json
// @Security BearerAuth
// @Param id path int true "Exercise ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/exercises/{id} [delete]
func (h *ExerciseHandler) Delete(w http.ResponseWriter, r *http.Request) {

	userIDValue := r.Context().Value("user_id")
	if userIDValue == nil {
		respondJSON(w, 401, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	userID := userIDValue.(int)

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, _ := strconv.Atoi(idStr)

	exercise, err := h.Service.Delete(userID, id)
	if err != nil {
		respondJSON(w, 404, map[string]string{
			"message": "exercise not found",
		})
		return
	}

	respondJSON(w, 200, map[string]interface{}{
		"message": "exercise deleted successfully",
		"data":    exercise,
	})
}
