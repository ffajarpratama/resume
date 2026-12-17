# PRD — resume-v1

## Goal

Replace copied hookd project harness/docs with a personal resume site for
Fajar Pratama Purwantoro Putra (Senior Backend Engineer), content from the
source PDF at repo root (`…Resume (2026) v3 (2).pdf`, kept untouched).

## Constraints (locked)

- Only Go (stdlib), HTMX, Pico CSS. Vendored assets, no CDN, no Node/Tailwind,
  no database, no JS framework, no build step beyond `go build`.
- No-JS must still work: server-side `?tag=` filtering, native `<details>`.
- Print-friendly (nav/filters hidden, details expanded).

## Sections (from PDF)

Hero/profile + contact links → Summary → Work Experience (Elemes Group
Senior 2024–2026 incl. MUFApp/Leadsync sub-projects, Backend 2022–2024 incl.
Kelas Bersama/Rewash, Freelance 2024–2026, Intern 2021) → Projects
(filterable cards: All/Go/Node.js/PHP/Freelance) → Technical Skills →
Education (BSc Informatics, Universitas Islam Indonesia) → Contact.

## Routes contract

`GET /` full page · `GET /partials/projects?tag=` fragment (400 on unknown
tag) · `GET /static/` vendored assets · `GET /healthz`.

## Definition of done

- [x] `rtk go build ./...` + `rtk go vet ./...` clean
- [x] curl smoke: `/`, all tag fragments, statics, `/healthz` 200; bad tag 400; unknown path 404
- [x] No tailwind/hookd/node references in app code
- [x] Dockerfile builds distroless binary (not docker-built here)
- [ ] Deploy target + domain — decided 2026-12-17 (Biznet Gio VPS, build
  on server behind host Nginx; domain to be purchased, execution pending
  — see css-migration Revision v10)
