# MrBortey Portfolio - Design Spec

Date: 2026-12-23
Status: awaiting review
Project root: `C:\Users\diyvo\Documents\New Git\mrbortey`

## 1. Context

David Bortey's portfolio (currently WordPress + Mosaic Builder at `mrborctey.switgh.com`) is being rebuilt as a Laravel Go application with the same design, faithfully reproduced. The owner is a designer turned front-end developer. The existing design is intentional and responsive behavior (mobile / tablet / desktop) is a critical success criterion.

Source material: Mosaic theme export (`ThemeExport -Blank - Pagekit 02.zip`, extracted to `wp-export/`). The export contains design tokens, page structures, text content, and image attachments.

## 2. Goals

- 1:1 visual fidelity with the existing design at three sizes: mobile (<=767px), tablet (<=1079px), desktop (>=1080px).
- Same content and navigation, plus a Works gallery with case-study pages.
- File-based content editing (no CMS, no admin panel).
- Contact form that emails mrdbortey@gmail.com.
- Deployable as a single Go binary on Hostinger at `mrbortey.switgh.com`.

## 3. Non-goals

- Blog, 404 template, Archive, Single templates from the export (out of scope; standard 404 handling only).
- Admin panel, authentication, user accounts.
- Database-backed project content (SQLite is used only for framework bookkeeping such as sessions/jobs).

## 4. Stack

- **Laravel Go** (official, beta) - Go 1.27+, built on `net/http`.
- **Inertia + React + TypeScript + Tailwind**, Vite Plus (official scaffold: `laravel new --go`).
- **SQLite** for sessions/jobs; no PostgreSQL needed.
- Mail over SMTP (Gmail app password or transactional service such as Resend).
- Host: Hostinger VPS (Go binary via systemd, nginx reverse proxy + HTTPS), domain `mrbortey.switgh.com`.

Local prerequisite: upgrade Go 1.26 -> 1.27+.

## 5. Design system

Extracted from the Mosaic export (authoritative values):

- **Fonts**: Coda (display/headings, fallback Courier), Inter (body) - both Google Fonts.
- **Colors**:
  - Primary `#3B0764`, hover/secondary `#581C87`, darker `#6B21A8`, `#4C1C72`
  - Accent violet `#8B5CF6`, accent amber `#F59E0B` / light `#FDE68A`
  - Off-white `#F3E8FF`, white `#FFFFFF`
  - Heading text `#0D0D0D`, paragraph `#383838`
  - Transparent black `rgba(4,4,45,0.4)`, transparent white `rgba(255,255,255,0.25)`
- **Spacing scale**: 4/8/12/14/16/18/20/24/32/40/80/120px; 12-column grid, column = 72px, wide = 1216px, content = 800px.
- **Radius**: pill/full `999px` where used in the original.
- **Shadows**: named set from export (S/M/L/XL, "lefty shadow", button inset, flare inner).
- **Breakpoints** (from export, not Tailwind defaults): Mobile max-width 767px, Tablet max-width 1079px.
- Tokens are implemented as CSS variables + Tailwind theme extension.

## 6. Pages

Shared shell from the master template: nav labels **Home, Works, About Me, Expertise, Start A-Project**.

- Desktop: left nav sidebar + content area. Mobile: vertical rotated-label nav rail, stacked hero.
- **Home `/`**: hero ("David Bortey. Creates Designs" + tagline), skill bars (UI/UX 93%, Front end 84%, AI engineering 88%), photo card (Design Engineer / AI-Powered), tech pills (Figma, WordPress, Supabase, Shopify, Claude, Antigravity), Draper quote, Mail Me form + WhatsApp panel (+233 552 166 517), CTAs "See My Designs / My Works".
- **About `/about`**: "Some Context" bio, services blurb, Expertise section (nav "Expertise" anchors here), testimonials (Fredrick - CEO Heel the World, Owusu - CEO Kapitalpool, one placeholder to replace), "My POV" (Currently / Offline / Online), LinkedIn + GitHub links.
- **Works `/works`**: gallery grid of project cards.
- **Work detail `/works/{slug}`**: cover, title, meta (role, year, tools), markdown body with images. 404 for unknown slug.
- **Contact `/contact`**: "Start A-Project" - contact form, mailto and WhatsApp links. The Home page "Mail Me" panel reuses the same form component; both post to `POST /contact`.

## 7. Content model (file-based)

```md
content/projects/any-project-name.md
---
title: Project Name
year: 2025
role: UI/UX, Front end
tools: [Figma, WordPress]
cover: /images/works/project-name.webp
summary: One-line card description
---
Markdown body...
```

- `content/site.json`: nav labels, skills, tech pills, testimonials, socials, contact details.
- Go parses front matter + renders markdown at request time. Adding a project = adding one `.md` file.
- Images: extracted from the export `attachments/` into `public/images/`.
- ~10 projects expected; placeholders initially, owner fills content over time.

## 8. Contact flow

- `POST /contact`: Inertia CSRF, server-side validation (name, valid email, message), honeypot field, throttle (5/min/IP).
- Mail sent to mrdbortey@gmail.com via SMTP, Reply-To = visitor. Success feedback matches original ("Thank you! Your submission has been received.").
- Secrets in `.env`; Gmail app password (or Resend) provided by owner at setup.

## 9. Testing & verification

- Go HTTP tests: every page route returns 200 with the correct Inertia component; `/works/{slug}` 404 for unknown slug; contact validation cases; fake mailer asserts send.
- Playwright screenshots at 390px / 820px / 1440px compared against the original site views; iterate until visually matched.

## 10. Milestones

1. Scaffold Laravel Go app (Go 1.27 upgrade), repo init.
2. Token port (fonts/colors/spacing/breakpoints) + shared shell/nav.
3. Home page.
4. About page.
5. Works gallery + detail template + content loader.
6. Contact page + mail flow.
7. Responsive polish + visual comparison passes.
8. Tests, deployment setup for Hostinger.
