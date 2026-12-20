package jsonorder_test

import (
	"testing"

	"buyer-portal/data"
	"buyer-portal/internal/adapters/jsonorder"
	"buyer-portal/internal/domain"
)

func TestDemoOrder(t *testing.T) {
	order, err := jsonorder.New(data.Files).GetOrder()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range order.Items {
		if item.Status == "matched" {
			if item.UnitPrice == nil || item.LineTotal == nil || *item.UnitPrice*int64(item.Quantity) != *item.LineTotal {
				t.Fatalf("incorrect amount for item %d", item.ID)
			}
		} else if item.UnitPrice != nil || item.LineTotal != nil {
			t.Fatalf("pending item %d has a price", item.ID)
		}
	}
	summary := domain.Summarize(order.Items)
	if len(order.Items) != 10 || summary.Matched != 9 || summary.TotalKopecks != 13178600 {
		t.Fatalf("unexpected order summary: %+v", summary)
	}
}
