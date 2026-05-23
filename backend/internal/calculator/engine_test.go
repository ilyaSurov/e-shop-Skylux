package calculator

import (
	"testing"
)

func TestCalculate_DefaultRoom(t *testing.T) {
	in := Input{
		AreaMode:    "dimensions",
		Length:      6,
		Width:       3,
		CeilingType: "matte",
		Corners:     4,
		Spotlights:  4,
		Complexity:  "simple",
	}
	res := Calculate(in, DefaultRules())
	if res.Area != 18 {
		t.Fatalf("area want 18 got %v", res.Area)
	}
	if res.Total <= 0 || res.Total != res.Breakdown[len(res.Breakdown)-1].Amount {
		t.Fatalf("unexpected total %+v", res)
	}
}

func TestCalculate_Promo(t *testing.T) {
	p := "nebesa10"
	in := Input{AreaMode: "area", Area: 20, CeilingType: "matte", Corners: 4, Complexity: "simple", PromoCode: &p}
	r := Calculate(in, DefaultRules())
	if r.Discount <= 0 {
		t.Fatal("expected discount")
	}
}

func TestRulesFromJSON(t *testing.T) {
	raw := []byte(`{"basePricePerM2":500}`)
	r, err := RulesFromJSON(raw, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	in := Input{AreaMode: "area", Area: 10, CeilingType: "matte", Corners: 4, Complexity: "simple"}
	res := Calculate(in, r)
	// 10m2 * 500 = 5000 base (+ options 0)
	if res.Total < 4990 || res.Total > 5020 {
		t.Fatalf("unexpected total for custom base price: %v", res.Total)
	}
}
