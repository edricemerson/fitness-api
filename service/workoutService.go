package service

import (
	"errors"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/repository"
)

type WorkoutService struct {
	Repo *repository.WorkoutRepository
}

func (s *WorkoutService) GetAll(userID int) ([]entity.Workout, error) {
	return s.Repo.GetAllByUserID(userID)
}

func (s *WorkoutService) GetByID(userID, workoutID int) (*entity.Workout, error) {
	return s.Repo.GetByID(userID, workoutID)
}

func (s *WorkoutService) Create(userID int, name, description string) (*entity.Workout, error) {

	if name == "" || description == "" {
		return nil, errors.New("name and description are required")
	}

	return s.Repo.Create(userID, name, description)
}

func (s *WorkoutService) Update(userID, id int, name, description string) (*entity.Workout, error) {

	if name == "" || description == "" {
		return nil, errors.New("name and description are required")
	}

	return s.Repo.Update(userID, id, name, description)
}
