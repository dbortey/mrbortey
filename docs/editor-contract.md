# Editor Content Contract (v1)

The site's copy, works and design tokens are editable through a local visual editor at `/editor`. This document is the contract a site follows so the editor can drive it — and the reference to hand to an AI assistant when building a new site or refactoring an existing one onto it.

## Files

```
content/
  schema.json          what is editable: pages, slots, sections, variants, fields, tokens
  site.json            global nav + contact details
  pages/<page>.json    meta + ordered sections per page
  works.json           ordered project list
```

Design tokens live in `resources/css/app.css` inside the `:root` block (`--m-*` custom properties). The schema's `tokens.file` names that stylesheet.

## Page envelope

```json
{
    "meta": {
        "title": "About – mrbortey",
        "description": "Meet David Bortey — a Ghana-based designer and developer working across brand identity, UI/UX, websites, mobile apps, and AI-powered products."
    },
    "sections": [
        {
            "type": "bio",
            "variant": "default",
            "visible": true,
            "content": { "heading": "Some Context", "paragraphs": [ ... ] }
        }
    ]
}
```

- `meta.title` is the full browser tab and social title, rendered on the server by `seo.ApplyPage` into `<title>` and Open Graph/Twitter tags.
- `meta.description` is the search and social preview description, rendered on the server into `<meta name="description">`, Open Graph and Twitter tags.
- `sections` order is render order. The editor can toggle `visible` and reorder sections **within their layout slot**.
- `content` is an object matching the section's `fields` in `schema.json`. Keys that are not declared as fields (for example `expertise[].slug`, `socials[].id`) stay in the JSON untouched and must be preserved by components.
- `visible` and `variant` are always written by the editor; treat a missing `visible` as `true` and a missing `variant` as `"default"`.

### Slots

Some page layouts are composed grids, not a flat flow. A page lists `slots` in the schema (default: one `main` slot) and each section schema names its `slot` (default `main`). The page component owns the layout shell and renders each slot's sections in order:

```tsx
function inSlot(sections: PageSection[], slot: string) {
    return sections.filter((section) => SLOTS.home[slot].includes(section.type));
}

<section className="home-section">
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
```

`resources/js/sections/slots.ts` mirrors the schema's slot membership for the page components.

## Sections and the registry

Every page renders its `sections[]` through `resources/js/sections/SectionList.tsx`, which resolves each section `type` (and optional `variant`) through `registry.tsx` to a React component. Each section component receives `content: unknown` and owns its heading, classes and markup; it casts `content` to its own shape.

- Add a new section type: create `resources/js/sections/<area>/<Name>Section.tsx`, add it to `registry.tsx`, add the section + fields to `schema.json`, add its default entry to the page JSON and to `slots.ts` if the page is slotted.
- Variants: a registry entry may declare `variants: { name: Component }`. The editor only shows variants listed in the schema's `variants` array for that section.

## Field kinds

`schema.json` fields describe the editor form and are also validated server-side by `editor.ValidateDocument` before a save is accepted.

| kind | value shape | editor |
|---|---|---|
| `text` | string | text input |
| `textarea` | string | textarea |
| `url` | string starting `/`, `http(s)://`, `tel:` or `mailto:` (or empty) | text input |
| `number` | number (optional `min`/`max`) | number input |
| `boolean` | bool | checkbox |
| `select` | string from `options: [{value, label}]` | select |
| `highlight-paragraph` | `{ text, emphasis }`; `emphasis` must be a substring of `text` (or empty) | textarea + highlight input; components render the emphasis bold |
| `image` | `{ src, alt?, focalX?, focalY?, width?, height? }` | preview, media picker/upload, alt (unless `alt: false`), focal point click area (`focal: true`), auto dimensions (`dims: true`) |
| `group` | object with `fields: [FieldSchema]` | nested fieldset |
| `list` | array; `item` is `{ kind: "string" }`, `{ kind: "image", ...imageFlags }`, `{ kind: "highlight-paragraph" }` or `{ fields: [FieldSchema] }` | repeatable rows with add/remove/move |

Image focal points are stored as percentages (`0–100`) and rendered as `object-position: focalX% focalY%`. Image `src` is a public URL (`/images/...`). Uploads land in `public/images/editor/`.

## Works

`content/works.json` is a plain array of projects in display order (also drives related works). Each project is validated on save: unique `slug` matching `^[a-z0-9]+(-[a-z0-9]+)*$`, non-empty `title`, `cover.src`, and screenshots with positive `width`/`height`. A project may also carry `showcase` (the slider images on the case-study page, each with positive `width`/`height`), `stats` (`value`/`label` pairs — the first is the header badge, the rest become the stat strip), `stack`, `timeline` and `figmaUrl`. `slug` is fixed after creation. Editable fields are listed under `schema.works.fields`.

## Site

`content/site.json` holds `nav: [{ label, href }]` and `contact: { whatsapp, whatsappTel }`. It is exposed to every page as the Inertia shared prop `site` (see `bootstrap/app.go` `share`). `NavRail` and any section that needs contact details read `usePage<{ site: Site }>().props.site`.

## Tokens

The only editable tokens are the `--m-*` declarations inside the `:root` block of `resources/css/app.css`. They are listed in `schema.tokens.groups` with a `kind` (`color`, `dimension`, `font-family`, `gradient`, `shadow`); `font-family` tokens carry `options` limited to the fonts already loaded (no new font loading is managed by the editor).

Saving tokens rewrites only the changed declaration lines in place; every other byte of the stylesheet is preserved. Values are validated per kind (no `;`, braces, or newlines).

## Editor API (dev only)

Routes are registered only when `APP_ENV=local` and every handler requires a loopback client (`editor.Local` middleware); anything else is 404. Writable targets are whitelisted (`site`, `works`, `tokens`, `page-<schema page>`); unknown targets or pages are 404.

| Method + path | Body | Response |
|---|---|---|
| `GET /editor` | — | Inertia page `Editor` with `state` |
| `GET /editor/api/state` | — | `{ schema, site, pages, works, tokens, media }` |
| `PUT /editor/api/site` | `site.json` document | `{ ok: true }` |
| `PUT /editor/api/pages/{page}` | page document | `{ ok: true }` |
| `PUT /editor/api/works` | project array | `{ ok: true }` |
| `PUT /editor/api/tokens` | `{ values: { "--m-name": "value" } }` | `{ ok: true }` |
| `POST /editor/api/media` | multipart `file` (+ `width`, `height`) | `{ src, width, height }` |
| `GET /editor/api/history/{target}` | — | `{ snapshots: [{ id, modifiedAt }] }` |
| `POST /editor/api/history/{target}/restore` | `{ snapshot: id }` | `{ ok: true }` |

Saves validate the raw JSON against the schema, then atomically write the raw bytes back (same-dir temp file + rename), snapshotting the previous content to `storage/editor/backups/<target>/` (newest 20 kept). No save touches git. The editor UI talks to this API only through `resources/js/editor/api.ts`, which is the swap point for the standalone desktop app.

## Rules for site code

- Copy lives in `content/**/*.json`, never hardcoded in TSX or Go handlers. Handlers load the page JSON via `content.New(filepath.Join(config.From(r).App.BasePath, "content")).Page("<page>")` and render `{"meta", "sections"}`.
- Handlers call `seo.ApplyPage` (or `seo.ApplyWork` for case studies) before rendering so titles, descriptions, canonical URLs, social tags and JSON-LD are present in the server HTML; page components do not render `<Head>` titles.
- Components render from section content and keep non-editable keys (classes hooks like `expertise-icon--<slug>` and layout wrappers) in code.
- Styling reads `--m-*` tokens, not literal colors of its own.

## Adopting the contract on another site

1. Create `content/schema.json` listing the site's pages, slots, sections, variants, field definitions and editable tokens.
2. Move each page's copy into `content/pages/<page>.json` and works into `content/works.json`.
3. Split pages into section components registered in `resources/js/sections/registry.tsx`; have each page render `<SectionList>` (or per-slot `SectionList`s).
4. Copy `content/` (Go loader), `editor/` (validation, snapshots, tokens, media), `handlers/editor/` and `resources/js/editor/**` from this repository; gate the routes on `APP_ENV=local` in `routes/web.go`.
5. Run `go test ./...`, `npm run check`, and open `/editor` to confirm the forms match the schema.
