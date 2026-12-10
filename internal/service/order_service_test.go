package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOrderRepository struct {
	orders    []order.Order
	nextID    int64
	createErr error
	getErr    error
	listErr   error
	updateErr error
	returnNil bool
}

func newStubRepo(initial ...order.Order) *stubOrderRepository {
	r := &stubOrderRepository{orders: append([]order.Order(nil), initial...), nextID: 1}
	for _, o := range initial {
		if o.ID >= r.nextID {
			r.nextID = o.ID + 1
		}
	}
	return r
}

func (r *stubOrderRepository) Create(_ context.Context, value order.Order) (order.Order, error) {
	if r.createErr != nil {
		return order.Order{}, r.createErr
	}
	value.ID = r.nextID
	r.nextID++
	r.orders = append(r.orders, value)
	return value, nil
}

func (r *stubOrderRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	if r.getErr != nil {
		return order.Order{}, r.getErr
	}
	for _, o := range r.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func (r *stubOrderRepository) List(_ context.Context) ([]order.Order, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	if r.returnNil {
		return nil, nil
	}
	return append([]order.Order{}, r.orders...), nil
}

func (r *stubOrderRepository) Update(_ context.Context, value order.Order) (order.Order, error) {
	if r.updateErr != nil {
		return order.Order{}, r.updateErr
	}
	for i := range r.orders {
		if r.orders[i].ID == value.ID {
			r.orders[i] = value
			return value, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func TestOrderServiceCreate(t *testing.T) {
	repoErr := errors.New("storage failure")

	tests := []struct {
		name      string
		items     []order.Item
		createErr error
		wantTotal int64
		wantErr   error
	}{
		{"single item", []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500000}}, nil, 500000, nil},
		{"multiple items total", []order.Item{{Name: "Keyboard", Quantity: 2, Price: 500000}, {Name: "Mouse", Quantity: 3, Price: 120000}}, nil, 1360000, nil},
		{"nil items", nil, nil, 0, order.ErrInvalidOrder},
		{"empty items", []order.Item{}, nil, 0, order.ErrInvalidOrder},
		{"empty name", []order.Item{{Name: "", Quantity: 1, Price: 1000}}, nil, 0, order.ErrInvalidOrder},
		{"whitespace name", []order.Item{{Name: "   ", Quantity: 1, Price: 1000}}, nil, 0, order.ErrInvalidOrder},
		{"zero quantity", []order.Item{{Name: "Keyboard", Quantity: 0, Price: 1000}}, nil, 0, order.ErrInvalidOrder},
		{"negative quantity", []order.Item{{Name: "Keyboard", Quantity: -1, Price: 1000}}, nil, 0, order.ErrInvalidOrder},
		{"zero price", []order.Item{{Name: "Keyboard", Quantity: 1, Price: 0}}, nil, 0, order.ErrInvalidOrder},
		{"negative price", []order.Item{{Name: "Keyboard", Quantity: 1, Price: -500}}, nil, 0, order.ErrInvalidOrder},
		{"repository error", []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500000}}, repoErr, 0, repoErr},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newStubRepo()
			repo.createErr = tc.createErr
			svc := service.NewOrderService(repo)

			got, err := svc.Create(context.Background(), order.CreateOrderInput{Items: tc.items})
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.Empty(t, repo.orders)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, int64(1), got.ID)
			assert.Equal(t, tc.wantTotal, got.TotalPrice)
			assert.Equal(t, order.StatusNew, got.Status)
			assert.False(t, got.CreatedAt.IsZero())
			require.Len(t, got.History, 1)
			assert.Equal(t, order.StatusNew, got.History[0].Status)
		})
	}
}

func TestOrderServiceGetByID(t *testing.T) {
	existing := order.Order{ID: 1, TotalPrice: 500000, Status: order.StatusNew}

	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{"existing order", 1, nil},
		{"missing order", 999, order.ErrOrderNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := service.NewOrderService(newStubRepo(existing))
			got, err := svc.GetByID(context.Background(), tc.id)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, existing.ID, got.ID)
			assert.Equal(t, existing.TotalPrice, got.TotalPrice)
		})
	}
}

func TestOrderServiceList(t *testing.T) {
	listErr := errors.New("list failed")

	tests := []struct {
		name      string
		initial   []order.Order
		returnNil bool
		listErr   error
		wantLen   int
		wantErr   error
	}{
		{"empty list", nil, false, nil, 0, nil},
		{"nil slice normalized", nil, true, nil, 0, nil},
		{"multiple orders", []order.Order{{ID: 1}, {ID: 2}}, false, nil, 2, nil},
		{"repository error", nil, false, listErr, 0, listErr},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newStubRepo(tc.initial...)
			repo.returnNil = tc.returnNil
			repo.listErr = tc.listErr
			svc := service.NewOrderService(repo)

			got, err := svc.List(context.Background())
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Len(t, got, tc.wantLen)
		})
	}
}

func TestOrderServiceUpdateStatus(t *testing.T) {
	baseTime := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		from    order.Status
		to      order.Status
		orderID int64
		wantErr error
	}{
		{"new to processing", order.StatusNew, order.StatusProcessing, 1, nil},
		{"new to cancelled", order.StatusNew, order.StatusCancelled, 1, nil},
		{"processing to completed", order.StatusProcessing, order.StatusCompleted, 1, nil},
		{"processing to cancelled", order.StatusProcessing, order.StatusCancelled, 1, nil},
		{"new to completed disallowed", order.StatusNew, order.StatusCompleted, 1, order.ErrInvalidStatusTransition},
		{"new to new disallowed", order.StatusNew, order.StatusNew, 1, order.ErrInvalidStatusTransition},
		{"processing to new disallowed", order.StatusProcessing, order.StatusNew, 1, order.ErrInvalidStatusTransition},
		{"completed to processing disallowed", order.StatusCompleted, order.StatusProcessing, 1, order.ErrInvalidStatusTransition},
		{"completed to cancelled disallowed", order.StatusCompleted, order.StatusCancelled, 1, order.ErrInvalidStatusTransition},
		{"cancelled to processing disallowed", order.StatusCancelled, order.StatusProcessing, 1, order.ErrInvalidStatusTransition},
		{"cancelled to completed disallowed", order.StatusCancelled, order.StatusCompleted, 1, order.ErrInvalidStatusTransition},
		{"unknown status", order.StatusNew, order.Status("shipped"), 1, order.ErrInvalidStatus},
		{"missing order", order.StatusNew, order.StatusProcessing, 999, order.ErrOrderNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			initial := order.Order{
				ID:      1,
				Status:  tc.from,
				History: []order.StatusChange{{Status: tc.from, ChangedAt: baseTime}},
			}
			svc := service.NewOrderService(newStubRepo(initial))

			got, err := svc.UpdateStatus(context.Background(), tc.orderID, tc.to)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.to, got.Status)
			require.Len(t, got.History, 2)
			assert.Equal(t, tc.to, got.History[1].Status)
			assert.False(t, got.History[1].ChangedAt.Before(got.History[0].ChangedAt))
		})
	}
}

func TestOrderServiceHistory(t *testing.T) {
	ctx := context.Background()
	svc := service.NewOrderService(newStubRepo())

	created, err := svc.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500000}},
	})
	require.NoError(t, err)

	_, err = svc.UpdateStatus(ctx, created.ID, order.StatusProcessing)
	require.NoError(t, err)
	_, err = svc.UpdateStatus(ctx, created.ID, order.StatusCompleted)
	require.NoError(t, err)

	history, err := svc.History(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, history, 3)
	assert.Equal(t, order.StatusNew, history[0].Status)
	assert.Equal(t, order.StatusProcessing, history[1].Status)
	assert.Equal(t, order.StatusCompleted, history[2].Status)
	assert.False(t, history[1].ChangedAt.Before(history[0].ChangedAt))
	assert.False(t, history[2].ChangedAt.Before(history[1].ChangedAt))

	_, err = svc.History(ctx, 999)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
}
