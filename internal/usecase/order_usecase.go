package usecase

import (
	"github.com/codewithtamim/go-clean-arch/internal/domain"
)

type OrderUseCase struct {
	orderRepo domain.OrderRepository
}

func NewOrderUseCase(orderRepo domain.OrderRepository) *OrderUseCase {
	return &OrderUseCase{orderRepo: orderRepo}
}

func (o *OrderUseCase) Create(order *domain.Order) error {
	return o.orderRepo.Create(order)
}

func (o *OrderUseCase) GetByID(id uint) (*domain.Order, error) {
	return o.orderRepo.GetByID(id)
}

func (o *OrderUseCase) GetByUserID(userID uint) ([]*domain.Order, error) {
	return o.orderRepo.GetByUserID(userID)
}

func (o *OrderUseCase) GetAll() ([]*domain.Order, error) {
	return o.orderRepo.GetAll()
}

func (o *OrderUseCase) Update(order *domain.Order) error {
	return o.orderRepo.Update(order)
}

func (o *OrderUseCase) Delete(id uint) error {
	return o.orderRepo.Delete(id)
}
