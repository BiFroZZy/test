package application_test

import (
	"testing"

	"buyer-portal/internal/application"
	"buyer-portal/internal/domain"
)

type memoryOrders struct{ order domain.Order }

func (m memoryOrders) GetOrder() (domain.Order, error) { return m.order, nil }

func TestOverview(t *testing.T) {
	price, total := int64(1200), int64(2400)
	name := "Товар"
	order := domain.Order{Items: []domain.Item{
		{ID: 1, SupplierName: &name, Quantity: 2, UnitPrice: &price, LineTotal: &total, Status: "matched"},
		{ID: 2, Quantity: 1, Status: "pending"},
	}}
	service := application.New(memoryOrders{order})
	received, err := service.Overview(application.Received)
	if err != nil {
		t.Fatal(err)
	}
	if received.Summary.Matched != 0 || received.InvoiceAvailable || received.Items[0].SupplierName != nil {
		t.Fatal("received stage should hide offers")
	}
	for _, stage := range []application.Stage{application.Matching, application.OfferReady} {
		view, err := service.Overview(stage)
		if err != nil {
			t.Fatal(err)
		}
		if view.Summary.Matched != 1 || view.Summary.TotalKopecks != 2400 || !view.InvoiceAvailable {
			t.Fatal("incorrect summary")
		}
	}
}
