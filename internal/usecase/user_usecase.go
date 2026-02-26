package usecase

import (
	"github.com/codewithtamim/go-clean-arch/internal/domain"
)

type UserUseCase struct {
	userRepo domain.UserRepository
}

func NewUserUseCase(userRepo domain.UserRepository) *UserUseCase {
	return &UserUseCase{userRepo: userRepo}
}

func (u *UserUseCase) Create(user *domain.User) error {
	return u.userRepo.Create(user)
}

func (u *UserUseCase) GetByID(id uint) (*domain.User, error) {
	return u.userRepo.GetByID(id)
}

func (u *UserUseCase) GetByEmail(email string) (*domain.User, error) {
	return u.userRepo.GetByEmail(email)
}

func (u *UserUseCase) GetAll() ([]*domain.User, error) {
	return u.userRepo.GetAll()
}

func (u *UserUseCase) Update(user *domain.User) error {
	return u.userRepo.Update(user)
}

func (u *UserUseCase) Delete(id uint) error {
	return u.userRepo.Delete(id)
}
