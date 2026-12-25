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

## Content and assets

Case studies and their screenshots live in `content/content.go` and
`public/images/works/screens/`. Site images are in `public/images/`; fonts are
self-hosted from `public/fonts/`.