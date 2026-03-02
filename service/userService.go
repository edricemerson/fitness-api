package service

import (
	"encoding/json"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/repository"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/util"
	"net/http"
	"os"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) Register(req entity.UserRegisterRequest) (int, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, err
	}

	user := entity.User{
		Username: req.Email,
		FullName: req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Weight:   req.Weight,
		Height:   req.Height,
	}

	return s.Repo.Create(user)
}

func (s *UserService) Login(req entity.UserLoginRequest) (string, error) {

	user, err := s.Repo.FindByEmail(req.Email)
	if err != nil {
		return "", err
	}

	// compare password
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)
	if err != nil {
		return "", err
	}

	// generate JWT
	return util.GenerateJWT(user.ID, user.Email)
}

func (s *UserService) GetByID(id int) (entity.User, error) {
	return s.Repo.FindByID(id)
}

func (s *WorkoutService) Delete(userID, id int) (*entity.Workout, error) {
	return s.Repo.Delete(userID, id)
}

func (s *UserService) GetProfileWithBMI(userID int) (map[string]interface{}, error) {

	user, err := s.Repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	bmiData, err := s.callBMIAPI(user.Weight, user.Height)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"user": user,
		"bmi":  bmiData,
	}, nil
}

func (s *UserService) callBMIAPI(weight int, height int) (interface{}, error) {

	url := "https://body-mass-index-bmi-calculator.p.rapidapi.com/metric"

	req, err := http.NewRequest("GET",
		url+"?weight="+strconv.Itoa(weight)+"&height="+strconv.Itoa(height),
		nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-RapidAPI-Key", os.Getenv("RAPIDAPI_KEY"))
	req.Header.Add("X-RapidAPI-Host", "body-mass-index-bmi-calculator.p.rapidapi.com")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	return result, nil
}
