# Architecture — Fajar Pratama — Resume

Personal resume/portfolio site for Fajar Pratama Purwantoro Putra,
Senior Backend Engineer. Server-rendered Go, HTMX fragments, vanilla CSS
design system (light theme, Editorial Minimalism).

## Source of truth

`Fajar Pratama Purwantoro Putra - Resume (2026) v3 (2).pdf` at repo root
for Profile/Experience/Skills/Education (PDF wins on conflicts).
Projects additionally draw on `[Fajar] Projects for Web Portfolio.md`
at repo root (user-maintained; wording paraphrased/condensed into
`content.go`). Audience: employers/recruiters. Language: as in PDF (English).

## Layout

```
main.go                     mux, handlers, embed FS, graceful shutdown
content.go                  Profile/Skills/Experiences/Projects/Education data
web/templates/base.html     {{define "base"}} shell: head, nav, footer
web/templates/index.html    {{define "content"}} all sections
web/templates/partials/projects.html
                            {{define "projects-area"}} filter bar + cards
web/static/vendor/          pinned htmx.min.js
web/static/fonts/           vendored serif woff2 (Playfair Display, Instrument Serif)
web/static/custom.css       design system: tokens, base, components, print
Dockerfile                  golang:1.24-alpine build → distroless/static
```

Templates + static are embedded (`//go:embed web/templates web/static`);
the binary needs no sibling files.

## Routes

| Route | Purpose |
|---|---|
| `GET /` | Full page. `?tag=` filters projects (no-JS path) |
| `GET /partials/projects?tag=` | HTMX fragment: filter bar + project cards |
| `GET /static/` | Vendored HTMX + custom.css |
| `GET /healthz` | `ok` |

Unknown `tag` → `400`. Tags allowlisted in `content.go:projectFilters`
(`All, Go, Node.js, PHP`). Projects are distilled from
experience sub-projects; stacks only where PDF evidences them.

## Data flow

PDF → `content.go` structs → `pageData` → `html/template` (autoescaped)
→ full page, or `projects-area` fragment swapped into `#projects-area`
by HTMX (`hx-get`/`hx-target`/`hx-swap="innerHTML"`/`hx-push-url`).
Experience sub-projects render permanently expanded (`.exp-block`); no
accordion interaction. Freelance work lives only in Experience — the
Projects list/filters are `All, Go, Node.js, PHP`.

## Vendored asset pins

| Asset | Version | File | Bytes | SHA-256 |
|---|---|---|---|---|
| HTMX | 2.0.4 | `web/static/vendor/htmx.min.js` | 50917 | `e209dda5c8235479f3166defc7750e1dbcd5a5c1808b7792fc2e6733768fb447` |
| Instrument Serif Italic (latin) | v5 | `web/static/fonts/instrument-serif-medium-italic.woff2` | 15684 | `6ee678c33f388dd7ba59700ebea635deb98821baafd817b09891f7927177f702` |
| Instrument Serif Regular (latin) | v5 | `web/static/fonts/instrument-serif-medium.woff2` | 15040 | `60c06664b5a95c7de6cc3e00d1f9034d78bd1e40b564016b241674449a067d4d` |
| Playfair Display (latin, variable wght 400–900, declared 500) | — | `web/static/fonts/playfair-display.woff2` | 38460 | `5d91eb5d522a03081946c44c8ca17c902230dfed5f0f9b5014262135d47b15b2` |

Source: `cdn.jsdelivr.net/npm/htmx.org@2.0.4/dist/htmx.min.js` for HTMX;
Google Fonts (OFL) for the serif faces (Playfair Display file is the
variable font, declared `font-weight: 500` in `custom.css`).
Update procedure: see coding-patterns.md. (Pico CSS removed 2026-12-13;
styling is now hand-written in `web/static/custom.css` — see
`.agents/plans/css-migration/`.)

## TBD (non-blocking)

- Deploy: Biznet Gio VPS decided 2026-12-17 (Dockerfile ready; image
  built on server, existing host Nginx reverse proxy; compose file
  pending) — execution pending
- Custom domain: to be purchased; TLS via Certbot after DNS points
  at the VPS
- Analytics (default: none; revisit after deploy)
