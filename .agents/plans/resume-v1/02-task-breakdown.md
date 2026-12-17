# Task breakdown — resume-v1

- [x] Extract PDF text; transcribe profile/skills/experience/education into `content.go`
- [x] Purge hookd harness: `.agents/plans/w1-foundation/`, old knowledge files,
      Tailwind pipeline (`package*.json`, `tailwind.config.js`, in/out.css,
      `node_modules/`), `web/view/`, `tmp/`, empty `docker-compose.yml`, `.air.toml`
- [x] Vendor pinned assets: HTMX 2.0.4 + Pico 2.0.6 → `web/static/vendor/`
      (sizes + SHA-256 recorded in architecture.md)
- [x] Templates: base shell, index sections, `projects-area` fragment with
      HTMX filter buttons + no-JS fallback hrefs
- [x] Handlers: `/`, `/partials/projects`, `/static/`, `/healthz`; buffered
      rendering; tag allowlist; graceful shutdown
- [x] `custom.css` overrides + print rules; favicon inline SVG
- [x] Dockerfile (go1.24 builder → distroless/static), README, `go.mod` → 1.24
- [x] Rewrite `AGENTS.md` + `.agents/knowledge/{architecture,coding-patterns,tooling}.md`
- [x] Verify: build/vet clean; curl smoke all routes incl. fragment counts per tag
- [ ] Deploy — decided 2026-12-17: Biznet Gio VPS (host Nginx proxy,
  build on server); domain purchase + execution pending (see
  css-migration Revision v10)
