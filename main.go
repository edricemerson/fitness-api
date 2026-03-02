// @title Fitness API
// @version 1.0
// @description Fitness Tracking API
// @host localhost:8081
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	_ "ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/docs"

	httpSwagger "github.com/swaggo/http-swagger"

	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/app"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/repository"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/service"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/util"
)

func main() {

	// Load .env (local only)
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found")
	}

	// Init Database
	db, err := util.InitDB()
	if err != nil {
		log.Fatal("Failed to connect DB:", err)
	}
	defer db.Close()

	// Dependency Injection
	userRepo := &repository.UserRepository{DB: db}
	userService := &service.UserService{Repo: userRepo}
	userHandler := &app.UserHandler{Service: userService}

	workoutRepo := repository.NewWorkoutRepository(db)
	workoutService := &service.WorkoutService{Repo: workoutRepo}
	workoutHandler := &app.WorkoutHandler{Service: workoutService}

	exerciseRepo := repository.NewExerciseRepository(db)
	exerciseService := &service.ExerciseService{
		Repo:        exerciseRepo,
		WorkoutRepo: workoutRepo,
	}
	exerciseHandler := &app.ExerciseHandler{
		Service: exerciseService,
	}

	logRepo := repository.NewLogRepository(db)
	logService := &service.LogService{Repo: logRepo}
	logHandler := &app.LogHandler{Service: logService}

	r := mux.NewRouter()

	// Routes
	r.HandleFunc("/api/users/register", userHandler.Register).Methods("POST")
	r.HandleFunc("/api/users/login", userHandler.Login).Methods("POST")
	r.HandleFunc("/api/users", util.AuthMiddleware(userHandler.GetProfile)).Methods("GET")

	r.HandleFunc("/api/workouts", util.AuthMiddleware(workoutHandler.GetAll)).Methods("GET")
	r.HandleFunc("/api/workouts", util.AuthMiddleware(workoutHandler.Create)).Methods("POST")
	r.HandleFunc("/api/workouts/{id}", util.AuthMiddleware(workoutHandler.GetByID)).Methods("GET")
	r.HandleFunc("/api/workouts/{id}", util.AuthMiddleware(workoutHandler.Update)).Methods("PUT")
	r.HandleFunc("/api/workouts/{id}", util.AuthMiddleware(workoutHandler.Delete)).Methods("DELETE")

	r.HandleFunc("/api/exercises", util.AuthMiddleware(exerciseHandler.Create)).Methods("POST")
	r.HandleFunc("/api/exercises/{id}", util.AuthMiddleware(exerciseHandler.Delete)).Methods("DELETE")

	r.HandleFunc("/api/logs", util.AuthMiddleware(logHandler.Create)).Methods("POST")
	r.HandleFunc("/api/logs", util.AuthMiddleware(logHandler.GetAll)).Methods("GET")

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Port (Heroku ready)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Running on port", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
