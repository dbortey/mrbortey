package content

type Paragraph struct {
	Text     string `json:"text"`
	Emphasis string `json:"emphasis,omitempty"`
}

type Screenshot struct {
	Src    string `json:"src"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Project struct {
	Slug         string       `json:"slug"`
	Title        string       `json:"title"`
	Cover        string       `json:"cover"`
	SiteURL      string       `json:"siteUrl"`
	SiteLabel    string       `json:"siteLabel"`
	LinkInline   bool         `json:"linkInline,omitempty"`
	Role         string       `json:"role"`
	RoleText     string       `json:"roleText"`
	TLDR         Paragraph    `json:"tldr"`
	Goals        []string     `json:"goals"`
	Process      []Paragraph  `json:"process"`
	Screenshots  []Screenshot `json:"screenshots"`
	Deliverables []string     `json:"deliverables"`
}

var projects = []Project{
	{
		Slug:      "einheit",
		Title:     "Einheit",
		Cover:     "/images/works/einheit.webp",
		SiteURL:   "https://einheit.co/",
		SiteLabel: "einheit.co",
		Role:      "Designer",
		RoleText:  "I shaped the visual direction in Figma, working hand‑in‑hand with the client to translate their vision into a polished interface.",
		TLDR:      Paragraph{Text: "A clean, bold one‑pager designed to convert. With oversized headings, crisp layout choices, and a focus on simplicity, Einheit’s site reached a 90% conversion rate.", Emphasis: "90% conversion rate"},
		Goals: []string{
			"– Build a straightforward one‑page experience that feels effortless",
			"– Use large display headings to make the message unmissable",
			"– Keep the UI clean, modern, and free of clutter",
		},
		Process: []Paragraph{
			{Text: "The process was smooth and collaborative. I designed directly in Figma, refining typography and spacing to give Einheit’s brand a confident voice. Once approved, the designs were handed off to development without friction. The final site not only met the brief but performed impressively, driving conversions at 90%.", Emphasis: "90%"},
		},
		Screenshots: []Screenshot{
			{Src: "/images/works/screens/einheit-1.webp", Width: 1024, Height: 526},
		},
		Deliverables: []string{
			"– Full one‑page website design in Figma",
			"– Clear typographic hierarchy with bold headings",
			"– Minimal, conversion‑focused UI system",
			"– Developer handoff package with assets and specs",
		},
	},
	{
		Slug:      "my-escrow-africa",
		Title:     "My Escrow Africa",
		Cover:     "/images/works/my-escrow-africa.webp",
		SiteURL:   "https://myescrow.africa/",
		SiteLabel: "myescrow.africa",
		Role:      "Designer & Developer",
		RoleText:  "Led end‑to‑end: Figma design system, interactive prototypes, Webflow implementation, and exported production code for client integration.",
		TLDR:      Paragraph{Text: "Designed and built a mission‑driven website in Figma and Webflow that guided visitors through a clear problem → solution path, turning 84% of qualified visitors into clients.", Emphasis: "84% of qualified visitors into clients"},
		Goals: []string{
			"-Clarify messaging so visitors immediately understand how escrow secures transactions and what next steps to take.",
			"-Create a reusable Figma design system to support Escrow Africa’s multi-currency expansion and content growth.",
			"-Ship a production Webflow build that perfectly matches the high-fidelity design and can be exported for internal developer integration.",
			"-Prioritize accessibility, performance, and trust across local and global devices.",
		},
		Process: []Paragraph{
			{Text: "-Problem framed clearly: Distilled complex financial security concepts into a single, scannable value proposition that builds instant trust for both local clients and the African diaspora."},
			{Text: "-Guided experience: Used a structured three-step information architecture (Agree, Secure, Verify) alongside progressive disclosure for pricing and FAQs to lead visitors seamlessly from curiosity to transactional trust."},
			{Text: "-Execution and handoff: Cleanly translated the Figma design system into an optimized, maintainable Webflow build. Delivered a clean, exported production code bundle so the client’s engineering team could seamlessly embed the front-end into their secure escrow ecosystem."},
		},
		Screenshots: []Screenshot{
			{Src: "/images/works/screens/my-escrow-africa-1.webp", Width: 1024, Height: 529},
			{Src: "/images/works/screens/my-escrow-africa-2.webp", Width: 1024, Height: 535},
			{Src: "/images/works/screens/my-escrow-africa-3.webp", Width: 1024, Height: 527},
		},
		Deliverables: []string{
			"-Figma source file with financial UI design system and responsive layouts.",
			"-Webflow project featuring clean CSS classes, components, and interactive flows.",
			"-Exported production code bundle (HTML/CSS/JS/assets) ready for ecosystem integration.",
			"-Integration guide detailing custom component handoff and future content updates.",
		},
	},
	{
		Slug:      "melz-logistics",
		Title:     "Melz Logistics",
		Cover:     "/images/works/melz-logistics.webp",
		SiteURL:   "https://melzlogistics.com/",
		SiteLabel: "melzlogistics.com",
		Role:      "Lead designer & developer",
		RoleText:  "Designed the UI/UX in Figma and implemented the site in WordPress; collaborated closely with the client’s project manager to align content, trust signals, and conversion goals.",
		TLDR:      Paragraph{Text: "Designed and built Melz Logistics’ WordPress site to clearly communicate freight forwarding services and lead visitors to request quotes a conversion focused redesign that achieved an 89% conversion rate through tighter messaging, trust signals, and streamlined CTAs.", Emphasis: "89% conversion rate"},
		Goals: []string{
			"Clarify service offering so visitors immediately understand Melz’s freight forwarding and logistics capabilities.",
			"Increase quote requests and leads by reducing friction between discovery and contact.",
			"Build trust for first time shippers with clear credentials, service areas, and process explanations.",
			"Deliver a maintainable WordPress site the client can update via their project manager.",
			"Optimize for conversion across desktop and mobile with fast load times and clear CTAs.",
		},
		Process: []Paragraph{
			{Text: "Discovery & alignment: Worked with the client’s project manager to audit existing content, identify high value user intents (quote, track shipment, contact), and prioritize messaging that reduces hesitation."},
			{Text: "Design in Figma: Created a focused information architecture and component library (hero, services, process, testimonials, contact) to make the value proposition scannable and the path to a quote obvious."},
			{Text: "WordPress implementation: Built the site in WordPress, mapping Figma components to reusable templates and blocks so the client could update services and case studies without developer help."},
			{Text: "Conversion optimization: Placed primary CTAs (Get a Quote / Contact) in the hero and repeated them at logical intervals; simplified the quote path to minimize fields and steps."},
			{Text: "Trust & credibility: Highlighted service areas, client logos, and a clear process to reassure first‑time shippers and reduce perceived risk."},
			{Text: "Collaboration & iteration: Ran quick A/B checks with the project manager on headline variants and CTA copy; iterated until the higher performing variants were stable."},
			{Text: "Outcome & handoff: Delivered the WordPress site and a short maintenance guide; the client’s PM continued content updates while conversion remained high."},
		},
		Screenshots: []Screenshot{
			{Src: "/images/works/screens/melz-logistics-1.webp", Width: 1024, Height: 535},
			{Src: "/images/works/screens/melz-logistics-2.webp", Width: 1024, Height: 506},
			{Src: "/images/works/screens/melz-logistics-3.webp", Width: 1024, Height: 534},
		},
		Deliverables: []string{
			"Figma source file with component library and responsive layouts.",
			"Production WordPress site with reusable templates and block patterns.",
			"Quote request flow optimized for minimal friction.",
			"Trust elements: service areas, process steps, testimonials/logos.",
			"Handoff docs for the client project manager: how to update content, swap hero CTAs, and add case studies.",
			"Post‑launch support: quick iterations on headline/CTA copy with the PM to reach the 89% conversion target.",
		},
	},
	{
		Slug:       "kapitalpool",
		Title:      "Kapital Pool",
		Cover:      "/images/works/kapitalpool.webp",
		SiteURL:    "https://kapitalpool.com/",
		SiteLabel:  "kapitalpool.com",
		LinkInline: true,
		Role:       "Lead product designer & engineer",
		RoleText:   "designed the UI/UX in Figma, built the public site and member portal in Webflow and custom code, implemented the admin CMS and multi‑step member registration flow, developed a web app and a native Android app (Android Studio), and exported/integrated production code for the client’s workflow.",
		TLDR:       Paragraph{Text: "Designed and shipped KapitalPool’s first online presence: a conversion focused registration flow, member portal, admin CMS, web app, and native Android app. By prioritizing registration and removing friction, the product converted ~80% of qualified visitors into members.", Emphasis: "~80%"},
		Goals: []string{
			"Get members signed up fast: prioritize a multi‑step registration that captures verified members before building the rest of the site.",
			"Deliver a maintainable CMS and admin portal: so the client can manage members, plans, and payouts.",
			"Create a clear public site :that communicates trust and the savings product for first‑time online users.",
			"Ship cross‑platform access: responsive web, web app, and native Android app.",
			"Optimize for conversion and compliance: verification, secure data capture, and minimal friction.",
		},
		Process: []Paragraph{
			{Text: "Start with registration: We launched the multi‑step member registration first to validate demand and capture members immediately; this reduced time‑to‑value and let the client begin onboarding before the full CMS and landing page were complete."},
			{Text: "Design → Build loop: Designed components and flows in Figma, iterated quickly with prototypes, then implemented them in Webflow and custom code for the portal and CMS."},
			{Text: "Member portal & CMS: Built an admin CMS for member management and a member portal with account overview, savings plans, and transaction history."},
			{Text: "Web app and native Android app: Developed a progressive web app and a native Android app (Android Studio) so members could access accounts on mobile and offline‑capable contexts."},
			{Text: "AI‑assisted engineering: Used Google Antigravity and Claude to accelerate engineering tasks (code scaffolding, data validation routines, and test generation) while keeping final implementation and security checks manual."},
			{Text: "Performance & trust: Implemented verification flows, secure form handling, and lightweight UI to keep load times low and build trust for first‑time online savers."},
			{Text: "Export & integration: Exported production code and provided integration notes so the client could embed the site and portal into their internal workflow."},
		},
		Screenshots: []Screenshot{
			{Src: "/images/works/screens/kapitalpool-1.webp", Width: 1024, Height: 532},
			{Src: "/images/works/screens/kapitalpool-2.webp", Width: 1024, Height: 549},
			{Src: "/images/works/screens/kapitalpool-3.webp", Width: 1024, Height: 441},
		},
		Deliverables: []string{
			"Multi‑step member registration flow (responsive) with verification hooks.",
			"Public landing page (responsive) that explains product, benefits, and trust signals.",
			"Member portal (web) with account dashboard, savings plans, and transaction history.",
			"Admin CMS for member management, plan configuration, and reporting.",
			"Web app (PWA) for mobile web access.",
			"Native Android app built in Android Studio.",
			"Exported production code bundle and integration guide for embedding into the client’s systems. Figma source file with design system, components, and responsive specs.",
			"Documentation: onboarding for admins, how to update content, and how to extend the registration flow.",
		},
	},
	{
		Slug:       "fish-africa",
		Title:      "Fish Africa",
		Cover:      "/images/works/fish-africa.webp",
		SiteURL:    "https://letsfish.africa/",
		SiteLabel:  "letsfish.africa",
		LinkInline: true,
		Role:       "Designer & Developer",
		RoleText:   "Led end‑to‑end: Figma design system, interactive prototypes, Webflow implementation, and exported production code for client integration.",
		TLDR:       Paragraph{Text: "Designed and built a mission‑driven website in Figma and Webflow that guided visitors through a clear problem → solution path, turning 87% of qualified visitors into clients.", Emphasis: ""},
		Goals: []string{
			"– Clarify messaging so visitors immediately understand purpose and next steps",
			"– Create a reusable Figma design system for consistent content growth.",
			"– Ship a production Webflow build that matches the design and can be exported for client integration.",
			"– Prioritize accessibility and performance across devices.",
		},
		Process: []Paragraph{
			{Text: "– Problem framed clearly: distilled the client’s goals and visitor needs into a single, scannable value proposition that set expectations immediately."},
			{Text: "– Guided experience: used a prioritized information architecture, strong CTAs, and progressive disclosure to lead visitors from awareness to trust to action."},
			{Text: "– Execution and handoff: translated the Figma design system into a maintainable Webflow build, optimized for accessibility and performance, and delivered exportable code so the client could embed the site into their workflow without friction."},
		},
		Screenshots: []Screenshot{
			{Src: "/images/works/screens/fish-africa-1.webp", Width: 1024, Height: 503},
			{Src: "/images/works/screens/fish-africa-2.webp", Width: 1024, Height: 454},
			{Src: "/images/works/screens/fish-africa-3.webp", Width: 1024, Height: 457},
		},
		Deliverables: []string{
			"– Figma source file with design system and responsive layouts.",
			"– Webflow project with symbols, classes, and interactions.",
			"– Exported production code bundle (HTML/CSS/JS/assets).",
			"– Integration guide explaining embedding and content updates.",
		},
	},
}

func All() []Project { return projects }

func Find(slug string) (Project, bool) {
	for _, project := range projects {
		if project.Slug == slug {
			return project, true
		}
	}
	return Project{}, false
}

func Other(slug string, limit int) []Project {
	related := make([]Project, 0, limit)
	for _, project := range projects {
		if project.Slug == slug {
			continue
		}
		related = append(related, project)
		if len(related) == limit {
			break
		}
	}
	return related
}
