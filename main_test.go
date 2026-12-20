package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestOrderTotals(t *testing.T) {
	order, err := loadOrder()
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
	v := makeView(order, 1)
	if len(v.Items) != 10 || v.Count != 9 || v.Total != 13178600 {
		t.Fatalf("unexpected summary: %d / %d / %d", len(v.Items), v.Count, v.Total)
	}
}

func TestScenarioPages(t *testing.T) {
	order, err := loadOrder()
	if err != nil {
		t.Fatal(err)
	}
	page, err := pageTemplate()
	if err != nil {
		t.Fatal(err)
	}
	for stage := 0; stage <= 2; stage++ {
		v := makeView(order, stage)
		var out bytes.Buffer
		if err := page.Execute(&out, v); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Заявка № 853933") {
			t.Fatal("missing order number")
		}
		if strings.Contains(out.String(), `href="/invoice-demo.pdf"`) != (stage > 0) {
			t.Fatal("incorrect invoice availability")
		}
		if stage > 0 && !strings.Contains(out.String(), "131 786 ₽") {
			t.Fatal("missing total")
		}
	}
}
