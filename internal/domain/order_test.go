package domain

import "testing"

func TestSummarize(t *testing.T) {
	total := int64(13178600)
	result := Summarize([]Item{{Status: "matched", LineTotal: &total}, {Status: "pending"}})
	if result.Matched != 1 || result.TotalKopecks != total {
		t.Fatalf("unexpected summary: %+v", result)
	}
}
