package app

import (
	"encoding/json"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/service"
	"net/http"
)

type UserHandler struct {
	Service *service.UserService
}

// Register godoc
// @Summary Register new user
// @Description Create a new user account
// @Tags Users
// @Accept json
// @Produce json
// @Param request body entity.UserRegisterRequest true "Register Data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /api/users/register [post]
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}

	var req entity.UserRegisterRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "All fields are required", 400)
		return
	}

	id, err := h.Service.Register(req)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "User registered successfully",
		"data": map[string]interface{}{
			"id":     id,
			"name":   req.Name,
			"email":  req.Email,
			"weight": req.Weight,
			"height": req.Height,
		},
	})
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags Users
// @Accept json
// @Produce json
// @Param request body entity.UserLoginRequest true "Login Data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/users/login [post]
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {

	var req entity.UserLoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}

	token, err := h.Service.Login(req)
	if err != nil {
		http.Error(w, "Invalid email or password", 401)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": token,
	})
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get authenticated user profile
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} entity.User
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/users [get]
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {

	userID := r.Context().Value("user_id").(int)

	result, err := h.Service.GetProfileWithBMI(userID)
	if err != nil {
		http.Error(w, "User not found", 404)
		return
	}

	json.NewEncoder(w).Encode(result)
}
