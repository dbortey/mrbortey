# MrBortey Portfolio

Personal portfolio for David Bortey, built with Laravel for Go, Inertia v3, React, TypeScript and Tailwind CSS v4.

## Pages

- `/` — Home, skills, socials and the Mail Me form
- `/about` — About Me, testimonials and social links
- `/works` — Works list
- `/works/{slug}` — Case studies (Einheit, My Escrow Africa, Melz Logistics, Kapital Pool, Fish Africa)
- `/start-project` — Two-step project inquiry form

## Setup

Requirements: Go 1.27+ and Node.js 22.18+ (or 24.11 / 26+).

```sh
cp .env.example .env
go run . key:generate
go run . migrate
npm install
npm run build
go run . serve --host=127.0.0.1 --port=8000
```

The app uses SQLite at `storage/database.sqlite`. The file is created by
`go run . migrate` and is not committed.

## Development

```sh
npm run dev
```

This runs the Go server with live reload, the queue worker and Vite together.
You can also run `go run . serve` and `npm run dev:vite` in separate terminals.

## Checks

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
```

With the app running on port 8000, the visual smoke check is:

```sh
python tests/visual/shell.spec.py
```

## Hosting

The site is deployed on Vercel as a static Vite build plus a Go serverless
function:

- `vercel.json` configures the build and routes every non-static request to
  `api/index.go`.
- `api/index.go` initializes `laravel.New` once per function instance and
  serves the application.
- Vercel builds the Go function from the root `go.mod`.
- Production uses encrypted cookie sessions and an in-memory cache, so no
  SQLite or other persistent filesystem is required.
- `content/` JSON files are embedded in the Go binary for runtime loads when
  the content directory is not present.
- SEO metadata is rendered server-side with the framework head package:
  per-page titles, descriptions, canonical URLs, Open Graph/Twitter tags,
  JSON-LD (`seo/seo.go`), plus `/robots.txt` and `/sitemap.xml`.
- AI search friendliness: `/llms.txt` provides a concise site guide,
  `/llms-full.txt` exposes the full page and case-study copy, `robots.txt`
  explicitly allows search and AI crawlers, and the server head includes
  `Person`, `WebSite`, `WebPage`, `CreativeWork` and breadcrumb JSON-LD.
- On the first full page load a branded loading screen covers the site while
  the frontend prefetches every page, page chunk, content image and font
  through Inertia prefetching (`resources/js/preload.ts`).
- Email uses the custom SMTP transport in `mails/smtp.go`; configure
  `MAIL_MAILER=smtp`, `MAIL_HOST`, `MAIL_PORT`, `MAIL_USERNAME`,
  `MAIL_PASSWORD`, and `MAIL_FROM_ADDRESS` in the Vercel environment.
- Required Vercel environment variables are listed in
  `.env.production.example`; set the real values in the Vercel project, never
  in Git.

The `mrbortey.switgh.com` DNS record is managed in the Cloudflare `switgh.com`
zone.

## Content and assets

Case studies and their screenshots live in `content/content.go` and
`public/images/works/screens/`. Site images are in `public/images/`; fonts are
self-hosted from `public/fonts/`.