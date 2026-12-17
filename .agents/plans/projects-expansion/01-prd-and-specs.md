# PRD — projects-expansion

## Goal

Expand the Projects section from 4 to 11 entries using the
user-maintained `[Fajar] Projects for Web Portfolio.md` as an additional
source (paraphrased/condensed), alongside the PDF-sourced experience.

## Decisions (user-approved 2026-12-13)

- Added: Lajoe Store & POS, Dokumo, Masmiinah, Hookd (personal, WIP, no
  repo link yet), OASYS.
- Freelance products (Bright Gas Loyalty Platform, Anggun Praya) are in
  Projects, categorised by stack (Go) — no Freelance filter. They also
  remain in Work Experience.
- Skipped: RSP (intern), POS Wash API (overlaps Rewash domain).
- Periods per the `.md` file. MUFApp from Oct 2023 (contribution start,
  pre-promotion); Dokumo is a single-month contribution (Aug 2025).
- Client/product names used as-is (user confirmed ex-Elemes peers name
  them publicly).
- No invented metrics; wording paraphrased to card length.

## Resulting counts

All = 11 · Go = 8 · Node.js = 1 · PHP = 2. Filters unchanged:
`All, Go, Node.js, PHP` (`?tag=Freelance` → 400).

Note (later revision): `Project.Tags` was split into `Category`
(single language, feeds filters) and `Stack` (display-only tech pills,
≤4 per card). Experience `ProjectEntry` likewise split into
Name/Org/Descriptor. See css-migration plan "Current state handoff".

## Definition of done

- [x] `content.go` projects: 11 entries; `projectFilters` unchanged.
- [x] `partials/projects.html`: meta line hides empty Org
  (`{{if .Org}}`), periods from the `.md` file.
- [x] `go build`/`go vet` clean; curl counts verified
  (All 11 / Go 8 / Node.js 1 / PHP 2 / Freelance 400 / bad tag 400).
- [x] Screenshots 1440/768/360 + HTMX Go-filter click + print-to-PDF
  (all 11 projects present, no overflow).
- [x] Source-of-truth amended in `AGENTS.md`, `architecture.md`,
  `coding-patterns.md` (PDF still wins for Profile/Experience/etc.).

## Status (2026-12-17)

All Definition-of-done items complete. Sole remaining follow-up:
publish Hookd's public repo link in `content.go` once the project is
ready (currently WIP, no link).
