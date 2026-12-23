# MrBortey Portfolio Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild David Bortey's WordPress portfolio as a Laravel Go + Inertia React site with 1:1 design fidelity, a Works gallery with case-study pages, file-based content, and an email contact form.

**Architecture:** Single Laravel Go application (official scaffold) serving Inertia pages: Home, About, Works index/detail, Contact. Project case studies are markdown files parsed by a small Go `content` package. Contact submissions are validated server-side and emailed via SMTP. Deployed as one Go binary on a Hostinger VPS at `mrbortey.switgh.com`.

**Tech Stack:** Go 1.27+, Laravel Go (beta), Inertia + React + TypeScript + Tailwind, Vite Plus, SQLite, goldmark (markdown), SMTP mail.

**Spec:** `docs/superpowers/specs/2026-12-23-mrbortey-portfolio-design.md`

## Global Constraints

- Go 1.27+ required (machine currently has 1.26 - upgrade first).
- Node 22.18+ (machine has 24 - OK).
- Domain: `mrbortey.switgh.com`; contact email target: `mrdbortey@gmail.com`.
- Breakpoints: mobile max-width **767px**, tablet max-width **1079px** (from WP export).
- Fonts: **Coda** (display), **Inter** (body) - Google Fonts.
- Colors (exact): Primary `#3B0764`, hover `#581C87`, darker `#6B21A8`, accent violet `#8B5CF6`, accent amber `#F59E0B`, off-white `#F3E8FF`, heading `#0D0D0D`, text `#383838`, transparent-black `rgba(4,4,45,0.4)`, transparent-white `rgba(255,255,255,0.25)`.
- Nav labels: Home, Works, About Me, Expertise, Start A-Project.
- No auth, no admin. Content is file-based only.
- Design source of truth: `wp-export/` (Mosaic export) + live views of the original site.

## Review Focus

- A project `.md` with malformed front matter must be skipped with a log line, never crash the site.
- Slug values like `../secret` or `foo/bar` must 404 - the loader must never read outside `content/projects`.
- Contact form fields carrying HTML or header-injection characters (`\r\n` in email/name) must be rejected or sanitized before mail is sent.
- A project referencing a missing cover image must still render (placeholder), not 500.
- Very long project titles / summaries must not break gallery cards, at 320px width too.

---

### Task 1: Toolchain upgrade and Laravel Go scaffold

**Files:**
- Create: project scaffold in `C:\Users\diyvo\Documents\New Git\mrbortey` (go.mod, main.go, bootstrap/, routes/, handlers/, resources/, tests/)
- Modify: `.gitignore`

**Interfaces:**
- Produces: running dev server (`npm run dev`) at `http://127.0.0.1:8000`; module name `app`; `tests.New(t)` test harness; `bootstrap.Options()`.

- [ ] **Step 1: Upgrade Go to 1.27+**

Run: `winget upgrade GoLang.Go` (if Go wasn't installed via winget: download the 1.27+ installer from https://go.dev/dl/)
Verify: `go version` → `go1.27` or later. Do not continue on 1.26 - the framework requires 1.27.

- [ ] **Step 2: Scaffold the app**

Follow https://laravel.com/go/docs/0.x/installation (workspace setup). Until the first tagged release, the app builds against a local copy of the framework via a `replace` in `go.mod`:
```powershell
git clone https://github.com/laravel/go.git mrbortey-app
git clone https://github.com/laravel/go-framework.git go-framework
# follow the workspace setup page to wire the replace line, then work inside mrbortey-app
```
Expected outcome: app skeleton with `bootstrap/app.go`, `routes/web.go`, `handlers/welcome/`, `resources/js/pages/Welcome.tsx`, `tests/feature/welcome_test.go`.
Move contents into `C:\Users\diyvo\Documents\New Git\mrbortey` if the scaffold lands elsewhere.

- [ ] **Step 3: Install dependencies and verify dev server**

Run: `npm install` then `npm run dev`.
Expected: welcome page at `http://127.0.0.1:8000`. Stop the server after verifying.

- [ ] **Step 4: Configure database for tests**

Check the database drivers listed in `bootstrap/app.go`. If SQLite is available, set in `.env` and `.env.testing`:
```
DATABASE_URL=sqlite3://storage/app/database.sqlite
```
If only PostgreSQL is supported, install it: `winget install PostgreSQL.PostgreSQL.17`, create a role/db, and set `DATABASE_URL=postgres://postgres@127.0.0.1/laravel`.

- [ ] **Step 5: Run the scaffold tests**

Run: `go test ./...`
Expected: PASS (welcome + api version tests).

- [ ] **Step 6: Git init and first commit**

```powershell
git init
git add -A
git commit -m "chore: scaffold Laravel Go application"
```
Add `wp-export/` and `analyze_export.py` to `.gitignore` (source material stays on disk, not in the repo).

---

### Task 2: Design tokens, fonts, and base styles

**Files:**
- Modify: `resources/css/app.css`
- Create: `resources/js/types/site.ts`

**Interfaces:**
- Produces: CSS variables `--color-primary`, `--color-primary-hover`, `--color-primary-dark`, `--color-accent`, `--color-accent-amber`, `--color-surface`, `--color-ink`, `--color-body`, `--color-glass-dark`, `--color-glass-light`; Tailwind utilities `bg-primary`, `text-ink`, `font-display`, `font-body`; breakpoints `mobile:` (max 767) and `tablet:` (max 1079).

- [ ] **Step 1: Add fonts to the root view**

In `resources/views/app.html` `<head>`:
```html
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Coda:wght@400;800&family=Inter:wght@100;300;400;500;700;900&display=swap" rel="stylesheet">
```

- [ ] **Step 2: Write tokens in `resources/css/app.css`**

```css
@import "tailwindcss";

@theme {
  --color-primary: #3B0764;
  --color-primary-hover: #581C87;
  --color-primary-dark: #6B21A8;
  --color-accent: #8B5CF6;
  --color-accent-amber: #F59E0B;
  --color-surface: #F3E8FF;
  --color-ink: #0D0D0D;
  --color-body: #383838;
  --color-glass-dark: rgba(4, 4, 45, 0.4);
  --color-glass-light: rgba(255, 255, 255, 0.25);
  --font-display: "Coda", "Courier New", monospace;
  --font-body: "Inter", system-ui, sans-serif;
  --radius-pill: 999px;
  --breakpoint-mobile: 767px;
  --breakpoint-tablet: 1079px;
}

body {
  font-family: var(--font-body);
  color: var(--color-body);
}
```

- [ ] **Step 3: Verify**

Run: `npm run build`
Expected: build succeeds with no CSS errors. Visually confirm `font-display` renders Coda by temporarily using it on the welcome page heading.

- [ ] **Step 4: Commit**

```powershell
git add resources/css/app.css resources/views/app.html
git commit -m "feat: port design tokens and fonts from WordPress export"
```

---

### Task 3: Shared shell layout (nav)

**Files:**
- Create: `resources/js/components/SiteLayout.tsx`, `resources/js/components/NavRail.tsx`
- Modify: `resources/js/app.tsx` (persistent layout)
- Test: Playwright check in `tests/visual/shell.spec.py`

**Interfaces:**
- Produces: `<SiteLayout>` wrapping every page; nav items `[{label:"Home",href:"/"},{label:"Works",href:"/works"},{label:"About Me",href:"/about"},{label:"Expertise",href:"/about#expertise"},{label:"Start A-Project",href:"/contact"}]`.

- [ ] **Step 1: Write the failing visual test**

`tests/visual/shell.spec.py` (Playwright, run against dev server):
```python
from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    b = p.chromium.launch(headless=True)
    for width in (390, 820, 1440):
        page = b.new_page(viewport={"width": width, "height": 900})
        page.goto("http://127.0.0.1:8000/")
        page.wait_for_load_state("networkidle")
        nav = page.locator("nav")
        assert nav.count() == 1, f"expected one nav at {width}px"
        for label in ("Home", "Works", "About Me", "Expertise", "Start A-Project"):
            assert nav.get_by_text(label).count() >= 1, f"missing {label} at {width}px"
        page.close()
    b.close()
print("shell OK")
```

- [ ] **Step 2: Run it to verify it fails**

Run dev server (`npm run dev`) in one terminal, then: `python tests/visual/shell.spec.py`
Expected: FAIL - no nav element.

- [ ] **Step 3: Implement `NavRail` and `SiteLayout`**

`NavRail.tsx` - desktop: vertical sidebar with pill buttons; mobile: horizontal/rotated-label rail per original:
```tsx
import { Link, usePage } from '@inertiajs/react';

const items = [
  { label: 'Home', href: '/' },
  { label: 'Works', href: '/works' },
  { label: 'About Me', href: '/about' },
  { label: 'Expertise', href: '/about#expertise' },
  { label: 'Start A-Project', href: '/contact' },
];

export default function NavRail() {
  const { url } = usePage();
  return (
    <nav className="flex flex-row gap-2 p-3 tablet:flex-col tablet:gap-4 tablet:p-6 mobile:gap-1">
      {items.map((item) => {
        const active = url === item.href || (item.href !== '/' && url.startsWith(item.href.split('#')[0]));
        return (
          <Link
            key={item.label}
            href={item.href}
            className={`rounded-[var(--radius-pill)] border-2 border-primary/60 px-4 py-3 font-display text-sm transition-colors
              ${active ? 'bg-surface text-primary' : 'bg-primary text-surface hover:bg-primary-hover'}`}
          >
            <span className="tablet:inline mobile:inline-block">{item.label}</span>
          </Link>
        );
      })}
    </nav>
  );
}
```
`SiteLayout.tsx`:
```tsx
import type { ReactNode } from 'react';
import NavRail from './NavRail';

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-screen bg-primary text-surface tablet:flex">
      <div className="tablet:w-[220px] tablet:shrink-0">
        <NavRail />
      </div>
      <main className="flex-1 p-4 tablet:p-8">{children}</main>
    </div>
  );
}
```
Wire it as the persistent layout in `app.tsx` (Inertia `createInertiaApp` layout callback).

- [ ] **Step 4: Run test to verify it passes**

Run: `python tests/visual/shell.spec.py`
Expected: `shell OK`

- [ ] **Step 5: Commit**

```powershell
git add resources/js/components resources/js/app.tsx tests/visual/shell.spec.py
git commit -m "feat: shared shell with responsive nav rail"
```

---

### Task 4: Home page

**Files:**
- Create: `handlers/home/home.go`, `resources/js/pages/Home.tsx`, `resources/js/components/SkillBar.tsx`, `resources/js/components/TechPills.tsx`
- Modify: `routes/web.go`
- Test: `tests/feature/home_test.go`

**Interfaces:**
- Consumes: `SiteLayout`, tokens from Task 2.
- Produces: `home.Show(r *web.Request) *web.Response` rendering `Home` with props `{skills: [{label, value}], pills: []string, whatsapp: string}`; route `/` named `home`.

- [ ] **Step 1: Write the failing test**

`tests/feature/home_test.go`:
```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomePageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertPropCount("skills", 3).
		AssertProp("skills.0.label", "UI and UX").
		AssertProp("skills.0.value", 93)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestHomePageRenders -v`
Expected: FAIL - 404 or missing component.

- [ ] **Step 3: Implement handler and route**

`handlers/home/home.go`:
```go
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
		"skills":   []Skill{{"UI and UX", 93}, {"Front end", 84}, {"AI engineering", 88}},
		"pills":    []string{"Figma", "WordPress", "Supabase", "Shopify", "Claude", "Antigravity"},
		"whatsapp": "+233552166517",
	})
}
```
`routes/web.go`:
```go
route.Get("/", home.Show).Name("home")
```

- [ ] **Step 4: Implement `Home.tsx`**

Structure (classes from tokens; match `wp-export` Home template + original screenshots):
```tsx
import { Link } from '@inertiajs/react';
import SkillBar from '../components/SkillBar';
import TechPills from '../components/TechPills';

type Props = {
  skills: { label: string; value: number }[];
  pills: string[];
  whatsapp: string;
};

export default function Home({ skills, pills, whatsapp }: Props) {
  return (
    <div className="mx-auto max-w-[1216px]">
      <section className="relative rounded-2xl bg-[url('/images/hero-bg.webp')] bg-cover p-6 tablet:p-10">
        <h1 className="font-display text-[clamp(2.5rem,8vw,5.5rem)] uppercase leading-none text-surface">
          David Bortey. Creates Designs
        </h1>
        <p className="mt-4 max-w-[560px] text-lg text-surface/90">
          I design and build beautifully simple things, and I love what I do.
        </p>
        <div className="mt-8 grid gap-6 tablet:grid-cols-[1fr_320px]">
          <div className="space-y-3">
            {skills.map((s) => <SkillBar key={s.label} {...s} />)}
            <TechPills pills={pills} />
          </div>
          <aside className="rounded-xl border-2 border-accent bg-primary-dark/60 p-4 text-center">
            <img src="/images/david-portrait.webp" alt="David Bortey" className="w-full rounded-lg" />
            <p className="font-display text-3xl uppercase text-surface">David</p>
            <p className="text-surface/80">Design Engineer</p>
            <span className="mt-2 inline-block rounded-[999px] bg-accent px-4 py-1 text-sm text-white">AI-Powered</span>
          </aside>
        </div>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link href="/works" className="rounded-[999px] bg-surface px-6 py-3 font-medium text-primary">See My Designs</Link>
          <Link href="/contact" className="rounded-[999px] border-2 border-surface px-6 py-3 text-surface">Start A-Project</Link>
        </div>
      </section>
    </div>
  );
}
```
`SkillBar.tsx`:
```tsx
export default function SkillBar({ label, value }: { label: string; value: number }) {
  return (
    <div className="grid grid-cols-[110px_1fr_44px] items-center gap-3 text-surface">
      <span className="text-sm italic">{label}</span>
      <div className="h-3 rounded-full border border-accent bg-primary-dark">
        <div className="h-full rounded-full bg-accent" style={{ width: `${value}%` }} />
      </div>
      <span className="text-sm">{value}%</span>
    </div>
  );
}
```
`TechPills.tsx`:
```tsx
export default function TechPills({ pills }: { pills: string[] }) {
  return (
    <div className="flex flex-wrap gap-2">
      {pills.map((p) => (
        <span key={p} className="rounded-[999px] border border-accent/60 bg-primary-hover/50 px-3 py-1 text-sm text-surface/90">{p}</span>
      ))}
    </div>
  );
}
```
Copy hero/portrait images from `wp-export/attachments/` into `public/images/`.

- [ ] **Step 5: Run tests**

Run: `go test ./tests/feature -run TestHomePageRenders -v` → PASS
Run: `python tests/visual/shell.spec.py` → still `shell OK`

- [ ] **Step 6: Commit**

```powershell
git add handlers/home resources/js/pages/Home.tsx resources/js/components routes/web.go tests/feature/home_test.go public/images
git commit -m "feat: home page"
```

---

### Task 5: About page

**Files:**
- Create: `handlers/about/about.go`, `resources/js/pages/About.tsx`
- Modify: `routes/web.go`
- Test: `tests/feature/about_test.go`

**Interfaces:**
- Produces: route `/about` named `about`; `About` page props `{bio: string, testimonials: [{quote, author, role}], links: [{label, href}], pov: [{title, body}]}`; the Expertise section carries `id="expertise"` for the nav anchor.

- [ ] **Step 1: Write the failing test**

```go
func TestAboutPageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertPropCount("testimonials", 3).
		AssertProp("links.0.label", "Linkedin")
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./tests/feature -run TestAboutPageRenders -v` → FAIL (404).

- [ ] **Step 3: Implement handler, route, page**

Handler mirrors Task 4's pattern with the copy extracted from the export:
- bio: "David Bortey is a self-taught designer and occasional frontend developer based in Ghana..."
- testimonials: Fredrick (CEO of Heel the World), Owusu (CEO of Kapitalpool), and one clearly-marked placeholder to replace.
- links: `Linkedin` → `https://www.linkedin.com/in/dbortey`, `Github` → `https://github.com/dbortey` (confirm exact handles with owner).
```go
route.Get("/about", about.Show).Name("about")
```
`About.tsx`: "Some Context" heading (font-display), bio, services paragraph, `<section id="expertise">` with Expertise content, testimonials as cards, "My POV" (Currently / Offline / Online blocks), social links. Same responsive approach as Home.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tests/feature -run TestAboutPageRenders -v` → PASS

- [ ] **Step 5: Commit**

```powershell
git add handlers/about resources/js/pages/About.tsx routes/web.go tests/feature/about_test.go
git commit -m "feat: about page"
```

---

### Task 6: Works gallery and case-study pages

**Files:**
- Create: `content/projects/example-project.md` (plus `content/site.json`), `handlers/works/works.go`, `resources/js/pages/Works/Index.tsx`, `resources/js/pages/Works/Show.tsx`, `content/content.go`
- Modify: `routes/web.go`, `go.mod` (goldmark)
- Test: `tests/feature/works_test.go`, `content/content_test.go`

**Interfaces:**
- Produces: `content.Project{Slug, Title, Year string; Role, Tools []string; Cover, Summary, Body string}`; `content.All() ([]Project, error)` sorted newest-first; `content.Find(slug string) (Project, bool)`; routes `/works` (`works.index`) and `/works/{slug}` (`works.show`).

- [ ] **Step 1: Add goldmark and write failing loader tests**

Run: `go get github.com/yuin/goldmark`
`content/content_test.go`:
```go
func TestFindRejectsTraversal(t *testing.T) {
	for _, slug := range []string{"../secret", "foo/bar", "..", ""} {
		if _, ok := content.Find(slug); ok {
			t.Fatalf("slug %q must not resolve", slug)
		}
	}
}

func TestSkipsInvalidFrontMatter(t *testing.T) {
	// write a temp project dir with one good and one malformed file,
	// point content at it, expect only the good project back
}
```

- [ ] **Step 2: Run to verify failure**

Run: `go test ./content -v` → FAIL (package functions missing).

- [ ] **Step 3: Implement `content/content.go`**

```go
package content

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
)

type Project struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Year    string   `json:"year"`
	Role    []string `json:"role"`
	Tools   []string `json:"tools"`
	Cover   string   `json:"cover"`
	Summary string   `json:"summary"`
	Body    string   `json:"body"`
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func dir() string {
	if d := os.Getenv("CONTENT_DIR"); d != "" {
		return d
	}
	return "content/projects"
}

func All() ([]Project, error) {
	entries, err := os.ReadDir(dir())
	if err != nil {
		return nil, err
	}
	projects := make([]Project, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		slug := strings.TrimSuffix(e.Name(), ".md")
		if !slugPattern.MatchString(slug) {
			continue
		}
		p, err := load(slug)
		if err != nil {
			continue // malformed file: skip, never crash
		}
		projects = append(projects, p)
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Year > projects[j].Year })
	return projects, nil
}

func Find(slug string) (Project, bool) {
	if !slugPattern.MatchString(slug) {
		return Project{}, false
	}
	p, err := load(slug)
	if err != nil {
		return Project{}, false
	}
	return p, true
}
```
`load(slug)` reads `filepath.Join(dir(), slug+".md")` (slug already regex-validated, so no traversal), splits `---` front matter, uses `gopkg.in/yaml.v3` to unmarshal into a front-matter struct, renders Body with goldmark. On any parse error return the error (caller skips).

- [ ] **Step 4: Run loader tests**

Run: `go test ./content -v` → PASS

- [ ] **Step 5: Write failing route tests**

```go
func TestWorksIndexListsProjects(t *testing.T) {
	client := tests.New(t)
	client.Get("/works").AssertOK().AssertInertia("Works/Index").AssertPropCount("projects", 1)
}

func TestUnknownSlugIs404(t *testing.T) {
	client := tests.New(t)
	client.Get("/works/does-not-exist").AssertNotFound()
	client.Get("/works/..%2Fsecret").AssertNotFound()
}
```
Run → FAIL.

- [ ] **Step 6: Implement handlers, routes, pages**

```go
// handlers/works/works.go
func Index(r *web.Request) *web.Response {
	projects, err := content.All()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Works/Index", inertia.Props{"projects": projects})
}

func Show(r *web.Request) *web.Response {
	p, ok := content.Find(r.PathValue("slug"))
	if !ok {
		return web.Abort(404)
	}
	return inertia.Render("Works/Show", inertia.Props{"project": p})
}
```
```go
route.Get("/works", works.Index).Name("works.index")
route.Get("/works/{slug}", works.Show).Name("works.show")
```
`Works/Index.tsx`: responsive card grid (`grid gap-6 mobile:grid-cols-1 tablet:grid-cols-2 desktop:grid-cols-3`) - cover image (with fallback placeholder div when cover is empty), title, year, summary, Link to detail.
`Works/Show.tsx`: back link, cover, title, meta (`role`, `year`, `tools` pills), `dangerouslySetInnerHTML` of the server-rendered markdown body inside `prose` styles.

- [ ] **Step 7: Seed one example project**

`content/projects/example-project.md`:
```md
---
title: Example Project
year: "2025"
role: [UI/UX, Front end]
tools: [Figma, WordPress]
cover: /images/works/example.webp
summary: Replace me with a real project.
---

## Overview

Body content in markdown. Delete this file once real projects exist.
```

- [ ] **Step 8: Run all tests**

Run: `go test ./...` → PASS

- [ ] **Step 9: Commit**

```powershell
git add content handlers/works resources/js/pages/Works routes/web.go tests go.mod go.sum
git commit -m "feat: works gallery and case study pages with markdown content loader"
```

---

### Task 7: Contact form and mail

**Files:**
- Create: `handlers/contact/contact.go`, `mails/contact_message.go`, `resources/views/mail/contact.html`, `resources/js/pages/Contact.tsx`
- Modify: `routes/web.go`, `.env.example`
- Test: `tests/feature/contact_test.go`

**Interfaces:**
- Consumes: Inertia `useForm`, `mailtest` fake (tests).
- Produces: `POST /contact` named `contact.store`; mailable `mails.ContactMessage{Name, Email, Message string}`; route `/contact` named `contact` rendering page `Contact`.

- [ ] **Step 1: Write failing tests**

```go
func TestContactPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/contact").AssertOK().AssertInertia("Contact")
}

func TestContactFormSendsMail(t *testing.T) {
	client := tests.New(t)
	fake := mailtest.New(client)

	client.Post("/contact", map[string]any{
		"name": "Jane", "email": "jane@example.com", "message": "Hello there",
	}).AssertRedirect()

	fake.AssertSent[appmails.ContactMessage](func(m appmails.ContactMessage) bool {
		return m.Email == "jane@example.com" && m.Message == "Hello there"
	})
}

func TestContactFormValidation(t *testing.T) {
	client := tests.New(t)
	client.Post("/contact", map[string]any{"name": "", "email": "not-an-email", "message": ""}).
		AssertRedirect().
		AssertInvalid("name").
		AssertInvalid("email").
		AssertInvalid("message")
}

func TestContactRejectsHeaderInjection(t *testing.T) {
	client := tests.New(t)
	client.Post("/contact", map[string]any{
		"name": "Jane", "email": "jane@example.com\r\nBcc: evil@example.com", "message": "Hi",
	}).AssertRedirect().AssertInvalid("email")
}
```
Run: `go test ./tests/feature -run TestContact -v` → FAIL.

- [ ] **Step 2: Implement mailable**

`mails/contact_message.go`:
```go
package mails

import (
	"go.laravel.com/mail"
)

type ContactMessage struct {
	Name    string
	Email   string
	Message string
}

func (m ContactMessage) Build() mail.Message {
	return mail.Message{
		Subject: "New project inquiry from " + m.Name,
		ReplyTo: mail.Addr(m.Email, m.Name),
		HTML:    mail.View("mail.contact", map[string]any{"name": m.Name, "email": m.Email, "message": m.Message}),
	}
}
```
(Adjust to the exact `mail.Message` fields shown in `go doc go.laravel.com/mail` - Subject, ReplyTo, HTML are the ones we need.)

- [ ] **Step 3: Implement handler and route**

```go
package contact

import (
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
)

type StoreContact struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
	Website string `json:"website"` // honeypot
}

func (f *StoreContact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
		rule.Field(&f.Website, rule.Max(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreContact]()
	if err != nil {
		return web.Fail(err)
	}
	if err := mail.To(mail.Addr("mrdbortey@gmail.com")).
		Send(r, mails.ContactMessage{Name: form.Name, Email: form.Email, Message: form.Message}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Thank you! Your submission has been received.")
	return web.Back()
}
```
```go
route.Get("/contact", contact.Page).Name("contact")
route.Post("/contact", contact.Store).Name("contact.store").Middleware(limit.Throttle(5, time.Minute))
```
(Exact throttle API per `go doc`; if the middleware helper differs, use the rate-limiting docs' pattern for 5/min per IP.)

- [ ] **Step 4: Mail view**

`resources/views/mail/contact.html` - simple `html/template` with name, email, message (escaped by the template engine).

- [ ] **Step 5: Contact page**

`Contact.tsx` with `useForm({name: '', email: '', message: '', website: ''})`, hidden honeypot input, error paragraphs per field, success feedback from `usePage().flash.toast`, plus mailto and WhatsApp links.

- [ ] **Step 6: `.env.example`**

```
MAIL_MAILER=smtp
MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USERNAME=
MAIL_PASSWORD=
MAIL_FROM_ADDRESS=
MAIL_FROM_NAME="MrBortey Portfolio"
```

- [ ] **Step 7: Run tests**

Run: `go test ./tests/feature -run TestContact -v` → PASS

- [ ] **Step 8: Commit**

```powershell
git add handlers/contact mails resources/views/mail resources/js/pages/Contact.tsx routes/web.go .env.example tests/feature/contact_test.go
git commit -m "feat: contact form with mail delivery"
```

---

### Task 8: Responsive polish and visual comparison

**Files:**
- Modify: pages/components from Tasks 3-7
- Create: `tests/visual/compare.spec.py`

**Interfaces:**
- Consumes: running dev server; original site for reference screenshots.

- [ ] **Step 1: Capture reference screenshots**

```python
# tests/visual/compare.spec.py
from playwright.sync_api import sync_playwright

WIDTHS = (390, 820, 1440)

with sync_playwright() as p:
    b = p.chromium.launch(headless=True)
    for width in WIDTHS:
        page = b.new_page(viewport={"width": width, "height": 1400})
        page.goto("http://127.0.0.1:8000/")
        page.wait_for_load_state("networkidle")
        page.screenshot(path=f"tests/visual/home-{width}.png", full_page=True)
        page.close()
    b.close()
```

- [ ] **Step 2: Compare against originals**

Open `tests/visual/home-*.png` next to the original site's mobile/tablet/desktop views (and the two screenshots provided in chat). List every mismatch (spacing, font size, colors, stacking order) as a numbered list in this plan document.

- [ ] **Step 3: Fix mismatches iteratively**

For each mismatch: adjust Tailwind classes → re-screenshot → confirm. Repeat until the list is empty. Special attention at 767px and 1079px boundaries (test 768 and 1080 as well).

- [ ] **Step 4: Commit**

```powershell
git add -A
git commit -m "fix: responsive polish to match original design"
```

---

### Task 9: Deployment preparation

**Files:**
- Create: `docs/deploy.md`, `.env.production.example`

- [ ] **Step 1: Build and verify the production binary locally**

Run: `npm run build` then `go build -o app.exe .` then `./app.exe serve`
Expected: site works from built assets at `http://127.0.0.1:8000`.

- [ ] **Step 2: Write `docs/deploy.md`**

Content: Hostinger VPS steps - install Go 1.27+ and Node on the server (or build locally for the server's OS/arch), copy the binary + `public/build` + `content/` + `.env`, systemd unit:
```ini
[Unit]
Description=MrBortey Portfolio
After=network.target

[Service]
WorkingDirectory=/var/www/mrbortey
ExecStart=/var/www/mrbortey/app serve --port 8000
Restart=always
EnvironmentFile=/var/www/mrbortey/.env
User=www-data

[Install]
WantedBy=multi-user.target
```
nginx reverse proxy `mrbortey.switgh.com` → `127.0.0.1:8000` with HTTPS, plus `go run . migrate` on deploy.

- [ ] **Step 3: Final full test run**

Run: `go test ./...` and `npm run check`
Expected: all green.

- [ ] **Step 4: Commit**

```powershell
git add docs/deploy.md .env.production.example
git commit -m "docs: deployment guide for Hostinger VPS"
```

---

## Self-Review Notes

- Spec coverage: tokens (Task 2), shell/nav (3), Home (4), About + Expertise anchor (5), Works index/detail + content loader (6), Contact + mail (7), responsive fidelity (8), Hostinger deploy (9), testing (each task). Non-goals (blog, admin) have no tasks - correct.
- Known unknowns resolved at execution time: exact scaffold CLI output, exact throttle API, exact `mail.Message` fields - each task says where to verify (`go doc`).
- Type consistency: `content.Project` JSON tags (`slug`, `title`, `year`, `role`, `tools`, `cover`, `summary`, `body`) are the same names used by `Works/Index.tsx` and `Works/Show.tsx` props.
