package app

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/service"

	"github.com/gorilla/mux"
)

type WorkoutHandler struct {
	Service *service.WorkoutService
}

func NewWorkoutHandler(service *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{Service: service}
}

// GetWorkouts godoc
// @Summary Get all workouts
// @Description Retrieve all workouts of authenticated user
// @Tags Workouts
// @Produce json
// @Security BearerAuth
// @Success 200 {array} entity.Workout
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/workouts [get]
func (h *WorkoutHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)

	workouts, err := h.Service.GetAll(userID)
	if err != nil {
		respondJSON(w, 500, map[string]string{
			"message": "internal server error",
		})
		return
	}

	respondJSON(w, 200, workouts)
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// GetWorkoutByID godoc
// @Summary Get workout by ID
// @Description Retrieve specific workout by ID (must belong to user)
// @Tags Workouts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Workout ID"
// @Success 200 {object} entity.Workout
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/workouts/{id} [get]
func (h *WorkoutHandler) GetByID(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)

	// extract ID manually
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		respondJSON(w, 400, map[string]string{
			"message": "invalid id",
		})
		return
	}

	id, err := strconv.Atoi(parts[3])
	if err != nil {
		respondJSON(w, 400, map[string]string{
			"message": "invalid id",
		})
		return
	}

	workout, err := h.Service.GetByID(userID, id)
	if err != nil {
		respondJSON(w, 404, map[string]string{
			"message": "workout not found",
		})
		return
	}

	respondJSON(w, 200, workout)
}

// CreateWorkout godoc
// @Summary Create workout
// @Description Create new workout for authenticated user
// @Tags Workouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body entity.Workout true "Workout Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /api/workouts [post]
func (h *WorkoutHandler) Create(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, 400, map[string]string{
			"message": "invalid request body",
		})
		return
	}

	workout, err := h.Service.Create(userID, req.Name, req.Description)
	if err != nil {
		respondJSON(w, 400, map[string]string{
			"message": err.Error(),
		})
		return
	}

	respondJSON(w, 201, map[string]interface{}{
		"message": "workout created successfully",
		"data":    workout,
	})
}

// UpdateWorkout godoc
// @Summary Update workout
// @Description Update workout (must be owner)
// @Tags Workouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Workout ID"
// @Param request body entity.Workout true "Workout Data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/workouts/{id} [put]
func (h *WorkoutHandler) Update(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, _ := strconv.Atoi(idStr)

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, 400, map[string]string{"message": "invalid request"})
		return
	}

	workout, err := h.Service.Update(userID, id, req.Name, req.Description)
	if err != nil {
		respondJSON(w, 404, map[string]string{"message": "workout not found"})
		return
	}

	respondJSON(w, 200, map[string]interface{}{
		"message": "workout updated successfully",
		"data":    workout,
	})
}

// DeleteWorkout godoc
// @Summary Delete workout
// @Description Delete workout and its exercises (must be owner)
// @Tags Workouts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Workout ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /api/workouts/{id} [delete]
func (h *WorkoutHandler) Delete(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	workout, err := h.Service.Delete(userID, id)
	if err != nil {
		respondJSON(w, 404, map[string]string{"message": "workout not found"})
		return
	}

	respondJSON(w, 200, map[string]interface{}{
		"message": "workout deleted successfully",
		"data":    workout,
	})
}
