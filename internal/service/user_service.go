package service

import (
	"context"
	"errors"
	"time"

	"well-found-api/internal/models"
	"well-found-api/internal/repository"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidDate  = errors.New("invalid date format, must be YYYY-MM-DD")
)

type UserService interface {
	Create(ctx context.Context, req models.UserCreateRequest) (models.UserResponse, error)
	GetByID(ctx context.Context, id int32) (models.UserResponse, error)
	Update(ctx context.Context, id int32, req models.UserUpdateRequest) (models.UserResponse, error)
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context, page, limit int32) ([]models.UserResponse, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) Create(ctx context.Context, req models.UserCreateRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, ErrInvalidDate
	}

	result, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   int32(lastId),
		Name: req.Name,
		DOB:  req.DOB,
	}, nil
}

func (s *userService) GetByID(ctx context.Context, id int32) (models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserResponse{}, ErrUserNotFound
	}

	dobStr := user.Dob.Format("2006-01-02")
	age := CalculateAge(user.Dob)

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  dobStr,
		Age:  &age,
	}, nil
}

func (s *userService) Update(ctx context.Context, id int32, req models.UserUpdateRequest) (models.UserResponse, error) {
	// Verify user exists
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserResponse{}, ErrUserNotFound
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, ErrInvalidDate
	}

	err = s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   id,
		Name: req.Name,
		DOB:  req.DOB,
	}, nil
}

func (s *userService) Delete(ctx context.Context, id int32) error {
	// Verify user exists
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}

	return s.repo.Delete(ctx, id)
}

func (s *userService) List(ctx context.Context, page, limit int32) ([]models.UserResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	response := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		dobStr := user.Dob.Format("2006-01-02")
		age := CalculateAge(user.Dob)
		
		response = append(response, models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  dobStr,
			Age:  &age,
		})
	}

	return response, nil
}

// CalculateAge calculates age dynamically based on DOB and current system time
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred yet this year
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}
