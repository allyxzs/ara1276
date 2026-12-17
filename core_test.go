package main

import "testing"

func TestDemoSummary(t *testing.T) {
	r, err := analyze(demoInput())
	if err != nil { t.Fatal(err) }
	if r.Summary["m1"] != 5 || r.Summary["m2"] != 102 || r.Summary["m3"] != 3 {
		t.Fatalf("summary %+v", r.Summary)
	}
	if r.Items[0].Name != "Data privacy" || r.Items[0].Score != 100 {
		t.Fatalf("top item %+v", r.Items[0])
	}
}
func TestRejectInvalid(t *testing.T) {
	if _, err := analyze(Input{}); err == nil { t.Fatal("empty must fail") }
	bad := demoInput(); bad.Skills[0].Current = 9
	if _, err := analyze(bad); err == nil { t.Fatal("level >5 must fail") }
}
func TestSuggestionTiers(t *testing.T) {
	if suggestion(0) == suggestion(3) { t.Fatal("tiers must differ") }
}
func TestChartDeterministic(t *testing.T) {
	r, _ := analyze(demoInput())
	if graficoSVG(r.Items) != graficoSVG(r.Items) { t.Fatal("chart not deterministic") }
}
