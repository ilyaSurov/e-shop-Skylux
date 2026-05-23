package calculator

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Input mirrors frontend CalcInput
type Input struct {
	AreaMode      string  `json:"areaMode"`
	Area          float64 `json:"area"`
	Length        float64 `json:"length"`
	Width         float64 `json:"width"`
	CeilingType   string  `json:"ceilingType"`
	FilmType      *string `json:"filmType,omitempty"`
	Color         *string `json:"color,omitempty"`
	Corners       int     `json:"corners"`
	Spotlights    int     `json:"spotlights"`
	HasChandelier bool    `json:"hasChandelier"`
	PipeBypasses  int     `json:"pipeBypasses"`
	Complexity    string  `json:"complexity"`
	PromoCode     *string `json:"promoCode,omitempty"`
}

type BreakdownLine struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}

type Result struct {
	Breakdown []BreakdownLine `json:"breakdown"`
	Subtotal  float64         `json:"subtotal"`
	Discount  float64         `json:"discount"`
	Total     float64         `json:"total"`
	Area      float64         `json:"area"`
}

// Rules loaded from DB or defaults (must match frontend calculator.config.ts)
type Rules struct {
	BasePricePerM2   float64            `json:"basePricePerM2"`
	TypeCoeffs       map[string]float64 `json:"typeCoefficients"`
	ComplexityCoeffs map[string]float64 `json:"complexityCoefficients"`
	SpotlightPrice   float64            `json:"spotlightPrice"`
	ChandelierPrice  float64            `json:"chandelierPrice"`
	PipeBypassPrice  float64            `json:"pipeBypassPrice"`
	ExtraCornerPrice float64            `json:"extraCornerPrice"`
	FreeCorners      int                `json:"freeCorners"`
	MinArea          float64            `json:"minArea"`
	RoundTo          float64            `json:"roundTo"`
}

func DefaultRules() Rules {
	return Rules{
		BasePricePerM2: 450,
		TypeCoeffs: map[string]float64{
			"matte": 1, "glossy": 1.15, "satin": 1.1,
			"floating": 1.35, "multilevel": 1.5, "photoprint": 1.4,
		},
		ComplexityCoeffs: map[string]float64{
			"simple": 1, "medium": 1.15, "complex": 1.3,
		},
		SpotlightPrice:   350,
		ChandelierPrice:  500,
		PipeBypassPrice:  400,
		ExtraCornerPrice: 150,
		FreeCorners:      4,
		MinArea:          1,
		RoundTo:          10,
	}
}

func RulesFromJSON(raw []byte, def Rules) (Rules, error) {
	if len(raw) == 0 {
		return def, nil
	}
	var r Rules
	if err := json.Unmarshal(raw, &r); err != nil {
		return def, err
	}
	if r.BasePricePerM2 == 0 {
		r.BasePricePerM2 = def.BasePricePerM2
	}
	if r.TypeCoeffs == nil {
		r.TypeCoeffs = def.TypeCoeffs
	}
	if r.ComplexityCoeffs == nil {
		r.ComplexityCoeffs = def.ComplexityCoeffs
	}
	if r.SpotlightPrice == 0 {
		r.SpotlightPrice = def.SpotlightPrice
	}
	if r.ChandelierPrice == 0 {
		r.ChandelierPrice = def.ChandelierPrice
	}
	if r.PipeBypassPrice == 0 {
		r.PipeBypassPrice = def.PipeBypassPrice
	}
	if r.ExtraCornerPrice == 0 {
		r.ExtraCornerPrice = def.ExtraCornerPrice
	}
	if r.FreeCorners == 0 {
		r.FreeCorners = def.FreeCorners
	}
	if r.MinArea == 0 {
		r.MinArea = def.MinArea
	}
	if r.RoundTo == 0 {
		r.RoundTo = def.RoundTo
	}
	return r, nil
}

func coalesce(m map[string]float64, key string, fallback float64) float64 {
	if v, ok := m[key]; ok {
		return v
	}
	return fallback
}

func resolveArea(in Input) float64 {
	if in.AreaMode == "dimensions" && in.Length > 0 && in.Width > 0 {
		return in.Length * in.Width
	}
	return in.Area
}

func roundTotal(value, roundTo float64) float64 {
	if roundTo <= 0 {
		roundTo = 1
	}
	return math.Round(value/roundTo) * roundTo
}

// Calculate returns the same structure as the frontend pricing util.
func Calculate(in Input, rules Rules) Result {
	def := DefaultRules()
	minA := rules.MinArea
	if minA == 0 {
		minA = def.MinArea
	}
	area := math.Max(resolveArea(in), minA)

	typeCoef := coalesce(rules.TypeCoeffs, in.CeilingType, 1)
	if typeCoef == 0 {
		typeCoef = 1
	}
	complexityCoef := coalesce(rules.ComplexityCoeffs, in.Complexity, 1)
	if complexityCoef == 0 {
		complexityCoef = 1
	}

	base := rules.BasePricePerM2
	if base == 0 {
		base = def.BasePricePerM2
	}

	baseArea := area * base * typeCoef
	typeSurcharge := area * base * (typeCoef - 1)
	complexityFee := baseArea * (complexityCoef - 1)
	baseWithComplexity := baseArea * complexityCoef

	sp := rules.SpotlightPrice
	cp := rules.ChandelierPrice
	pp := rules.PipeBypassPrice
	if sp == 0 {
		sp = def.SpotlightPrice
	}
	if cp == 0 {
		cp = def.ChandelierPrice
	}
	if pp == 0 {
		pp = def.PipeBypassPrice
	}

	spotCost := float64(in.Spotlights) * sp
	chandCost := 0.0
	if in.HasChandelier {
		chandCost = cp
	}
	pipesCost := float64(in.PipeBypasses) * pp

	fc := rules.FreeCorners
	if fc == 0 {
		fc = def.FreeCorners
	}
	ec := rules.ExtraCornerPrice
	if ec == 0 {
		ec = def.ExtraCornerPrice
	}
	extraCorners := in.Corners - fc
	if extraCorners < 0 {
		extraCorners = 0
	}
	extra := float64(extraCorners) * ec

	options := spotCost + chandCost + pipesCost + extra
	subtotal := baseWithComplexity + options

	discount := 0.0
	if in.PromoCode != nil && strings.EqualFold(strings.TrimSpace(*in.PromoCode), "NEBESA10") {
		discount = math.Round(subtotal * 0.1)
	}

	rt := rules.RoundTo
	if rt == 0 {
		rt = def.RoundTo
	}
	total := roundTotal(subtotal-discount, rt)

	breakdown := []BreakdownLine{
		{Label: fmt.Sprintf("Базовая стоимость (%g м²)", area), Amount: math.Round(baseArea)},
	}
	if typeSurcharge > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Надбавка за тип полотна", Amount: math.Round(typeSurcharge)})
	}
	if complexityFee > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Надбавка за сложность монтажа", Amount: math.Round(complexityFee)})
	}
	if spotCost > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: fmt.Sprintf("Светильники (%d шт.)", in.Spotlights), Amount: spotCost})
	}
	if chandCost > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Установка люстры", Amount: chandCost})
	}
	if pipesCost > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Обход труб", Amount: pipesCost})
	}
	if extra > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Дополнительные углы", Amount: extra})
	}
	if discount > 0 {
		breakdown = append(breakdown, BreakdownLine{Label: "Скидка по промокоду", Amount: -discount})
	}
	breakdown = append(breakdown, BreakdownLine{Label: "Итого (ориентировочно)", Amount: total})

	return Result{
		Breakdown: breakdown,
		Subtotal:  math.Round(subtotal),
		Discount:  discount,
		Total:     total,
		Area:      area,
	}
}
