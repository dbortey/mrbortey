package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Skill struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{
		"skills":   []Skill{{Label: "UI and UX", Value: 93}, {Label: "Front end", Value: 84}, {Label: "AI engineering", Value: 88}},
		"pills":    []string{"Figma", "WordPress", "Supabase", "Shopify", "Claude", "Antigravity"},
		"whatsapp": "+233552166517",
	})
}
