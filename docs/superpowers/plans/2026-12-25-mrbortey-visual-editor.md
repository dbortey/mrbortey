# MrBortey Visual Editor — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a local, dev-only visual editor at `/editor` — a side-panel form editor with live iframe preview that edits page section content, Works case studies, site nav/contact, and design tokens — persisted as JSON files and CSS variable declarations in the repo. The editor UI and its file contract are built so they can later be lifted into a standalone Windows app (Wails) that edits any Laravel Go site built to the same contract.

**Architecture:**

1. **Site contract** — `content/schema.json` (pages, slots, sections, variants, fields, editable tokens), `content/site.json` (nav + contact), `content/pages/<page>.json` (`meta` + ordered `sections[]` with `type` / `variant` / `visible` / `content`), `content/works.json` (ordered project list), design tokens as `--m-*` declarations in `resources/css/app.css`.
2. **Runtime** — the `content` Go package loads those files per request; handlers become thin (load page JSON → `inertia.Render` with `sections` + `meta`); React pages render `<SectionList>` through a section registry (`resources/js/sections/`), so every section is its own component.
3. **Editor** — dev-only Go routes (registered only when `APP_ENV=local`, plus a loopback middleware and a writable-path whitelist) serve the `/editor` page and a small JSON API (read state, save file, save tokens, list/upload media, list/restore snapshots). The editor UI (`resources/js/editor/**`) is a plain React SPA talking to that API through one adapter module.

**Tech stack:** Laravel for Go v0.5.0, Inertia v3 + React 19 + TypeScript + Tailwind 4 (`@import 'tailwindcss' source(none)` + `@source '../js'`), Vite Plus. Editor API uses Go stdlib only. **No new Go or npm dependencies.**

**Design source:** grill-me interview decisions, 2026-12-25 (recorded below). There is no separate spec doc — this plan is the contract.

---

## Design decisions (locked during grill-me)

| Question | Decision |
|---|---|
| Editor shape | Side-panel form editor at `/editor` (not in-place contenteditable) |
| Scope | All site copy + Works CRUD + nav labels + contact details; excludes Welcome/Error pages and form logic |
| Designer level | Content + design tokens + section controls (show/hide, reorder, variant slot, image focal point); no freeform CSS |
| Storage | `content/site.json`, `content/pages/<page>.json`, `content/works.json`, `content/schema.json` |
| Schema | Site-side `content/schema.json`; editor renders forms generically from field kinds |
| Tokens | Stay in `resources/css/app.css`; editor rewrites only changed declarations in place; fonts pick from loaded options |
| Preview | Split pane: forms left, iframe of the real page right; 390 / 820 / 1440 presets + drag-resize; reload on save |
| Save model | Explicit **Save** per file (no writes while typing); dirty state + confirm on leave |
| Guard | Routes registered only when `APP_ENV=local`; loopback-only middleware; writable-path whitelist; no auth |
| Write safety | Validate → atomic write (tmp + rename) → timestamped snapshot in `storage/editor/backups/` (last 20 per file) + restore UI; no git commits |
| Media | Image = src + alt + focal point; pick from `public/images/**` or upload to `public/images/editor/`; screenshot dims auto-detected in browser; no crop tool |
| Works | Full list CRUD + reorder; slug fixed after creation; no drafts |
| Sections | Fixed per-page set from schema; show/hide + reorder only (no add/remove) |
| Variants | Mechanism end-to-end; every section ships `["default"]` until a real variant is added |
| Metadata | Per-page `meta.title` in JSON; no `<head>`/favicon/description editing |
| Phase 2 | Wails (Go + WebView2) app embedding the same React SPA; project picker; app spawns and manages the site's `npm run dev`; contract doc + AI-assisted per-site adoption |
| Done bar | Go tests for loaders + write API; migrated feature tests; Playwright shell + 390/820/1440 visual parity; `npm run check` + `go vet`; editor flow verified by hand |

## Global Constraints

- **No new Go or npm dependencies.** `go.mod` / `package.json` unchanged.
- **Editor routes are dev-only.** Register them only when `cfg.App.Env == config.Local` (so the production binary has no `/editor` route at all → 404). Every editor handler additionally checks `r.IP()` is loopback → else `web.Abort(http.StatusNotFound)`.
- **Writable whitelist:** `content/site.json`, `content/pages/<known page>.json`, `content/works.json`, `resources/css/app.css` (token declarations only), `public/images/editor/**` (uploads), `storage/editor/backups/**`. Nothing else. Page names are validated against the schema's page list; no path parameter is ever joined unchecked.
- **Save = validate → snapshot current → atomic write** (same-dir temp file + `os.Rename`). Snapshot dir keeps the newest 20 per target.
- **Preserve unknown keys:** the save API validates the raw JSON document and writes the raw bytes back (indented), never re-marshals typed structs — fields the editor doesn't declare (e.g. `expertise[].slug`, `socials[].id`) survive round-trips.
- **Visual parity is the contract for the refactor:** section-driven pages must render the same DOM structure and class names as today at 390 / 820 / 1440. No CSS values change in Tasks 1–3.
- **Sections reorder within their layout slot, not across** (see Task 1 slot model). Hide/show works anywhere.
- **`@theme` tokens are inert** — verified `--color-*` from `@theme` do not appear in the compiled CSS and no TSX uses theme utilities; the real token surface is the `:root` `--m-*` block in `resources/css/app.css`.
- Existing `.env` has `APP_ENV=local` and `APP_URL=http://localhost:8000`. Vite dev (`npm run dev`) serves Go (air) on 8000 + Vite on 5173.

## Baseline & preconditions

- The working tree currently has uncommitted changes from the contact → Start-Project migration (deleted `handlers/contact`, `resources/js/pages/Contact.tsx`, `mails/contact_message.go`, `tests/visual/compare.spec.py`; added `handlers/homemail`, `handlers/startproject`, `resources/js/pages/StartProject.tsx`, `mails/home_message.go`, `mails/project_inquiry.go`). **Commit or stash these before Task 1** — this plan assumes the current working tree state as baseline.
- Before Task 2, capture fresh "before" screenshots (390 / 820 / 1440) of `/`, `/about`, `/works`, `/works/einheit`, `/start-project` to `storage/screenshots/before/` with a small Playwright script (the deleted `tests/visual/compare.spec.py` from git history is a starting point). Tasks 2–3 compare against these.
- Run `npm run dev` in a terminal before any visual check.

## Review Focus

- No editor route or file write can escape the whitelist: `../`, absolute paths, unknown page names, unknown token names, non-loopback requests all fail closed (404 / 422, no file touched).
- Saving a page never drops unknown keys or reorders untouched sections; reordering is constrained to a slot.
- Token rewrite changes exactly the one `--name: value;` line inside `:root`; every other byte of `app.css` is identical, and values that could break CSS (`;`, `}`, newline) are rejected.
- A malformed or missing content JSON must not 500 the public pages in a confusing way — the handler returns `web.Fail(err)` with the parse error in logs; tests cover the bad page-name path.
- Visual parity after the section refactor (same class names, same DOM order at all three breakpoints).
- `APP_ENV != local` → `/editor` and `/editor/api/*` are 404 (no route registered); loopback middleware rejects non-loopback even in local.

---

### Task 1: Content contract files and JSON-backed `content` loader

**Files:**
- Create: `content/schema.json`, `content/site.json`, `content/works.json`, `content/pages/home.json`, `content/pages/about.json`, `content/pages/works.json`, `content/pages/work.json`, `content/pages/start-project.json`
- Create: `content/loader.go`, `content/page.go`, `content/site.go`, `content/schema.go`
- Modify: `content/content.go` (remove the embedded project slice; keep `Project`, `Paragraph`, `Screenshot`), `handlers/works/works.go`, `content/content_test.go`, `tests/feature/works_test.go` (only if prop names change — they don't)

**Interfaces (produced):**
- `content.New(dir string) *Loader` — constructor; `content` dir passed explicitly from `filepath.Join(config.From(r).App.BasePath, "content")` in handlers (tests use `content.New(".")` from inside the `content` package dir).
- `(*Loader) Page(name string) (Page, error)`, `(*Loader) Site() (Site, error)`, `(*Loader) Schema() (Schema, error)`, `(*Loader) Projects() ([]Project, error)`, `(*Loader) Find(slug string) (Project, bool)`, `(*Loader) Other(slug string, limit int) []Project`.
- `Page{Meta PageMeta; Sections []Section}`; `Section{Type, Variant string; Visible bool; Content json.RawMessage}`; `Site{Nav []NavItem; Contact Contact}`; `Schema{Version int; Tokens TokenSchema; Pages map[string]PageSchema; Works WorksSchema}`.
- `schema.pages.<name>` has `label`, `path` (preview URL), `file`, optional `slots` (`[{key, label}]`, default `[{key:"main", label:"Main"}]`), and ordered `sections` (`type`, `label`, `slot` (default `"main"`), `variants`, `fields`). `schema.works.fields` describes a project's editable fields.

**Field kinds** (used by `schema.json` and rendered by the editor in Task 6):

| kind | value shape / UI |
|---|---|
| `text` | string |
| `textarea` | multiline string |
| `url` | string starting `/` or `http(s)://` |
| `number` | number (optional `min`/`max`) |
| `boolean` | bool |
| `select` | string, one of `options: [{value, label}]` |
| `highlight-paragraph` | `{text: string, emphasis: string}` — `emphasis` must be a substring of `text` (or empty) |
| `image` | `{src, alt?, focalX?, focalY?, width?, height?}` — object flags: `alt` (default true), `focal` (bool), `dims` (bool; keeps `width`/`height` in sync with the loaded image) |
| `list` | array; `item` is `{kind:"string"}` or `{kind:"image", ...flags}` or `{fields:[FieldSchema]}` |
| `group` | object; `fields: [FieldSchema]` |

**Section map** (extract every literal byte-for-byte from the TSX/Go — do not "improve" copy):

| page (`content/pages/*.json`) | `meta.title` (current `<Head title>` value) | slots → section types (DOM order) |
|---|---|---|
| `home` | `mrbortey` | `top`: `logos` · `hero`: `hero`, `tickers`, `tech-pills` · `connect`: `contact-cards` |
| `about` | `About – mrbortey` | `main`: `bio`, `testimonials`, `expertise`, `life`, `socials` |
| `works` | `Works – mrbortey` | `main`: *(none — gallery renders `works.json`)* |
| `work` | (computed `${project.title} – mrbortey`; `meta` unused) | `main`: `work-template` (static labels only: `tldrLabel`, `goalsLabel`, `processLabel`, `deliverablesLabel`, `relatedHeading`, `backLabel`, `zoomLabel`, `closeLabel`, `previewAlt`, `visitLabel` — confirm each literal against `Works/Show.tsx`) |
| `start-project` | `Start Project – mrbortey` | `main`: `start-intro` (`title`), `start-form` (field labels/placeholders, option lists `projects`/`budgets`/`timelines` as `{value,label}[]`, `successTitle`, submit/back/next labels, validation messages) |

`home` section fields (grounded in `Home.tsx` / `handlers/home/home.go`):
- `logos`: `logos` — list of `{src: image(alt:false, focal:false), alt: text}` (the 5 entries currently in `handlers/home/home.go`).
- `hero`: `heading` (text), `lede` (textarea), `skills` (list of `{label: text, value: number min 0 max 100}`), `profile` (group: `name`, `ghostTop`, `ghostBottom`, `role`, `badge`, `photo: image(focal:true)`).
- `tickers`: `services` (list of string), `words` (list of string) — from `tickerServices` / `tickerWords` constants in `Home.tsx`.
- `tech-pills`: `pills` (list of string) — the 10 entries currently in `handlers/home/home.go`.
- `contact-cards`: `mailTitle`, `mailSuccess`, `whatsappTitle`, `worksTitle`, `worksCta` (all text/textarea).

`about` section fields (grounded in `About.tsx` / `handlers/about/about.go`):
- `bio`: `heading`, `paragraphs` (list of `{lead: text, text: textarea}`).
- `testimonials`: `title`, `items` (list of `{quote: list of string, author: text, role: text}`).
- `expertise`: `title`, `icons` (list of `{slug, icon: image(focal:false)}` — `slug` stays in JSON, NOT in schema fields; it drives `expertise-icon--${slug}`).
- `life`: `cards` (list of `{title: text, body: textarea}`).
- `socials`: `title`, `cards` (list of `{id, label: text, value: text, href: url}` — `id` stays in JSON only; it drives the icon switch).

`works` project fields (`content/works.json` → `schema.works.fields`): `title` (text), `siteUrl` (url), `siteLabel` (text), `linkInline` (boolean), `role` (text), `roleText` (textarea), `tldr` (highlight-paragraph), `goals` (list of string), `process` (list of `{text: textarea}`), `screenshots` (list of `image(dims:true, alt:false, focal:false)` → `{src,width,height}`), `deliverables` (list of string), `cover` (image `alt:false, focal:true`). `slug` is not a form field (immutable, set on create).

**Tokens in schema:**
- `schema.tokens.file = "resources/css/app.css"`.
- `schema.tokens.groups` lists every editable `--m-*` variable in the `:root` block (colors → `kind: "color"`; `--m-font-base`/`--m-font-paragraph` → `kind: "font-family"` with `options` = the exact current values e.g. `"'Coda', 'Couria'"` and `"'Inter', sans-serif"` — note `'Couria'` is the value in the file today, keep it verbatim; `--m-fs-*`, `--m-sp-*` → `kind: "dimension"`; `--m-corner-gradient`, `--m-fill-gradient` → `kind: "gradient"`; `--m-button-shadow` → `kind: "shadow"`).
- Do NOT list `@theme` variables — they are unused at runtime (see Global Constraints).

- [ ] **Step 1: Write failing loader tests**

`content/content_test.go` (replace existing file):
```go
package content_test

import (
	"testing"

	"app/content"
)

func load() *content.Loader { return content.New(".") }

func TestLoadsSiteNavAndContact(t *testing.T) {
	site, err := load().Site()
	if err != nil {
		t.Fatal(err)
	}
	if len(site.Nav) != 4 || site.Nav[0].Label != "Home" || site.Nav[3].Href != "/start-project" {
		t.Fatalf("unexpected nav: %+v", site.Nav)
	}
	if site.Contact.WhatsAppTel != "0552166517" {
		t.Fatalf("contact: %+v", site.Contact)
	}
}

func TestLoadsHomeSectionsInOrder(t *testing.T) {
	page, err := load().Page("home")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"logos", "hero", "tickers", "tech-pills", "contact-cards"}
	if len(page.Sections) != len(want) {
		t.Fatalf("got %d sections", len(page.Sections))
	}
	for i, typ := range want {
		if page.Sections[i].Type != typ || !page.Sections[i].Visible {
			t.Fatalf("section %d: %+v", i, page.Sections[i])
		}
	}
	if page.Meta.Title != "mrbortey" {
		t.Fatalf("meta title %q", page.Meta.Title)
	}
}

func TestPageRejectsBadNames(t *testing.T) {
	for _, name := range []string{"../secret", "pages/home", "Home", "", "a/b"} {
		if _, err := load().Page(name); err == nil {
			t.Fatalf("page %q must not load", name)
		}
	}
}

func TestVisibleDefaultsTrueWhenOmitted(t *testing.T) {
	// fixture-based: copy pages/home.json into t.TempDir() with one section omitting "visible"
	// and assert Loader.Page returns Visible == true for it.
}

func TestProjectsKeepFileOrder(t *testing.T) {
	projects, err := load().Projects()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"einheit", "my-escrow-africa", "melz-logistics", "kapitalpool", "fish-africa"}
	if len(projects) != len(want) {
		t.Fatalf("got %d projects", len(projects))
	}
	for i, slug := range want {
		if projects[i].Slug != slug {
			t.Fatalf("project %d: want %q got %q", i, slug, projects[i].Slug)
		}
	}
}

func TestFindRejectsUnknownAndInvalidSlugs(t *testing.T) {
	for _, slug := range []string{"../secret", "does-not-exist", "fish-afria", ""} {
		if _, ok := load().Find(slug); ok {
			t.Fatalf("slug %q must not resolve", slug)
		}
	}
}

func TestOtherReturnsFollowingProjectsExcludingCurrent(t *testing.T) {
	related := load().Other("einheit", 2)
	if len(related) != 2 || related[0].Slug != "my-escrow-africa" || related[1].Slug != "melz-logistics" {
		t.Fatalf("unexpected related: %+v", related)
	}
}

func TestSchemaListsPagesSectionsAndTokens(t *testing.T) {
	schema, err := load().Schema()
	if err != nil {
		t.Fatal(err)
	}
	home := schema.Pages["home"]
	if len(home.Sections) != 5 || home.Sections[0].Type != "logos" {
		t.Fatalf("home schema: %+v", home.Sections)
	}
	if schema.Tokens.File != "resources/css/app.css" || len(schema.Tokens.Groups) == 0 {
		t.Fatalf("tokens schema: %+v", schema.Tokens)
	}
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./content -v`
Expected: FAIL — `content.New`, `Loader`, `Schema` etc. undefined.

- [ ] **Step 3: Write the contract JSON files**

`content/site.json`:
```json
{
    "nav": [
        { "label": "Home", "href": "/" },
        { "label": "Works", "href": "/works" },
        { "label": "About Me", "href": "/about" },
        { "label": "Start A-Project", "href": "/start-project" }
    ],
    "contact": { "whatsapp": "552166517", "whatsappTel": "0552166517" }
}
```

`content/pages/home.json` (abridged shape — fill every string from the current TSX/Go):
```json
{
    "meta": { "title": "mrbortey" },
    "sections": [
        { "type": "logos", "variant": "default", "visible": true, "content": {
            "logos": [ { "src": "/images/main-logo.png", "alt": "Logo 1" } ]
        } },
        { "type": "hero", "variant": "default", "visible": true, "content": {
            "heading": "David bortey. creates designs",
            "lede": "I design and build beautifully simple things, and I love what I do.",
            "skills": [ { "label": "UI and UX", "value": 93 } ],
            "profile": { "name": "David", "ghostTop": "David", "ghostBottom": "bortey",
                         "role": "Design Engineer", "badge": "AI-Powered",
                         "photo": { "src": "/images/profile-shot.webp", "alt": "David Bortey" } }
        } },
        { "type": "tickers", "variant": "default", "visible": true, "content": {
            "services": ["Website design/build", "Graphics Design", "Mobile app", "E-commerce website", "Video Editing"],
            "words": ["Figma", "WordPress", "Illustrator", "After Effects", "Antigravity", "Claude", "Shopify", "Supabase"]
        } },
        { "type": "tech-pills", "variant": "default", "visible": true, "content": {
            "pills": ["Figma", "Wordpress", "Wordpress", "Supabase", "Shopify", "Claude", "Antigravity", "Wordpress", "Figma", "Supabase"]
        } },
        { "type": "contact-cards", "variant": "default", "visible": true, "content": {
            "mailTitle": "Mail Me",
            "mailSuccess": "Thank you! Your submission has been received.",
            "whatsappTitle": "WhatsApp Me",
            "worksTitle": "See My Designs",
            "worksCta": "My Works"
        } }
    ]
}
```

`content/works.json`: plain array of the 5 projects currently hardcoded in `content/content.go` (same JSON field names: `slug`, `title`, `cover`, `siteUrl`, `siteLabel`, `linkInline`, `role`, `roleText`, `tldr`, `goals`, `process`, `screenshots`, `deliverables`).

`content/pages/works.json`: `{ "meta": { "title": "Works – mrbortey" }, "sections": [] }`.

`content/pages/about.json`, `content/pages/work.json`, `content/pages/start-project.json`: same envelope, content per the section map above.

`content/schema.json` (abridged):
```json
{
    "version": 1,
    "tokens": {
        "file": "resources/css/app.css",
        "groups": [
            { "label": "Brand", "tokens": [
                { "name": "--m-primary", "label": "Primary", "kind": "color" },
                { "name": "--m-off-white", "label": "Off-white", "kind": "color" }
            ] },
            { "label": "Typography", "tokens": [
                { "name": "--m-font-base", "label": "Display font", "kind": "font-family",
                  "options": ["'Coda', 'Couria'", "'Inter', sans-serif"] },
                { "name": "--m-fs-9xl", "label": "Hero size", "kind": "dimension" }
            ] }
        ]
    },
    "pages": {
        "home": {
            "label": "Home", "path": "/", "file": "pages/home.json",
            "slots": [
                { "key": "top", "label": "Top band" },
                { "key": "hero", "label": "Hero stack" },
                { "key": "connect", "label": "Connect" }
            ],
            "sections": [
                { "type": "logos", "label": "Client logos", "slot": "top", "variants": ["default"],
                  "fields": [ { "key": "logos", "label": "Logos", "kind": "list", "item": { "fields": [
                      { "key": "src", "label": "Image", "kind": "image", "alt": false, "focal": false },
                      { "key": "alt", "label": "Alt", "kind": "text" }
                  ] } } ] },
                { "type": "hero", "label": "Hero", "slot": "hero", "variants": ["default"],
                  "fields": [
                      { "key": "heading", "label": "Heading", "kind": "text" },
                      { "key": "lede", "label": "Tagline", "kind": "textarea" },
                      { "key": "skills", "label": "Skill bars", "kind": "list", "item": { "fields": [
                          { "key": "label", "label": "Label", "kind": "text" },
                          { "key": "value", "label": "Value (%)", "kind": "number", "min": 0, "max": 100 }
                      ] } },
                      { "key": "profile", "label": "Profile card", "kind": "group", "fields": [
                          { "key": "name", "label": "Name overlay", "kind": "text" },
                          { "key": "ghostTop", "label": "Ghost text (top)", "kind": "text" },
                          { "key": "ghostBottom", "label": "Ghost text (bottom)", "kind": "text" },
                          { "key": "role", "label": "Role", "kind": "text" },
                          { "key": "badge", "label": "Badge", "kind": "text" },
                          { "key": "photo", "label": "Photo", "kind": "image", "focal": true }
                      ] }
                  ] },
                { "type": "tickers", "label": "Tickers", "slot": "hero", "variants": ["default"], "fields": [] },
                { "type": "tech-pills", "label": "Tech pills", "slot": "hero", "variants": ["default"], "fields": [] },
                { "type": "contact-cards", "label": "Contact cards", "slot": "connect", "variants": ["default"], "fields": [] }
            ]
        },
        "about": { "label": "About", "path": "/about", "file": "pages/about.json", "sections": [] },
        "works": { "label": "Works", "path": "/works", "file": "pages/works.json", "sections": [] },
        "work": { "label": "Work detail (template)", "path": "/works", "file": "pages/work.json", "sections": [] },
        "start-project": { "label": "Start A Project", "path": "/start-project", "file": "pages/start-project.json", "sections": [] }
    },
    "works": { "label": "Works", "fields": [] }
}
```
Fill `fields` for every section and for `works` per the section map table.

- [ ] **Step 4: Implement the loader**

`content/loader.go`:
```go
package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

type Loader struct{ Dir string }

func New(dir string) *Loader { return &Loader{Dir: dir} }

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func (l *Loader) read(rel string, into any) error {
	b, err := os.ReadFile(filepath.Join(l.Dir, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("content: parse %s: %w", rel, err)
	}
	return nil
}
```

`content/page.go`:
```go
package content

import (
	"encoding/json"
	"fmt"
	"path/filepath"
)

type PageMeta struct {
	Title string `json:"title"`
}

type Section struct {
	Type    string          `json:"type"`
	Variant string          `json:"variant,omitempty"`
	Visible bool            `json:"visible"`
	Content json.RawMessage `json:"content"`
}

type Page struct {
	Meta     PageMeta  `json:"meta"`
	Sections []Section `json:"sections"`
}

func (l *Loader) Page(name string) (Page, error) {
	if !namePattern.MatchString(name) {
		return Page{}, fmt.Errorf("content: invalid page name %q", name)
	}
	var raw struct {
		Meta     PageMeta `json:"meta"`
		Sections []struct {
			Type    string          `json:"type"`
			Variant string          `json:"variant,omitempty"`
			Visible *bool           `json:"visible"`
			Content json.RawMessage `json:"content"`
		} `json:"sections"`
	}
	if err := l.read(filepath.ToSlash(filepath.Join("pages", name+".json")), &raw); err != nil {
		return Page{}, err
	}
	page := Page{Meta: raw.Meta, Sections: make([]Section, 0, len(raw.Sections))}
	for _, s := range raw.Sections {
		visible := s.Visible == nil || *s.Visible
		page.Sections = append(page.Sections, Section{Type: s.Type, Variant: s.Variant, Visible: visible, Content: s.Content})
	}
	return page, nil
}
```

`content/site.go` and `content/schema.go`: plain structs mirroring `site.json` and `schema.json` (`FieldSchema` needs `Key`, `Label`, `Kind`, `Options []FieldOption`, `Item *FieldItem`, `Fields []FieldSchema`, `Alt *bool`, `Focal bool`, `Dims bool`, `Min *float64`, `Max *float64`; `FieldItem` needs `Kind`, `Fields`, `Alt`, `Focal`, `Dims`), plus `(*Loader) Site()` and `(*Loader) Schema()` reading `site.json` / `schema.json`.

`content/content.go`: keep `Paragraph`, `Screenshot`, `Project` with their existing JSON tags; delete the embedded `projects` slice and replace the package functions with loader methods:
```go
func (l *Loader) Projects() ([]Project, error) {
	var projects []Project
	if err := l.read("works.json", &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (l *Loader) Find(slug string) (Project, bool) {
	if !slugPattern.MatchString(slug) {
		return Project{}, false
	}
	projects, err := l.Projects()
	if err != nil {
		return Project{}, false
	}
	for _, p := range projects {
		if p.Slug == slug {
			return p, true
		}
	}
	return Project{}, false
}

func (l *Loader) Other(slug string, limit int) []Project {
	projects, err := l.Projects()
	if err != nil {
		return nil
	}
	related := make([]Project, 0, limit)
	for _, p := range projects {
		if p.Slug == slug {
			continue
		}
		related = append(related, p)
		if len(related) == limit {
			break
		}
	}
	return related
}
```

- [ ] **Step 5: Point `handlers/works` at the loader**

`handlers/works/works.go`:
```go
func loader(r *web.Request) *content.Loader {
	return content.New(filepath.Join(config.From(r).App.BasePath, "content"))
}

func Index(r *web.Request) *web.Response {
	projects, err := loader(r).Projects()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Works/Index", inertia.Props{"projects": projects})
}

func Show(r *web.Request) *web.Response {
	l := loader(r)
	project, ok := l.Find(r.PathValue("slug"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render("Works/Show", inertia.Props{"project": project, "related": l.Other(project.Slug, 2)})
}
```
(Props are unchanged, so `tests/feature/works_test.go` stays green as is.)

- [ ] **Step 6: Run the tests**

Run: `go test ./content ./tests/feature -v` → PASS (`content` loader tests + existing works feature tests + other untouched tests).
Run: `go vet ./...` → clean.

- [ ] **Step 7: Commit**

```powershell
git add content handlers/works
git commit -m "feat: move site content to JSON contract files with content loader"
```

---

### Task 2: Section registry and section-driven Home page

**Files:**
- Create: `resources/js/sections/types.ts`, `resources/js/sections/SectionList.tsx`, `resources/js/sections/registry.tsx`
- Create: `resources/js/sections/home/LogosSection.tsx`, `HeroSection.tsx`, `TickersSection.tsx`, `TechPillsSection.tsx`, `ContactCardsSection.tsx`
- Modify: `resources/js/components/ProfileCard.tsx` (take `profile` prop), `resources/js/components/TechPills.tsx` (unchanged API — receives `pills`), `resources/js/components/NavRail.tsx` (nav from shared `site` prop), `resources/js/pages/Home.tsx`, `handlers/home/home.go`, `bootstrap/app.go` (`share()` adds `site`)
- Test: `tests/feature/home_test.go`; visual parity check

**Interfaces (produced):**
```ts
// resources/js/sections/types.ts
import type { ComponentType } from 'react';

export type PageSection = {
    type: string;
    variant?: string;
    visible: boolean;
    content: any;
};

export type SectionDefinition = {
    component: ComponentType<{ content: any }>;
    variants?: Record<string, ComponentType<{ content: any }>>;
};
```
```tsx
// resources/js/sections/SectionList.tsx
import { registry } from './registry';
import type { PageSection } from './types';

export default function SectionList({ sections }: { sections: PageSection[] }) {
    return (
        <>
            {sections
                .filter((section) => section.visible)
                .map((section, index) => {
                    const definition = registry[section.type];
                    if (!definition) {
                        return null;
                    }
                    const Component = (section.variant && definition.variants?.[section.variant]) || definition.component;
                    return <Component key={`${section.type}-${index}`} content={section.content} />;
                })}
        </>
    );
}
```
`SectionList` renders sections in array order; pages that have layout containers select per slot before rendering (Home does this, see below). `registry.tsx` maps `logos`, `hero`, `tickers`, `tech-pills`, `contact-cards` (and, after Task 3, the About/Start-Project types) to components.

- [ ] **Step 1: Update `tests/feature/home_test.go` to the new props (failing)**

```go
func TestHomePageRenders(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("meta.title", "mrbortey").
		AssertPropCount("sections", 5).
		AssertProp("sections.0.type", "logos").
		AssertProp("sections.1.type", "hero").
		AssertProp("sections.1.visible", true).
		AssertProp("sections.1.content.heading", "David bortey. creates designs").
		AssertPropCount("sections.1.content.skills", 3).
		AssertProp("sections.2.type", "tickers").
		AssertProp("sections.3.type", "tech-pills").
		AssertProp("sections.4.type", "contact-cards")
}
```
Run: `go test ./tests/feature -run TestHomePageRenders -v` → FAIL.

- [ ] **Step 2: Create the registry, `SectionList`, and Home section components**

Extract from `Home.tsx` with **identical JSX and class names**:
- `LogosSection.tsx` — content `{ logos: { src: string; alt: string }[] }` — renders the existing `.home-logos` block (logo slider track with `[...logos, ...logos]`).
- `HeroSection.tsx` — content `{ heading, lede, skills, profile }` — renders `.home-hero-top` exactly as today (`home-copy` with heading/lede/skills desktop, `<ProfileCard profile={content.profile} />`, skills mobile).
- `ProfileCard.tsx` — accept `profile: { name; ghostTop; ghostBottom; role; badge; photo: { src; alt } }`; replace hardcoded strings and `/images/profile-shot.webp` with the props.
- `TickersSection.tsx` — content `{ services: string[]; words: string[] }` — move `TickerBand` + the second-by-second interval logic here; delete the literal `tickerServices` / `tickerWords` constants.
- `TechPillsSection.tsx` — content `{ pills: string[] }` — renders `<TechPills pills={content.pills} />`.
- `ContactCardsSection.tsx` — content `{ mailTitle; mailSuccess; whatsappTitle; worksTitle; worksCta }` — keep the `useForm` mail flow (`form.post('/mail-me', …)`), the honeypot field and success state; the WhatsApp `tel:` href uses the shared `site.contact.whatsappTel` via `usePage<{ site: Site }>().props.site` (shared `site` prop added in Step 4 below); render `.home-connect` as its root.

- [ ] **Step 3: Make `Home.tsx` a slot renderer**

```tsx
import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import { SLOTS } from '../sections/slots';
import type { PageSection } from '../sections/types';

type Props = { meta: { title: string }; sections: PageSection[] };

function inSlot(sections: PageSection[], slot: string) {
    const types = SLOTS.home[slot];
    return sections.filter((section) => types.includes(section.type));
}

export default function Home({ meta, sections }: Props) {
    return (
        <section className="home-section">
            <Head title={meta.title} />
            <SectionList sections={inSlot(sections, 'top')} />
            <div className="home-content">
                <div className="home-hero-row">
                    <div className="home-hero">
                        <SectionList sections={inSlot(sections, 'hero')} />
                    </div>
                </div>
                <SectionList sections={inSlot(sections, 'connect')} />
            </div>
        </section>
    );
}

Home.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
```
`resources/js/sections/slots.ts` mirrors the schema's slot membership so pages and editor share one list:
```ts
export const SLOTS: Record<string, Record<string, string[]>> = {
    home: { top: ['logos'], hero: ['hero', 'tickers', 'tech-pills'], connect: ['contact-cards'] },
};
```
(The filter keeps the order of `sections[]`, so reordering inside the slot in the editor changes the DOM order in the page.)

- [ ] **Step 4: Add the shared `site` prop and drive `NavRail` from it**

`bootstrap/app.go`:
```go
func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)
	site, err := content.New(filepath.Join(cfg.App.BasePath, "content")).Site()
	if err != nil {
		return nil, err
	}
	return inertia.Props{
		"name":   cfg.App.Name,
		"status": r.Session().Get("status"),
		"site":   site,
	}, nil
}
```
`NavRail.tsx`: replace the hardcoded `items` array with the shared prop:
```tsx
type Site = { nav: { label: string; href: string }[] };

export default function NavRail() {
    const { url, props } = usePage<{ site: Site }>();
    const items = props.site.nav;
    // ...existing rendering unchanged
}
```

- [ ] **Step 5: Update `handlers/home/home.go`**

```go
func Show(r *web.Request) *web.Response {
	page, err := content.New(filepath.Join(config.From(r).App.BasePath, "content")).Page("home")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Home", inertia.Props{"meta": page.Meta, "sections": page.Sections})
}
```
`inertia.Props` serializes `Section.Content` (`json.RawMessage`) as raw JSON, so the React prop `sections[i].content` is the JSON object.

- [ ] **Step 6: Run tests and visual parity**

Run: `go test ./tests/feature -run TestHomePageRenders -v` → PASS; `go test ./...` → PASS (shared `site` prop is additive).
Run `npm run dev`, then in another terminal: `python tests/visual/shell.spec.py` → `shell OK`.
Compare `/` at 390 / 820 / 1440 against the before-screenshots (pixel diff): expected no visible difference; fix any DOM/class drift until identical.

- [ ] **Step 7: Commit**

```powershell
git add bootstrap handlers/home resources/js tests/feature/home_test.go
git commit -m "feat: section-driven home page with section registry and shared site nav"
```

---

### Task 3: About, Works and Start-Project refactor

**Files:**
- Create: `resources/js/sections/about/BioSection.tsx`, `TestimonialsSection.tsx`, `ExpertiseSection.tsx`, `LifeSection.tsx`, `SocialsSection.tsx`
- Create: `resources/js/sections/start-project/StartIntroSection.tsx`, `StartFormSection.tsx`
- Modify: `resources/js/pages/About.tsx`, `resources/js/pages/Works/Index.tsx`, `resources/js/pages/Works/Show.tsx`, `resources/js/pages/StartProject.tsx`, `resources/js/sections/registry.tsx`, `handlers/about/about.go`, `handlers/startproject/startproject.go`, `handlers/works/works.go`
- Test: `tests/feature/about_test.go`, `tests/feature/works_test.go`, `tests/feature/startproject_test.go`, `tests/feature/homemail_test.go`; visual parity

**Interfaces:**
- `about.Show` → props `{ meta, sections }`; `startproject.Show` → props `{ meta, sections }`; `works.Index` → props `{ meta, projects }`; `works.Show` → props `{ template, project, related }` where `template` is the `content` of the single `work-template` section in `content/pages/work.json`.
- `startproject.Store` validates `project` / `budget` / `timeline` against the option `value`s read from `content/pages/start-project.json` (remove the hard-coded `rule.In(...)` lists; after `r.Validate`, check membership and return `web.Invalid("project", "Select a project type.")` etc.).

- [ ] **Step 1: Write/update failing tests**

`tests/feature/about_test.go`:
```go
func TestAboutPageRendersSections(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertProp("meta.title", "About – mrbortey").
		AssertPropCount("sections", 5).
		AssertProp("sections.0.type", "bio").
		AssertProp("sections.0.content.heading", "Some Context").
		AssertProp("sections.4.type", "socials")
}
```
`tests/feature/works_test.go`: keep project assertions; add `AssertProp("template.goalsLabel", "Goals")` on `/works/einheit` and `AssertProp("meta.title", "Works – mrbortey")` on `/works`.
`tests/feature/startproject_test.go`: `AssertPropCount("sections", 2)`, `AssertProp("sections.0.content.title", "Start A Project")`; existing POST tests stay green (option values unchanged).
Run: `go test ./tests/feature -run 'TestAbout|TestWorks|TestStartProject' -v` → FAIL.

- [ ] **Step 2: Implement the About sections + page**

Split `About.tsx` keeping markup and class names identical: `BioSection` (heading + paragraphs + the four decorative `Badge*` SVG components stay inside this file), `TestimonialsSection` (title + `TestimonialSlider` stays inside this file), `ExpertiseSection` (title + icons list from `{ slug, icon: { src, alt } }`), `LifeSection` (cards), `SocialsSection` (title "Online" + cards from `{ id, label, value, href }`, keep the per-`id` icon switch). `About.tsx` becomes:
```tsx
export default function About({ meta, sections }: { meta: { title: string }; sections: PageSection[] }) {
    return (
        <div className="about-page">
            <Head title={meta.title} />
            <SectionList sections={sections} />
        </div>
    );
}
```
(About's CSS is a flat flow under `.about-page`, so all five sections render through one `SectionList` — reorder within the `main` slot.)

- [ ] **Step 3: Implement Start Project sections and option-driven validation**

`StartIntroSection` renders `<h1 className="start-project-title">{content.title}</h1>`.
`StartFormSection` holds the existing multi-step form markup/state; labels/placeholders/options/error strings come from `content` (e.g. `content.projects` is `{value,label}[]`). `StartProject.tsx` renders `<SectionList sections={sections} />` inside `<section className="start-project">`.

`handlers/startproject/startproject.go`: `Show` loads `content/pages/start-project.json` → `{meta, sections}`; `Store` after `r.Validate[NewProject]()`:
```go
page, err := content.New(filepath.Join(config.From(r).App.BasePath, "content")).Page("start-project")
if err != nil {
    return web.Fail(err)
}
if !allowed(page, "start-form", "projects", form.Project) {
    return web.Invalid("project", "Select a project type.")
}
// same for "budgets" → form.Budget, "timelines" → form.Timeline
```
with `allowed` decoding the section content (`struct{ Projects []Option ... }`) and checking `value` membership. Remove the three `rule.In(...)` calls from `NewProject.Rules`.

- [ ] **Step 4: Works pages**

`Works/Index.tsx` — `<Head title={meta.title} />` + the existing gallery loop over `projects`.
`Works/Show.tsx` — `<Head title={`${project.title} – mrbortey`} />`; replace the literal labels ("TLDR~", "Goals", "How it went", "Deliverables", "Transform ideas into reality", "Back To All Works", "Zoom image", "Close image preview", "View site" etc.) with `template.<key>` from the `work-template` section content.
`handlers/works/works.go` — `Index` loads the `works` page for `meta`; `Show` loads `work` page, finds the `work-template` section, passes its `content` as `template`.

- [ ] **Step 5: Update `handlers/about/about.go`**

Delete the inline bio/testimonial/expertise/life/social literals (now in `content/pages/about.json`); `Show` loads the page and renders `{meta, sections}`. Add About/Start-Project section types to `registry.tsx`.

- [ ] **Step 6: Run tests and visual parity**

Run: `go test ./...` → PASS. `go vet ./...` → clean.
Run `python tests/visual/shell.spec.py` → `shell OK`.
Compare `/about`, `/works`, `/works/einheit`, `/start-project` at 390 / 820 / 1440 against the before screenshots — identical.

- [ ] **Step 7: Commit**

```powershell
git add handlers resources/js tests/feature
git commit -m "feat: section-driven about, works and start-project pages"
```

---

### Task 4: Editor core package (`editor/`)

**Files:**
- Create: `editor/workspace.go`, `editor/targets.go`, `editor/save.go`, `editor/tokens.go`, `editor/media.go`, `editor/media_test.go`, `editor/save_test.go`, `editor/tokens_test.go`
- Modify: none (no framework wiring yet)

**Interfaces (produced):**

```go
package editor

type Workspace struct {
	Root       string // config.App.BasePath
	ContentDir string // Root/content
	TokensFile string // Root/<schema.tokens.file>
	ImagesDir  string // config.App.PublicPath("images")
	BackupsDir string // config.App.StoragePath("editor", "backups")

	schema content.Schema // page list for the page-<name> target whitelist
}

func New(cfg *config.Config, schema content.Schema) (Workspace, error)

// Targets: "site" | "works" | "tokens" | "page-<name>"
func ParseTarget(value string) (string, bool)             // validates the target key shape
func (w Workspace) TargetPath(target string) (string, error) // resolves inside the workspace; whitelists page names against the schema

type Snapshot struct {
	ID       string    `json:"id"`        // "20261225-153012-123"
	Modified time.Time `json:"modifiedAt"`
}

func (w Workspace) Save(target string, raw []byte) error // snapshots the current file (if any), then atomic write
func (w Workspace) History(target string) ([]Snapshot, error) // newest first
func (w Workspace) Restore(target string, id string) error // validates id; calls Save with the snapshot's bytes
func (w Workspace) SnapshotBytes(target string, id string) ([]byte, error)

func (w Workspace) Tokens(names []string) (map[string]string, error)
func (w Workspace) SaveTokens(names []string, values map[string]string) error // validates names + value kinds, rewrites only changed :root declarations (via Save)

func (w Workspace) Images() ([]string, error)                       // URL paths "/images/<rel, slashes>" for png/jpg/jpeg/webp/gif/svg
func (w Workspace) SaveImage(filename string, data []byte) (string, error) // sanitized, unique, into ImagesDir/editor/
```

- [ ] **Step 1: Write failing unit tests**

`editor/save_test.go` — build a temp workspace (`Root: t.TempDir()` with `content/site.json` and `content/pages/home.json` fixtures; `cfg` minimal `&config.Config{App: config.App{BasePath: root}}`), then assert:
- `Save("site", newBytes)` changes the file, creates one snapshot under `BackupsDir/site/`, leaves other files untouched.
- Saving 25 times keeps only the newest 20 snapshots.
- `History("site")` lists newest first; `Restore("site", olderID)` restores the older content and snapshots the replaced content.
- `ParseTarget("../x")`, `ParseTarget("page-../x")`, unknown names → false. `TargetPath("page-home")` resolves inside `ContentDir/pages/home.json`; a target that would escape `Root` errors (construct a Workspace whose `TokensFile` is `"../x.css"` via schema and expect `New` to error).
- `Save` leaves no temp files behind (`*.tmp-*` absent).

`editor/tokens_test.go`:
- Read the real `resources/css/app.css` (or a small fixture with the `:root` block), call `SaveTokens([]string{"--m-primary"}, map[string]string{"--m-primary": "#112233"})`; assert the file changed exactly on that declaration line (line count and all other lines byte-identical) and a snapshot was created.
- Unknown name → error, file unchanged. Value `"#112233; }"` or with newline → error. Font token value not in options → error. Missing declaration in CSS → error.
- `Tokens([...])` returns current values for all listed names.

`editor/media_test.go`:
- `Images()` lists fixture images as `/images/...` URL paths (includes files in subdirectories, skips non-image files).
- `SaveImage("My Photo (1).WEBP", data)` writes `images/editor/my-photo-1.webp` (sanitized, lowercased extension allowed), a duplicate name gets a suffix, `../evil.png` cannot escape the editor folder.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./editor -v` → FAIL (package missing).

- [ ] **Step 3: Implement `workspace.go`, `targets.go`, `save.go`**

`New`:
```go
func New(cfg *config.Config, schema content.Schema) (Workspace, error) {
	root := cfg.App.BasePath
	tokens := filepath.Join(root, filepath.FromSlash(schema.Tokens.File))
	if rel, err := filepath.Rel(root, tokens); err != nil || strings.HasPrefix(rel, "..") {
		return Workspace{}, fmt.Errorf("editor: tokens file %q escapes project root", schema.Tokens.File)
	}
	return Workspace{
		Root:       root,
		ContentDir: filepath.Join(root, "content"),
		TokensFile: tokens,
		ImagesDir:  cfg.App.PublicPath("images"),
		BackupsDir: cfg.App.StoragePath("editor", "backups"),
	}, nil
}
```
Targets: `site` → `content/site.json`; `works` → `content/works.json`; `tokens` → `TokensFile`; `page-<name>` → `content/pages/<name>.json` where `<name>` matches `^[a-z][a-z0-9-]*$` **and** exists in `schema.Pages`. `TargetPath` joins known components only and re-checks `filepath.Rel(Root, path)` is not `..`-prefixed.

Save:
```go
func (w Workspace) Save(target string, raw []byte) error {
	path, err := w.TargetPath(target)
	if err != nil {
		return err
	}
	if current, err := os.ReadFile(path); err == nil {
		if err := w.writeSnapshot(target, current); err != nil {
			return err
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
```
`writeSnapshot` writes `BackupsDir/<target>/<id>` (id = `time.Now().UTC().Format("20060102-150405")` + `-` + 3-digit ms; loop/counter if exists), then prunes that target dir to the 20 newest names (names sort chronologically). `History` lists dir entries, parses the timestamp from the name. `Restore` validates `id` against `^\d{8}-\d{6}-\d{3}$`, reads the snapshot, and calls `Save(target, bytes)`.

- [ ] **Step 4: Implement `tokens.go`**

Parse the `:root` block (find the line that starts a `:root` rule, read until the matching `}` — `:root` contains only declarations, no nested blocks): build `map[name]lineIndex` and the full line list.
- `Tokens(names)` returns the trimmed value between `:` and `;` for each name.
- `SaveTokens(names, values)`: names must be in the schema-provided allowed list (caller passes it); every value is validated by its schema kind: `color` via regex for `#rgb/#rrggbb/#rrggbbaa`, `rgb()/rgba()`, `hsl()/hsla()` or a CSS named-color lookalike (`^[a-z]+$`), `dimension` via `^(clamp|calc)\(.*\)$|^-?\d*\.?\d+(px|rem|em|vw|vh|%)$`, `font-family` must be one of its declared `options`, `gradient`/`shadow` any string without `;`, `}` or newline. Reject empty values and values for names not present in `:root`.
- Rewrite only the matching declaration lines, preserving leading whitespace and trailing `;`. Write via `Save("tokens", out)` so snapshots + atomic write apply.

- [ ] **Step 5: Implement `media.go`**

`Images()` walks `ImagesDir` (skip `editor/*`? include everything — the picker should see uploads too), returns `/images/<filepath.ToSlash(rel)>` for allowed extensions.
`SaveImage` sanitizes: take `filepath.Base(filename)` (strip any directory), lowercase, replace runs of non `[a-z0-9]` with `-`, trim `-`, split ext, allow `png|jpg|jpeg|webp|gif|svg` (else error), ensure the returned path is `filepath.Join(ImagesDir, "editor", name)`; if it exists, append `-2`, `-3`, …; write with `os.WriteFile` 0o644 after `os.MkdirAll`.

- [ ] **Step 6: Run the editor package tests**

Run: `go test ./editor -v` → PASS. `go vet ./editor/` → clean.

- [ ] **Step 7: Commit**

```powershell
git add editor
git commit -m "feat: editor core - targets, snapshots, token rewrite and media storage"
```

---

### Task 5: Editor HTTP API and dev-only routes

**Files:**
- Create: `handlers/editor/editor.go` (guard + Page + State), `handlers/editor/content.go` (SaveSite, SavePage, SaveWorks, History, Restore), `handlers/editor/tokens.go` (SaveTokens), `handlers/editor/media.go` (UploadMedia)
- Create: `editor/validate.go` + `editor/validate_test.go` (schema validation of JSON documents)
- Modify: `routes/web.go`
- Test: `tests/feature/editor_test.go`

**Interfaces (produced):**

| Method + path | Body | Response |
|---|---|---|
| `GET /editor` | — | Inertia page `Editor` with props `state` (same shape as `GET /editor/api/state`) |
| `GET /editor/api/state` | — | `{schema, site, pages: {<name>: Page}, works: Project[], tokens: {"--name": "value"}, media: string[]}` |
| `PUT /editor/api/site` | `site.json` document | `{ok: true}` |
| `PUT /editor/api/pages/{page}` | page document | `{ok: true}` |
| `PUT /editor/api/works` | project array | `{ok: true}` |
| `PUT /editor/api/tokens` | `{"values": {"--m-primary": "#112233"}}` | `{ok: true}` |
| `POST /editor/api/media` | multipart `file` (+ `width`, `height` form fields, optional) | `{src, width, height}` |
| `GET /editor/api/history/{target}` | — | `{snapshots: [{id, modifiedAt}]}` |
| `POST /editor/api/history/{target}/restore` | `{snapshot: "<id>"}` | `{ok: true}` |

`{target}` is `site`, `works`, `tokens`, or `page-<name>`. All of these routes are registered inside `if cfg.App.Env == config.Local`, each with the loopback middleware, and CSRF applies as usual (the editor's fetch adapter sends `X-XSRF-TOKEN` from the `XSRF-TOKEN` cookie).

- [ ] **Step 1: Write `editor/validate.go` tests first (or alongside)**

`editor/validate.go`:
```go
func ValidateDocument(schema content.Schema, target string, raw []byte) error
```
- `site`: unmarshals to a site shape; every nav item has non-empty `label` and an `href` starting with `/` or `http(s)://`.
- `page-<name>`: unmarshals the page envelope; every section's `type` exists in `schema.Pages[name].Sections`, `variant` is in its `variants` (or empty), and `visible` is present (bool); validates `content` against that section's `fields` recursively (text/textarea/url/number/boolean/select/highlight-paragraph/image/list/group; check `number` min/max, `select` membership, `emphasis` substring of `text`, `image.src` non-empty, `list` item shapes). Undeclared keys are allowed (preserved).
- `works`: array of at least 0 projects; each has a slug matching the slug pattern, unique slugs, non-empty title, screenshot objects have positive numeric `width`/`height`.
- Returns an error whose first message names the offending field path (`sections[1].content.skills[0].value: must be a number`); handlers turn it into `web.Invalid("document", err.Error())` (422).

Tests in `editor/validate_test.go` cover: valid home document passes; unknown section type fails; bad number fails; emphasis not in text fails; bad slug fails; unknown keys pass.

- [ ] **Step 2: Write failing feature tests**

`tests/feature/editor_test.go`:
```go
func TestEditorIsLocalOnly(t *testing.T) {
	client := tests.New(t) // APP_ENV=testing
	client.Get("/editor").AssertNotFound()
	client.Get("/editor/api/state").AssertNotFound()
}

func TestEditorStateReturnsContract(t *testing.T) {
	client := editorClient(t) // template: temp project root + APP_ENV=local
	client.Get("/editor").AssertOK().AssertInertia("Editor")
	client.Get("/editor/api/state").AssertOK().
		AssertJSONPath("schema.version", 1).
		AssertJSONPath("site.nav.0.label", "Home")
}
```
The temp-root helper in `tests/feature/editor_test.go`:
```go
func editorClient(t *testing.T) *laraveltest.Client {
	root := t.TempDir()
	copyTree(t, "content fixtures", filepath.Join(root, "content")) // copies content/*.json, content/pages as fixtures
	copyFile(t, "resources/css/app.css fixture", filepath.Join(root, "resources", "css", "app.css")) // small fixture with a :root block
	os.MkdirAll(filepath.Join(root, "public", "images", "editor"), 0o755)
	return tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":       "local",
		"APP_BASE_PATH": root,
	}))
}
```
(Note: `laraveltest` sqlite tests use an in-memory database, views are embedded (`resources.Views`), and `config.Root()` is unaffected because `APP_BASE_PATH` is absolute — verify the client boots; if another resource resolves against `BasePath`, add it to the fixture.)

Further feature tests:
- `PUT /editor/api/pages/home` with a changed heading → 200 `{ok: true}`; the JSON file under the temp root changed; the previous content now exists as a snapshot under `storage/editor/backups/page-home/`.
- Invalid payload (unknown section type, or `number` field as a string) → 422 and the file is unchanged.
- `PUT /editor/api/pages/nope` → 404; `GET /editor/api/history/page-../x` → 404.
- `PUT /editor/api/tokens` with `{"values":{"--m-primary":"#112233"}}` → 200; `app.css` fixture changed only on that line.
- `POST /editor/api/media` with a multipart image → 200 `{src}` under `/images/editor/`; a non-image upload → 422.
- `GET /editor/api/history/page-home` after two saves → 2 snapshots; `POST .../restore` restores the older content.
- Loopback guard: a request whose `r.IP()` isn't loopback → 404. Use `laraveltest`'s ability to set headers/remote addr if available; otherwise cover `isLoopback` in a unit test in `handlers/editor` (`go test ./handlers/editor`) and keep the middleware thin.

Run: `go test ./tests/feature -run TestEditor -v` → FAIL.

- [ ] **Step 3: Implement the handlers**

`handlers/editor/editor.go`:
```go
package editor

import (
	"net"
	"net/http"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
	editorstore "app/editor"
)

// Local rejects every request that does not originate from the machine.
func Local(r *web.Request, next web.Next) *web.Response {
	if ip := net.ParseIP(r.IP()); ip == nil || !ip.IsLoopback() {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

func workspace(r *web.Request) (editorstore.Workspace, content.Schema, error) {
	cfg := config.From(r)
	loader := content.New(filepath.Join(cfg.App.BasePath, "content"))
	schema, err := loader.Schema()
	if err != nil {
		return editorstore.Workspace{}, content.Schema{}, err
	}
	ws, err := editorstore.New(cfg, schema)
	return ws, schema, err
}
```
`Page` renders `inertia.Render("Editor", inertia.Props{"state": buildState(r)})`; `State` returns `web.JSON(state)`; `SaveSite`/`SavePage`/`SaveWorks` read the raw body (`io.ReadAll(io.LimitReader(r.Body, 1<<20))`; over limit → `web.Abort(http.StatusRequestEntityTooLarge)`), call `editorstore.ValidateDocument`, `ws.Save(target, raw)`, respond `web.JSON(map[string]bool{"ok": true})`; errors from validation → `web.Invalid("document", err.Error())`; unknown target/page → `web.Abort(http.StatusNotFound)`.
`SaveTokens`: decode `struct{ Values map[string]string }`; allowed names = schema token names; validate values with the schema kinds, call `ws.SaveTokens`; 422 on invalid.
`UploadMedia`: multipart via the framework's upload binding:
```go
type MediaUpload struct {
	File   *web.Upload `json:"file"`
	Width  int         `json:"width"`
	Height int         `json:"height"`
}
```
with `validation.For(&in, rule.Field(&in.File, rule.Required, rule.Image, rule.Max(5120)))` (max 5 MB — check the framework's unit in `docs/validation.md`), open via `in.File.Open()`, read bytes, call `ws.SaveImage(in.File.Name, data)`; return `web.JSON(map[string]any{"src": src, "width": in.Width, "height": in.Height})`.
`History`/`Restore`: parse `{target}` with `editor.ParseTarget`; validate ids.

- [ ] **Step 4: Register the routes**

In `routes/web.go`, after the public routes and before `route.Fallback`:
```go
if cfg.App.Env == config.Local {
	local := web.MiddlewareFunc(editor.Local)
	route.Get("/editor", editor.Page).Name("editor").Middleware(local)
	route.Get("/editor/api/state", editor.State).Middleware(local)
	route.Put("/editor/api/site", editor.SaveSite).Middleware(local)
	route.Put("/editor/api/pages/{page}", editor.SavePage).Middleware(local)
	route.Put("/editor/api/works", editor.SaveWorks).Middleware(local)
	route.Put("/editor/api/tokens", editor.SaveTokens).Middleware(local)
	route.Post("/editor/api/media", editor.UploadMedia).Middleware(local)
	route.Get("/editor/api/history/{target}", editor.History).Middleware(local)
	route.Post("/editor/api/history/{target}/restore", editor.Restore).Middleware(local)
}
```

- [ ] **Step 5: Run tests**

Run: `go test ./editor ./tests/feature -run 'TestEditor|TestValidate' -v` → PASS; then `go test ./...` → PASS.
Run: `go vet ./...` → clean.

- [ ] **Step 6: Commit**

```powershell
git add editor handlers/editor routes/web.go tests/feature/editor_test.go
git commit -m "feat: dev-only editor API with loopback guard, validation and snapshots"
```

---

### Task 6: Editor UI shell, form renderer, Pages tab and live preview

**Files:**
- Create: `resources/js/pages/Editor.tsx` (Inertia entry, passes `state` prop)
- Create: `resources/js/editor/EditorApp.tsx`, `api.ts`, `types.ts`, `useEditorState.ts` (state + dirty tracking), `fields/FieldRenderer.tsx` + one file per field kind group (`TextField.tsx`, `SelectField.tsx`, `NumberField.tsx`, `BooleanField.tsx`, `HighlightParagraphField.tsx`, `ImageField.tsx`, `ListField.tsx`, `GroupField.tsx`), `panels/PagesPanel.tsx`, `preview/PreviewPane.tsx`
- Modify: none outside `resources/js`

**Interfaces (produced):**

`api.ts` (the only place that talks to the backend — the swap point for phase 2):
```ts
export type EditorApi = {
    state(): Promise<EditorState>;
    saveSite(doc: Site): Promise<void>;
    savePage(name: string, doc: Page): Promise<void>;
    saveWorks(projects: Project[]): Promise<void>;
    saveTokens(values: Record<string, string>): Promise<void>;
    uploadMedia(file: File, width: number, height: number): Promise<{ src: string; width: number; height: number }>;
    history(target: string): Promise<Snapshot[]>;
    restore(target: string, snapshot: string): Promise<void>;
};
```
`fetch` wrapper adds `Content-Type: application/json` and `X-XSRF-TOKEN` (decoded from the `XSRF-TOKEN` cookie), throws a typed error carrying field messages on non-2xx.

`EditorApp.tsx` layout:
- Top bar: title, tabs **Pages · Works · Design · Global**, dirty dot, `Save` (disabled when clean or saving), `History`.
- Left pane (fixed ~440px): `PagesPanel` / (Task 7) works/design/global panels.
- Right pane: `PreviewPane` — iframe with viewport toolbar (`390`, `820`, `1440`, custom drag handle), scale-to-fit wrapper (`transform: scale(paneWidth / viewportWidth)`, origin top-left) so media queries evaluate at the exact width, reload by bumping a `reloadKey` after successful saves.
- Unsaved changes: switching page/section/tab while dirty asks `window.confirm('Discard unsaved changes?')`; leaving the tab is out of scope (`beforeunload` is a one-liner — add it).
- State: the editor holds `{schema, site, pages, works, tokens, media}` in memory; dirty is tracked per target (`site`, `works`, `tokens`, `page-<name>`).

`PagesPanel`: page `<select>` (from `schema.pages`), then for the selected page: sections grouped by `slot` (slot label from `schema.pages[name].slots`), each section row has: drag handle + up/down buttons (reorder within slot — clamp moves to the slot range), visibility eye toggle, variant `<select>` when `variants.length > 1`, and clicking a row selects it for the form below. Form = `<FieldRenderer>` recursion over the section's `fields` bound to `section.content` (`get`/`set` by key). For pages with no sections (Works), show a note that the gallery is managed in the Works tab.
Helpers in `resources/js/editor/content.ts`: `getIn(obj, path)`, `setIn(obj, path, value)` (immutable-ish clone), `isHighlightValid({text, emphasis})`, `slugify(title)`.

`FieldRenderer` behaviour per kind — per the table in Task 1. `ImageField`: thumbnail (`object-fit: cover; object-position: focalX% focalY%`), `alt` input when `alt !== false`, focal point click area when `focal` is true (click sets `focalX`/`focalY` 0–100), a `<select>` of `state.media` + an upload button (`<input type="file">` → read `naturalWidth/naturalHeight` via `new Image()` → `api.uploadMedia` → set `src`, and set `width`/`height` when `dims` is true; on picking an existing media src with `dims`, load the image to fill `width`/`height`). `ListField`: add/remove/move item buttons; item editor by `item.kind` (`string` → textarea, `image` → image editor for the whole item, `fields` → nested renderer).

`PreviewPane`: iframe `src` = `schema.pages[page].path` (for `work` → `/works/<first works slug>`; `/works` when empty), reload on save, and when page/tab selection changes. Because it is same-origin (`http://localhost:8000`), `iframe.contentWindow.location.reload()` works too — prefer bumping `key`/query for simplicity.

- [ ] **Step 1: Build `types.ts` + `api.ts` + `useEditorState.ts`**

Types mirror `content/schema.json`, `site.json`, `Page`, `Project`, snapshot shape. Do not import anything from Inertia except in `Editor.tsx`.

- [ ] **Step 2: Build the field renderer and panels, then wire `Editor.tsx`**

`resources/js/pages/Editor.tsx`:
```tsx
import type { EditorState } from '../editor/types';
import EditorApp from '../editor/EditorApp';

export default function Editor({ state }: { state: EditorState }) {
    return <EditorApp initialState={state} />;
}
```
No `.layout` — the editor fills the viewport (add minimal CSS in `resources/css/app.css` scoped to `.editor-*` classes if Tailwind utilities are not enough; do not restyle existing site classes).

- [ ] **Step 3: Run checks and try the editor by hand**

Run: `npm run types:check` → clean. `npm run check` → clean (fix formatting with `npm run check:fix` if needed).
Start `npm run dev`; open `http://localhost:8000/editor`: edit the Home heading, press Save → the page iframe reloads showing the new heading; edit the hero lead and confirm parity on the public `/` page afterwards; restore the original values; verify the local JSON file is back to its original content (`git diff --stat` on `content/`).

- [ ] **Step 4: Commit**

```powershell
git add resources/js
git commit -m "feat: editor shell with schema-driven forms, page sections and live preview"
```

---

### Task 7: Editor UI — Works, Global, Design tokens, History

**Files:**
- Create: `resources/js/editor/panels/WorksPanel.tsx`, `GlobalPanel.tsx`, `DesignPanel.tsx`, `HistoryDialog.tsx`
- Modify: `resources/js/editor/EditorApp.tsx` (tab wiring + save/history calls)

**Interfaces:**
- `WorksPanel`: list of project titles (drag/up-down reorder, Add, Duplicate, Delete with confirm) on the left of the panel, project form below the list using `schema.works.fields`; `slug` shown read-only; Add prompts for a title (derived slug via `slugify`, deduped with `-2`, `-3`), new project is appended as a copy of the last project's shape with empty strings (or a minimal skeleton: all fields default empty/false/lists empty). Save → `api.saveWorks(projects)`; preview url for the selected project = `/works/<slug>` (when it exists on disk — a newly added project only appears after its JSON is saved; the preview reload shows 404 until then, acceptable).
- `DesignPanel`: one input per token in `schema.tokens.groups` — `color` → color input + text input (both bound to the same value), `font-family` → `<select>` of `options`, everything else → text input; mark changed tokens; Save → `api.saveTokens(changed)`.
- `GlobalPanel`: nav items list (label + href, add/remove/reorder) and contact fields (`whatsapp`, `whatsappTel`); Save → `api.saveSite(site)`.
- `HistoryDialog`: opened from the top bar for the current target (`page-<name>`, `works`, `tokens`, `site`); lists `api.history(target)` (id formatted + relative time) with a Restore button → `api.restore` → refresh state (`api.state()`), preview reload, clear dirty.

- [ ] **Step 1: Implement `WorksPanel`** (incl. `Duplicate` deep-clone with new slug, `Delete` confirm, reorder).
- [ ] **Step 2: Implement `DesignPanel`, `GlobalPanel`, `HistoryDialog`**, wire tabs into `EditorApp`.
- [ ] **Step 3: Run checks and verify by hand**

Run: `npm run types:check`; `npm run check`; `npm run check:fix` if needed.
With `npm run dev`:
- Works tab: add a scratch project → Save → `/works` shows it; reorder it → Save → order changes; delete it → Save → gone; edit an existing project's `tl;dr` text + emphasis → preview reflects `<strong>` emphasis; upload a cover image → file lands in `public/images/editor/`.
- Design tab: change `--m-primary` to `#1e3a8a` → Save → preview and site recolor; restore the original value.
- Global tab: rename "About Me" → Save → nav updates in preview. Restore to "About Me".
- History: restore the previous snapshot of the edited page → file + preview revert.
- `git diff` on `content/` and `resources/css/app.css` returns to the committed state after restoring everything.

- [ ] **Step 4: Commit**

```powershell
git add resources/js
git commit -m "feat: editor works, global, design-token and history panels"
```

---

### Task 8: Verification, contract doc and phase-2 handoff notes

**Files:**
- Create: `docs/editor-contract.md` (the site contract, written for handing to an AI when building/refactoring other sites)
- Modify: `AGENTS.md` (add the contract pointer + the "content lives in `content/*.json`, never hardcode copy" rule)

- [ ] **Step 1: Run the full verification set**

Run: `go test ./...` → PASS.
Run: `go vet ./...` → clean.
Run: `npm run types:check` and `npm run check` → clean.
Run: `python tests/visual/shell.spec.py` → `shell OK`.
Re-capture `/`, `/about`, `/works`, `/works/einheit`, `/start-project` at 390 / 820 / 1440 into `storage/screenshots/after/` and compare with `storage/screenshots/before/` — identical.
Walk the editor checklist from Task 7 once more on fresh content and confirm `git status` shows no unintended content changes.

- [ ] **Step 2: Write `docs/editor-contract.md`**

Cover, concisely and with examples: the `content/` layout (`schema.json`, `site.json`, `pages/<page>.json`, `works.json`); the page/slot/section envelope (`type`, `variant`, `visible`, `content`); the field kinds table; token rules (editable list in `schema.tokens`, values as `--m-*` in `:root`, fonts from loaded options); how pages render sections (registry + slots + `SectionList`); how `content` Go loader and handlers pass `{meta, sections}`; the editor API surface + whitelist; and the rule that copy must never be hardcoded in TSX or Go once a site adopts the contract. Reference this repo's files as the canonical example.

- [ ] **Step 3: Update `AGENTS.md`**

Add a short "Content contract" section: point to `docs/editor-contract.md`; state that page copy lives in `content/pages/*.json` (rendered via the section registry), never in TSX/Go literals; tokens live in `:root` in `resources/css/app.css` and are listed in `content/schema.json`; `npm run dev` + `/editor` for local editing.

- [ ] **Step 4: Commit**

```powershell
git add docs/editor-contract.md AGENTS.md
git commit -m "docs: editor contract and content conventions"
```

---

## Phase 2 notes (not part of this plan's tasks)

- **Shell:** Wails v3 app (Go + WebView2) embedding the same `resources/js/editor` React SPA built with Vite; add `wails.json` + the app entry; the backend is a Go process that embeds the editor assets and reuses the `editor` package directly (no HTTP hop needed — `api.ts` swaps its fetch implementation for Wails bindings or a localhost JSON server).
- **Project open:** folder picker → validate `content/schema.json`, `content/pages/*.json`, `content/works.json` exist and parse → show a gaps report (which files are missing) when they don't.
- **Preview lifecycle:** the app spawns the site's dev server (`npm run dev` or the package.json `dev` script; if absent, `go run .`), polls the URL from `.env` `APP_URL` until it answers, loads it in the preview iframe, kills the process tree on exit; on startup failure open a visible terminal for debugging.
- **Recent projects** list stored in the app's per-user config (e.g. `%APPDATA%/<app>/projects.json`).
- **Site adoption:** give `docs/editor-contract.md` to the AI when building a new site or refactoring an existing one.
