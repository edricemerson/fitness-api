package service

import (
	"errors"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/repository"
)

type LogService struct {
	Repo *repository.LogRepository
}

func (s *LogService) Create(userID int, exerciseID, set, rep, weight int) (*entity.Log, error) {

	if set <= 0 || rep <= 0 {
		return nil, errors.New("invalid set or rep count")
	}

	ok, _ := s.Repo.IsExerciseOwner(exerciseID, userID)
	if !ok {
		return nil, errors.New("you are not allowed to perform this action")
	}

	log := entity.Log{
		ExerciseID: exerciseID,
		UserID:     userID,
		SetCount:   set,
		RepCount:   rep,
		Weight:     weight,
	}

	return s.Repo.Create(log)
}

func (s *LogService) GetAll(userID int) ([]entity.Log, error) {
	return s.Repo.GetAll(userID)
}
