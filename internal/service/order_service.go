package service

import (
	"context"
	"strings"
	"time"

	"example.com/order-service/internal/order"
)

type OrderService struct {
	repository order.Repository
}

func NewOrderService(repository order.Repository) *OrderService {
	return &OrderService{repository: repository}
}

func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	if len(input.Items) == 0 {
		return order.Order{}, &order.ValidationError{Message: "order must contain at least one item"}
	}

	var totalPrice int64
	for _, item := range input.Items {
		if strings.TrimSpace(item.Name) == "" {
			return order.Order{}, &order.ValidationError{Message: "item name must not be empty"}
		}
		if item.Quantity <= 0 {
			return order.Order{}, &order.ValidationError{Message: "item quantity must be greater than zero"}
		}
		if item.Price <= 0 {
			return order.Order{}, &order.ValidationError{Message: "item price must be greater than zero"}
		}
		totalPrice += item.Price * int64(item.Quantity)
	}

	items := make([]order.Item, len(input.Items))
	copy(items, input.Items)

	now := time.Now().UTC()
	newOrder := order.Order{
		Items:      items,
		TotalPrice: totalPrice,
		Status:     order.StatusNew,
		CreatedAt:  now,
		History: []order.StatusChange{
			{
				Status:    order.StatusNew,
				ChangedAt: now,
			},
		},
	}

	return s.repository.Create(ctx, newOrder)
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	orders, err := s.repository.List(ctx)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		return []order.Order{}, nil
	}
	return orders, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	if !order.IsKnownStatus(status) {
		return order.Order{}, order.ErrInvalidStatus
	}

	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	if !order.IsValidTransition(current.Status, status) {
		return order.Order{}, order.ErrInvalidStatusTransition
	}

	current.Status = status
	current.History = append(current.History, order.StatusChange{
		Status:    status,
		ChangedAt: time.Now().UTC(),
	})

	return s.repository.Update(ctx, current)
}

func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	history := make([]order.StatusChange, len(current.History))
	copy(history, current.History)

	return history, nil
}
