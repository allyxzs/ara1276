package main

import (
	"fmt"
	"math"
	"sort"
)

type Skill struct {
	Skill       string  `json:"skill"`
	Required    float64 `json:"required"`
	Current     float64 `json:"current"`
	People      float64 `json:"people"`
	Criticality float64 `json:"criticality"`
}
type Input struct {
	Skills []Skill `json:"skills"`
}
type Item struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Score  float64 `json:"score"`
	Status string  `json:"status"`
}
type Result struct {
	Agent   string             `json:"agent"`
	Summary map[string]float64 `json:"summary"`
	Items   []Item             `json:"items"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func suggestion(gap float64) string {
	switch {
	case gap >= 3:
		return "intensive program with mentoring and practice labs"
	case gap >= 2:
		return "structured course (4-6 weeks) with applied exercises"
	case gap >= 1:
		return "short workshop plus peer practice sessions"
	default:
		return "no training needed; keep as internal reference"
	}
}

func analyze(in Input) (Result, error) {
	if len(in.Skills) == 0 {
		return Result{}, fmt.Errorf("no skills")
	}
	var people, critical, gapSum, maxImpact float64
	type scored struct {
		item   Item
		impact float64
	}
	var rows []scored
	for _, s := range in.Skills {
		if s.Skill == "" || s.Required < 0 || s.Required > 5 || s.Current < 0 || s.Current > 5 || s.People <= 0 || s.Criticality < 1 || s.Criticality > 5 {
			return Result{}, fmt.Errorf("invalid skill %q", s.Skill)
		}
		gap := math.Max(0, s.Required-s.Current)
		impact := gap * s.People * s.Criticality
		if impact > maxImpact {
			maxImpact = impact
		}
		people += s.People
		gapSum += gap
		status := "ok"
		if gap >= 2 && s.Criticality >= 4 {
			status = "alert"
			critical++
		} else if gap >= 1 {
			status = "warn"
		}
		rows = append(rows, scored{Item{
			Name:   s.Skill,
			Detail: fmt.Sprintf("level %.0f → %.0f (gap %.0f), %.0f people, criticality %.0f; suggestion: %s", s.Current, s.Required, gap, s.People, s.Criticality, suggestion(gap)),
			Status: status,
		}, impact})
	}
	items := make([]Item, 0, len(rows))
	for _, r := range rows {
		if maxImpact > 0 {
			r.item.Score = round1(r.impact / maxImpact * 100)
		}
		items = append(items, r.item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	return Result{
		Agent: "ara1276",
		Summary: map[string]float64{
			"m1": float64(len(in.Skills)), "m2": people, "m3": critical,
			"m4": round1(gapSum / float64(len(in.Skills))),
		},
		Items: items,
	}, nil
}

func demoInput() Input {
	return Input{Skills: []Skill{
		{"Spreadsheets", 4, 2, 26, 4},
		{"Public speaking", 3, 2, 12, 2},
		{"Data privacy", 5, 2, 40, 5},
		{"Project planning", 4, 3, 15, 3},
		{"Customer negotiation", 4, 1, 9, 4},
	}}
}
