# PRD — css-migration

## Goal

Replace Pico CSS with a hand-written vanilla CSS design system
(Approach B). Direct redesign — no parity recreation of the old Pico
appearance. Direction: Editorial Minimalism with Subtle Technical
Accents (light off-white background, near-black type, muted secondary
text, restrained blue accent, sans-serif primary with monospace
metadata, generous whitespace, no excessive cards/shadows/gradients).

## Decisions (user-approved 2026-12-13)

- Vanilla CSS + custom design tokens. No Tailwind, no Node/npm, no CSS
  framework, no build step beyond `go build`.
- Light theme only. Pico's automatic `prefers-color-scheme` dark mode
  is intentionally dropped (`color-scheme: light`).
- Direct redesign rather than parity-first.
- Deleting `web/static/vendor/pico.min.css` approved after the
  replacement stylesheet is implemented and verified.

## Constraints (unchanged)

- Go stdlib + `html/template` + HTMX architecture untouched; routes,
  HTMX fragment contract, `?tag=` allowlist (400 on unknown), native
  `<details>` experience, and no-JS fallback preserved.
- Print: hide header/filters/footer, expand experience details.
- No external requests (CDN/fonts/analytics). System font stacks only.
- Content unchanged (`content.go` untouched; PDF remains source of truth).

## Definition of done

- [x] `web/static/custom.css` rewritten as organised design system:
  tokens, reset/base, typography, layout, navigation, hero, experience
  timeline, projects/filters, skills, education, contact/footer,
  responsive, print.
- [x] Templates restyled with component classes; Pico links/classes removed.
- [x] `rtk go build ./...` + `rtk go vet ./...` clean; curl smoke matrix passes.
- [x] Browser verification: desktop 1440px and mobile 390px screenshots
  inspected; no horizontal overflow at 390px; HTMX filter swap checked
  in-browser; print-to-PDF checked (header/filters/footer hidden,
  closed details expanded — see 02-task-breakdown.md note).
- [x] `pico.min.css` deleted; no `pico` references in app code/templates.
- [x] Docs updated: `AGENTS.md`, `architecture.md`, `coding-patterns.md`,
  `README.md`.
