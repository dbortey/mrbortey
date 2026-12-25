package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Skill struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type Logo struct {
	Src string `json:"src"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{
		"skills": []Skill{
			{Label: "UI and UX", Value: 93},
			{Label: "Front end", Value: 84},
			{Label: "AI engineering", Value: 88},
		},
		"pills": []string{
			"Figma",
			"Wordpress",
			"Wordpress",
			"Supabase",
			"Shopify",
			"Claude",
			"Antigravity",
			"Wordpress",
			"Figma",
			"Supabase",
		},
		"logos": []Logo{
			{Src: "/images/main-logo.png"},
			{Src: "/images/FISH-AFRICA-Logo-p-500.png"},
			{Src: "/images/escrow-africa-logo-1.png"},
			{Src: "/images/icon.webp"},
			{Src: "/images/logo-mark.webp"},
		},
		"whatsapp":    "552166517",
		"whatsappTel": "0552166517",
	})
}
