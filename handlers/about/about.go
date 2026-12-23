package about

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Testimonial struct {
	Quote  string `json:"quote"`
	Author string `json:"author"`
	Role   string `json:"role"`
}

type Link struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type POV struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("About", inertia.Props{
		"bio":      "David Bortey is a self-taught designer and occasional frontend developer based in Ghana. I work across diverse projects from in-house initiatives to public platforms, schools, healthcare, and transit systems. My background blends creative and technical work, and I use both to ship things that are useful and beautiful.",
		"services": "I design logos and identity systems, build websites, conduct user research, and create mobile apps and graphic design. Each project is an opportunity to combine craft with function.",
		"expertise": []string{
			"UI and UX design",
			"Front end development",
			"Brand and identity systems",
			"AI engineering",
		},
		"testimonials": []Testimonial{
			{Quote: "David is a thoughtful, thorough, and patient IT and graphics guru that has been instrumental in the brand and web management for Heel the World. He has great communication skills, is persistent, solution oriented, reliable, and the first person in the industry I would call on or recommend.", Author: "Fredrick", Role: "CEO of Heel the World"},
			{Quote: "I couldn't be happier with the website David built for me. From initial concepts to the final launch, his attention to detail, technical skills, and design sense made the whole process effortless.", Author: "Owusu", Role: "CEO of Kapitalpool"},
			{Quote: "Placeholder testimonial to replace with a real one.", Author: "Ayla Stevenson", Role: "Marketing & design"},
		},
		"pov": []POV{
			{Title: "Currently", Body: "I balance freelance design gigs with my day job as a security guard at Ghana Ports. Alongside that, I'm actively investing in my creative career path."},
			{Title: "Offline", Body: "When I'm off duty and not buried in projects, I recharge by diving into tech conferences, church activities, or simply unwinding with manga and video games."},
			{Title: "Online", Body: "Most of my work lives on the web - design files, code, and the occasional AI experiment."},
		},
		"links": []Link{
			{Label: "Linkedin", Href: "https://www.linkedin.com/in/dbortey"},
			{Label: "Github", Href: "https://github.com/dbortey"},
		},
	})
}
