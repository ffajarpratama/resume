# Coding Patterns — resume

## Server (stdlib only)

- `http.NewServeMux` with Go 1.22+ patterns (`GET /{$}`, `GET /healthz`, …).
  `go.mod` is `go 1.24`; do not use method patterns below that.
- `signal.NotifyContext` → `srv.Shutdown` with 10s timeout. Read/write/idle timeouts set.
- `log/slog` JSON to stdout. Errors: log with template/path attrs, return generic 500.
- Render into a `strings.Builder` buffer first, then write — a template error
  must never emit a partial page with status 200.

## Templates

- One parsed set: `template.ParseFS(assets, "web/templates/*.html", "web/templates/partials/*.html")`.
- Names: files define `base`, `content`, `projects-area`. `ExecuteTemplate`
  name must match a `{{define}}` **exactly** (a `project-list` vs `projects-area`
  mismatch shipped once — 500 on fragment only, page fine).
- `html/template` autoescaping everywhere. Never `template.HTML` for data values.
- `html/template` strips non-http(s)/mailto URL schemes in `href` —
  a plain-string `tel:` href renders as `#ZgotmplZ`. `Profile.PhoneHref`
  is therefore typed `template.URL` (hardcoded trusted value only);
  keep it that way and verify rendered `tel:` hrefs after changes.
- Fragment (`projects-area`) includes the filter bar, so `ActiveTag` styling
  re-renders server-side on every swap. Keep buttons as `<a role="button">`
  with real `href="/?tag=…#projects"` — no-JS navigation works unchanged.

## HTMX contract

- Filter buttons: `hx-get="/partials/projects?tag=X"`, `hx-target="#projects-area"`,
  `hx-swap="innerHTML"`, `hx-push-url="/?tag=X#projects"`.
- `?tag=` validated against `projectFilters` allowlist; unknown → 400.
- Experience sub-projects: permanently expanded `.exp-block` divs —
  `.exp-heading` (`h4`, project name) + optional muted `.exp-meta` line
  (org · descriptor from `ProjectEntry.Org`/`Descriptor`) + bullet
  list. No accordion/details, no JS.
- Project cards (`.project-card`) are flat panels: white surface, 1px
  border, small radius, no shadow. Hover only darkens the border.

## Vanilla CSS usage (`web/static/custom.css`)

- One hand-written design system file, organised in sections: tokens →
  reset/base → typography → layout → navigation → hero → experience
  timeline → projects/filters → skills → education → contact/footer →
  responsive → print. Reusable component classes (`.shell`, `.meta`,
  `.section-title`, `.timeline-item`, `.project-card`, `.filter-btn`,
  `.tag`, …) over one-off element selectors.
- Design tokens are CSS custom properties on `:root` (color, type,
  spacing, container). Palette: `--bg #fafaf8`, `--ink #202020`,
  `--muted #777777` (metadata/small text only), `--accent #527ca5` with
  `--accent-dark #3e6184` for small text/links; borders are subtle
  neutral greys. Content column is `--container: 54rem` (~864px) with
  experience text capped at 46rem for line length. Mono accents via
  `--font-mono` for metadata (`.meta`) sparingly.
- **Light theme only** (`color-scheme: light`). No dark-mode variant —
  do not add `prefers-color-scheme` blocks without a design decision.
- Typography hierarchy: hero name = Playfair Display 500 (`--font-title`);
  section titles = Instrument Serif italic; experience roles + education
  degree (`.entry-title`) = Instrument Serif regular; project names =
  sans semibold (`--text-xl`); body = system sans, metadata = system
  mono. All faces vendored locally with correct `@font-face` declarations
  (see architecture.md pins; `web/static/fonts/` holds only the three
  active faces — trial candidates were pruned 2026-12-16).
  No external font requests. Sizes come from the `--text-*` token scale
  (1.25 modular ratio on 16px: xs .75 / sm .875 / base 1 / lg 1.125 /
  xl 1.25 / 2xl 1.5 / 3xl 1.875 / 4xl 2.25rem; hero name is
  `clamp(2.5rem, 6vw, 3.5rem)`).
- Contact lives only in the hero, under the role line, as `.contact-link`
  text links with small icons and visible values (`#contact` on the
  list; hero is the only place it appears, and it prints on page 1).
  Layout is a 2-column grid ≥40rem (3 rows left / 2 right), single
  column below that. Footer carries no contact links and the nav has
  no Contact item.
  Icons are separate files in `web/static/icons/` referenced via
  `<img class="contact-icon">` — brand glyphs (LinkedIn/GitHub/
  WhatsApp) are official Font Awesome paths recoloured to ink-soft;
  mail/phone are hand-drawn stroke icons in the same tone.
- Project filtering reads `Project.Category` (single language tag) only.
  `Project.Stack` is display-only tech pills and must never feed
  `validTag`/`filterProjects`.
- Experience timeline: `.timeline-item` is a 2-column grid ≥48rem —
  period in `.timeline-date` (mono, right-aligned), role/company/
  bullets in `.timeline-body` (left hairline). Stacks on mobile.
- Templates carry the semantic hooks; keep class names complete literals
  in both `{{if}}/{{else}}` branches (e.g. filter buttons) so fragment
  swaps render identically.
- Print (`@media print`): hide `.site-header`/`.filters`/`.site-footer`.
  Experience blocks are always expanded, so no print-expansion script
  or CSS is needed.

## Content edits

- All text/data in `content.go` (Profile/Experience/Skills/Education
  transcribed from the root PDF, which wins on conflicts; Projects may
  also draw on `[Fajar] Projects for Web Portfolio.md`). Templates stay dumb.
- New project tag → add to `Projects[].Tags` **and** `projectFilters`, else 400/unreachable.

## Vendoring updates

1. Download pinned release file over `web/static/vendor/<file>`.
2. `shasum -a 256` + byte count; update pin table in architecture.md.
3. `rtk go build ./...` + curl smoke `/static/vendor/<file>` → 200, size matches.

## Review quick hits

Template-name mismatches, unescaped `href` from data, HTMX target id absent
from full page, CDN/external URL creep, print regressions, partial-write on error.
