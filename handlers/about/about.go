package about

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type BioParagraph struct {
	Lead string `json:"lead"`
	Text string `json:"text"`
}

type Testimonial struct {
	Quote  []string `json:"quote"`
	Author string   `json:"author"`
	Role   string   `json:"role"`
}

type Expertise struct {
	Slug string `json:"slug"`
	Src  string `json:"src"`
	Alt  string `json:"alt"`
}

type LifeCard struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Social struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value string `json:"value"`
	Href  string `json:"href"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("About", inertia.Props{
		"heading": "Some Context",
		"bio": []BioParagraph{
			{
				Lead: "David Bortey ",
				Text: "is a self‑taught designer and occasional frontend developer based in Ghana.",
			},
			{
				Text: "I work across diverse projects from in‑house initiatives to public platforms, schools, healthcare, and transit systems. My background blends creative and technical experiences: I studied software engineering, completed army boot camp, and explored User experience design, SEO, business founders and AI courses.",
			},
			{
				Text: "I design logos and identity systems, build websites, conduct user research, and create mobile apps and graphic design. Each project is an opportunity to combine problem‑solving with visual storytelling.",
			},
		},
		"testimonials": []Testimonial{
			{
				Quote: []string{
					"David is a thoughtful, thorough, and patient IT and graphics guru that has been instrumental in the brand and web management for Heel the World for the past 5 years",
					"He has great communication skills, is persistent, solution oriented, reliable and the first person in the industry I would call on or recommend when working on a new project",
				},
				Author: "Fredrick",
				Role:   "CEO of Heel the world",
			},
			{
				Quote: []string{
					"I couldn't be happier with the website David built for me. From initial concepts to the final launch, his attention to detail, technical skills, and design sense were top notch. He took the time to understand my requirements, kept everything organized, and delivered a seamless, modern site, CMS and mobile app that functions flawlessly. Highly recommended to anyone looking to elevate their online presence!",
				},
				Author: "Owusu",
				Role:   "CEO of Kapitalpool",
			},
		},
		"expertise": []Expertise{
			{Slug: "figma", Src: "/images/Figma-Emblem.png", Alt: "Figma"},
			{Slug: "antigravity", Src: "/images/google-antigravity.webp", Alt: "Google Antigravity"},
			{Slug: "supabase", Src: "/images/supabase.webp", Alt: "Supabase"},
			{Slug: "wordpress", Src: "/images/WordPress_blue_logo.svg_.webp", Alt: "WordPress"},
			{Slug: "shopify", Src: "/images/shopify-logo-png_seeklogo-273895.png", Alt: "Shopify"},
			{Slug: "webflow", Src: "/images/webflow-icon.webp", Alt: "Webflow"},
			{Slug: "claude", Src: "/images/Claude_AI_symbol.svg_.webp", Alt: "Claude"},
		},
		"life": []LifeCard{
			{
				Title: "Work",
				Body:  "Currently, I balance freelance design gigs with my day job as a security guard at Ghana Ports. Alongside that, I’m actively investing in my creative career path taking courses, sharpening my skills, and steadily building the foundation to transition fully back into design.",
			},
			{
				Title: "Offline",
				Body:  "When I’m off duty and not buried in projects, I recharge by diving into tech conferences, church activities, or simply unwinding with manga and video games. I also make time for the people who matter most family and friends because those moments keep me balanced and inspired.",
			},
		},
		"socials": []Social{
			{ID: "whatsapp", Label: "WhatsApp", Value: "055 2166 517", Href: "tel:0552166517"},
			{
				ID:    "linkedin",
				Label: "Linkedin",
				Value: "David Bortey",
				Href:  "https://www.linkedin.com/in/davidborteydesigner?utm_source=share_via&utm_content=profile&utm_medium=member_android",
			},
			{ID: "github", Label: "Github", Value: "dbortey", Href: "https://github.com/dbortey"},
		},
	})
}
