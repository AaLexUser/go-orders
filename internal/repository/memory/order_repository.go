package memory

import (
	"context"

	"example.com/order-service/internal/order"
)

type OrderRepository struct {
	items  []order.Order
	nextID int64
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		items:  make([]order.Order, 0),
		nextID: 1,
	}
}

func (r *OrderRepository) Create(_ context.Context, value order.Order) (order.Order, error) {
	value.ID = r.nextID
	r.nextID++

	stored := cloneOrder(value)
	r.items = append(r.items, stored)

	return cloneOrder(stored), nil
}

func (r *OrderRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	for _, item := range r.items {
		if item.ID == id {
			return cloneOrder(item), nil
		}
	}

	return order.Order{}, order.ErrOrderNotFound
}

func (r *OrderRepository) List(_ context.Context) ([]order.Order, error) {
	result := make([]order.Order, 0, len(r.items))
	for _, item := range r.items {
		result = append(result, cloneOrder(item))
	}

	return result, nil
}

func (r *OrderRepository) Update(_ context.Context, value order.Order) (order.Order, error) {
	for i := range r.items {
		if r.items[i].ID == value.ID {
			stored := cloneOrder(value)
			r.items[i] = stored
			return cloneOrder(stored), nil
		}
	}

	return order.Order{}, order.ErrOrderNotFound
}

func cloneOrder(src order.Order) order.Order {
	cloned := src
	if src.Items != nil {
		cloned.Items = make([]order.Item, len(src.Items))
		copy(cloned.Items, src.Items)
	}
	if src.History != nil {
		cloned.History = make([]order.StatusChange, len(src.History))
		copy(cloned.History, src.History)
	}
	return cloned
}
