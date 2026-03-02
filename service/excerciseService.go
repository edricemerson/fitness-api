package service

import (
	"errors"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/repository"
)

type ExerciseService struct {
	Repo        *repository.ExerciseRepository
	WorkoutRepo *repository.WorkoutRepository
}

func NewExerciseService(r *repository.ExerciseRepository, wr *repository.WorkoutRepository) *ExerciseService {
	return &ExerciseService{
		Repo:        r,
		WorkoutRepo: wr,
	}
}

func (s *ExerciseService) Create(userID, workoutID int, name, description string) (*entity.Exercise, error) {

	if name == "" || description == "" {
		return nil, errors.New("name and description are required")
	}

	ok, _ := s.WorkoutRepo.IsOwner(workoutID, userID)
	if !ok {
		return nil, errors.New("you are not allowed to perform this action")
	}

	return s.Repo.Create(workoutID, name, description)
}

func (s *ExerciseService) Delete(userID, id int) (*entity.Exercise, error) {

	exercise, err := s.Repo.Delete(userID, id)
	if err != nil {
		return nil, err
	}

	return exercise, nil
}
