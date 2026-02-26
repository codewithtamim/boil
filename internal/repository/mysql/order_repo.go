package mysql

import (
	"github.com/codewithtamim/go-clean-arch/internal/domain"
	"time"

	"gorm.io/gorm"
)

type OrderModel struct {
	ID        uint           `gorm:"primaryKey"`
	UserID    uint           `gorm:"not null;index"`
	Amount    float64        `gorm:"type:decimal(10,2);not null"`
	Status    string         `gorm:"size:50;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (OrderModel) TableName() string {
	return "orders"
}

func (m *OrderModel) toDomain() *domain.Order {
	return &domain.Order{
		ID:        m.ID,
		UserID:    m.UserID,
		Amount:    m.Amount,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func orderFromDomain(o *domain.Order) *OrderModel {
	return &OrderModel{
		ID:        o.ID,
		UserID:    o.UserID,
		Amount:    o.Amount,
		Status:    o.Status,
		CreatedAt: o.CreatedAt,
		UpdatedAt: o.UpdatedAt,
	}
}

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *domain.Order) error {
	model := orderFromDomain(order)
	if err := r.db.Create(model).Error; err != nil {
		return err
	}
	order.ID = model.ID
	order.CreatedAt = model.CreatedAt
	order.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *OrderRepository) GetByID(id uint) (*domain.Order, error) {
	var model OrderModel
	if err := r.db.First(&model, id).Error; err != nil {
		return nil, err
	}
	return model.toDomain(), nil
}

func (r *OrderRepository) GetByUserID(userID uint) ([]*domain.Order, error) {
	var models []OrderModel
	if err := r.db.Where("user_id = ?", userID).Find(&models).Error; err != nil {
		return nil, err
	}
	orders := make([]*domain.Order, len(models))
	for i, m := range models {
		orders[i] = m.toDomain()
	}
	return orders, nil
}

func (r *OrderRepository) GetAll() ([]*domain.Order, error) {
	var models []OrderModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	orders := make([]*domain.Order, len(models))
	for i, m := range models {
		orders[i] = m.toDomain()
	}
	return orders, nil
}

func (r *OrderRepository) Update(order *domain.Order) error {
	model := orderFromDomain(order)
	return r.db.Save(model).Error
}

func (r *OrderRepository) Delete(id uint) error {
	return r.db.Delete(&OrderModel{}, id).Error
}
