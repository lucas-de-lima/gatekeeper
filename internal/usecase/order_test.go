package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lucas-de-lima/gatekeeper/internal/entity"
	"github.com/lucas-de-lima/gatekeeper/internal/usecase"
)

type fakeOrderRepo struct {
	orders map[uuid.UUID]*entity.Order
	filter usecase.OrderListFilter
}

func newFakeOrderRepo() *fakeOrderRepo {
	return &fakeOrderRepo{orders: make(map[uuid.UUID]*entity.Order)}
}

func (f *fakeOrderRepo) Create(_ context.Context, order *entity.Order) (*entity.Order, error) {
	cp := *order
	now := time.Now().UTC()
	cp.CreatedAt = now
	cp.UpdatedAt = now
	f.orders[cp.ID] = &cp
	return &cp, nil
}

func (f *fakeOrderRepo) GetByID(_ context.Context, tenantID, orderID uuid.UUID) (*entity.Order, error) {
	o, ok := f.orders[orderID]
	if !ok || o.TenantID != tenantID {
		return nil, entity.ErrNotFound
	}
	cp := *o
	return &cp, nil
}

func (f *fakeOrderRepo) ListByTenant(_ context.Context, tenantID uuid.UUID, filter usecase.OrderListFilter) ([]entity.Order, error) {
	f.filter = filter
	var out []entity.Order
	for _, o := range f.orders {
		if o.TenantID != tenantID {
			continue
		}
		if filter.Status != "" && o.Status != filter.Status {
			continue
		}
		if filter.UnitID != nil && o.UnitID != *filter.UnitID {
			continue
		}
		out = append(out, *o)
	}
	return out, nil
}

func (f *fakeOrderRepo) Deliver(_ context.Context, tenantID, orderID uuid.UUID, receiverName, receiverDoc string) (*entity.Order, error) {
	o, ok := f.orders[orderID]
	if !ok || o.TenantID != tenantID {
		return nil, entity.ErrNotFound
	}
	if o.Status != entity.OrderStatusPending {
		return nil, entity.ErrConflict
	}
	now := time.Now().UTC()
	o.Status = entity.OrderStatusDelivered
	o.ReceiverName = receiverName
	o.ReceiverDoc = receiverDoc
	o.DeliveredAt = &now
	o.UpdatedAt = now
	cp := *o
	return &cp, nil
}

type fakeNotifier struct {
	called bool
	order  *entity.Order
	err    error
}

func (n *fakeNotifier) NotifyOrderReceived(_ context.Context, order *entity.Order) error {
	n.called = true
	n.order = order
	return n.err
}

func TestRegisterOrder_Success(t *testing.T) {
	repo := newFakeOrderRepo()
	notifier := &fakeNotifier{}
	uc := usecase.NewRegisterOrder(repo, notifier)

	tenantID := uuid.New()
	unitID := uuid.New()
	receivedBy := uuid.New()

	out, err := uc.Execute(context.Background(), usecase.RegisterOrderInput{
		TenantID:     tenantID,
		UnitID:       unitID,
		ReceivedBy:   receivedBy,
		Origin:       "  Mercado Livre  ",
		TrackingCode: "  BR123456  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID == uuid.Nil || out.ID.Version() != 7 {
		t.Fatalf("expected UUID v7, got %v (version %d)", out.ID, out.ID.Version())
	}
	if out.Status != entity.OrderStatusPending {
		t.Fatalf("expected status %q, got %q", entity.OrderStatusPending, out.Status)
	}
	if out.Origin != "Mercado Livre" {
		t.Fatalf("expected trimmed origin, got %q", out.Origin)
	}
	if out.TrackingCode != "BR123456" {
		t.Fatalf("expected trimmed tracking code, got %q", out.TrackingCode)
	}
	if !notifier.called || notifier.order.ID != out.ID {
		t.Fatalf("expected notifier to be called with created order")
	}
}

func TestRegisterOrder_NilNotifierIsSafe(t *testing.T) {
	repo := newFakeOrderRepo()
	uc := usecase.NewRegisterOrder(repo, nil)

	_, err := uc.Execute(context.Background(), usecase.RegisterOrderInput{
		TenantID:   uuid.New(),
		UnitID:     uuid.New(),
		ReceivedBy: uuid.New(),
		Origin:     "Correios",
	})
	if err != nil {
		t.Fatalf("unexpected error with nil notifier: %v", err)
	}
}

func TestRegisterOrder_ValidationErrors(t *testing.T) {
	repo := newFakeOrderRepo()
	uc := usecase.NewRegisterOrder(repo, nil)

	cases := []struct {
		name  string
		input usecase.RegisterOrderInput
	}{
		{"missing tenant", usecase.RegisterOrderInput{UnitID: uuid.New(), ReceivedBy: uuid.New(), Origin: "Amazon"}},
		{"missing unit", usecase.RegisterOrderInput{TenantID: uuid.New(), ReceivedBy: uuid.New(), Origin: "Amazon"}},
		{"missing received_by", usecase.RegisterOrderInput{TenantID: uuid.New(), UnitID: uuid.New(), Origin: "Amazon"}},
		{"empty origin", usecase.RegisterOrderInput{TenantID: uuid.New(), UnitID: uuid.New(), ReceivedBy: uuid.New(), Origin: "   "}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := uc.Execute(context.Background(), tc.input)
			if !errors.Is(err, entity.ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestListOrders_DefaultsToPending(t *testing.T) {
	repo := newFakeOrderRepo()
	uc := usecase.NewListOrders(repo)
	tenantID := uuid.New()

	_, err := uc.Execute(context.Background(), tenantID, usecase.OrderListFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.filter.Status != entity.OrderStatusPending {
		t.Fatalf("expected default status %q, got %q", entity.OrderStatusPending, repo.filter.Status)
	}
}

func TestDeliverOrder_SuccessAndConflict(t *testing.T) {
	repo := newFakeOrderRepo()
	registerUC := usecase.NewRegisterOrder(repo, nil)
	deliverUC := usecase.NewDeliverOrder(repo)

	tenantID := uuid.New()
	order, err := registerUC.Execute(context.Background(), usecase.RegisterOrderInput{
		TenantID:   tenantID,
		UnitID:     uuid.New(),
		ReceivedBy: uuid.New(),
		Origin:     "Amazon",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	delivered, err := deliverUC.Execute(context.Background(), usecase.DeliverOrderInput{
		TenantID:     tenantID,
		OrderID:      order.ID,
		ReceiverName: "João Silva",
		ReceiverDoc:  "12345678900",
	})
	if err != nil {
		t.Fatalf("deliver failed: %v", err)
	}
	if delivered.Status != entity.OrderStatusDelivered || delivered.DeliveredAt == nil {
		t.Fatalf("expected delivered order with DeliveredAt set, got %+v", delivered)
	}

	// Second delivery must return ErrConflict
	_, err = deliverUC.Execute(context.Background(), usecase.DeliverOrderInput{
		TenantID:     tenantID,
		OrderID:      order.ID,
		ReceiverName: "Maria",
		ReceiverDoc:  "98765432100",
	})
	if !errors.Is(err, entity.ErrConflict) {
		t.Fatalf("expected ErrConflict on re-delivery, got %v", err)
	}
}

func TestDeliverOrder_NotFoundAndValidation(t *testing.T) {
	repo := newFakeOrderRepo()
	deliverUC := usecase.NewDeliverOrder(repo)

	_, err := deliverUC.Execute(context.Background(), usecase.DeliverOrderInput{
		TenantID:     uuid.New(),
		OrderID:      uuid.New(),
		ReceiverName: "João",
		ReceiverDoc:  "123",
	})
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	_, err = deliverUC.Execute(context.Background(), usecase.DeliverOrderInput{
		TenantID:     uuid.New(),
		OrderID:      uuid.New(),
		ReceiverName: "",
		ReceiverDoc:  "123",
	})
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}
