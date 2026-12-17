# Task Breakdown — css-migration

Ordered steps executed 2026-12-13:

1. Rewrite `web/static/custom.css` as the design system (tokens on
   `:root`; sections per 01-prd-and-specs.md). Light theme only.
2. Restyle templates with component classes:
   - `base.html` — `.site-header`/`.nav-inner`/`.brand`/`.site-nav-links`,
     `.shell` layout, `.site-footer`; single stylesheet link; footer
     credit updated; print-expansion script added (step 5).
   - `index.html` — `.hero` + `.meta` kicker, numbered `.section-title`s,
     `.timeline`/`.timeline-item` experience, `.education-block`,
     `.skills-list`; IDs, data flow, `details[open]` logic unchanged.
   - `partials/projects.html` — `.filter-btn` (+`.filter-btn-active`
     branch as complete literals), `.project-grid`/`.project-card`,
     `.tag` chips; HTMX attributes unchanged.
3. Update `main.go` header comment (stack description only, no logic).
4. Build + vet; curl smoke matrix (`/`, `?tag=Go`, fragment, bad tag
   400, statics, `/healthz`, unknown path 404).
5. Browser verification (headless Chrome):
   - Desktop 1440px and mobile 390px screenshots inspected; 390px
     verified via CDP device emulation (`scrollWidth == innerWidth`).
   - HTMX: clicked Go filter in-browser — fragment swapped, URL pushed,
     active pill rendered, 2 cards shown.
   - Print: Chrome does **not** paint closed `<details>` contents from
     CSS alone (verified: print-to-PDF dropped those bullets despite
     `display:block`/`content-visibility` overrides). Fix: tiny
     `beforeprint`/`afterprint` script in `base.html` opens closed
     details for printing and restores them; CSS print rules kept as
     no-JS fallback. Re-verified in print-to-PDF (bullets present,
     header/filters/footer hidden).
6. Delete `web/static/vendor/pico.min.css`; rebuild; re-run smoke
   (Pico URL now 404, custom.css 200).
7. Update docs (`AGENTS.md`, knowledge files, `README.md`) and this plan.

## Refinement pass — Editorial Minimalism v2 (2026-12-13)

User-directed redesign pass against paco.me / emilkowal.ski references
(principles only, no copied layouts):

- Palette to brief values (`#fafaf8` bg, `#202020` ink, `#777` muted,
  `#527ca5` accent / `#3e6184` accent-dark); container 70rem → 54rem
  (864px), experience measure capped at 46rem.
- Removed dashboard/template cues: brand square, numbered section
  indexes (01–06), timeline rail/dots, hero kicker line, boxed card
  backgrounds/radius/shadows, filled filter pills, tag chips, blue
  skills labels, education accent bar.
- Replaced with editorial devices: plain section headings, hairline
  separators, structured experience list, hairline-top project entries
  (2-col ≥768px), text-link filters (active = accent underline), plain
  mono tag labels, quiet text navigation (mono uppercase micro-links).
- Verified: screenshots at 1440/768/360 (no horizontal overflow at any
  width), HTMX Go-filter click, print-to-PDF (details expanded,
  header/filters/footer hidden), `go build`/`go vet` clean.

## Revision v3 — expanded experience, project scope, serif headings (2026-12-13)

User-directed revisions:

1. Experience permanently expanded: `<details class="exp-details">`
   replaced by `.exp-block` divs (`h4.exp-heading` + bullets). Print
   `beforeprint` script removed (no longer needed).
2. Freelance removed from Projects: Bright Gas / Wedding SaaS entries
   deleted from `projects`, `Freelance` dropped from `projectFilters`
   (now `All, Go, Node.js, PHP`; `?tag=Freelance` → 400). No content
   lost — both are detailed under Freelance Backend Engineer in
   Experience (`content.go`).
3. Serif headings: Instrument Serif vendored locally
   (`web/static/fonts/instrument-serif-regular.woff2`, latin regular,
   15,040 bytes, SHA-256 in architecture.md pins). Applied to name,
   section titles, and `h3` headings only; sans body, mono metadata
   unchanged. (First download was the italic subset — caught in
   screenshot QA, replaced with the regular subset.)
- Verified: screenshots 1440/768/360, HTMX Go click, print-to-PDF,
  `go build`/`go vet` clean, zero `<details>` in rendered page.

## Revision v4 — sturdier serif (Lora Medium)

Instrument Serif has a single hairline-weight face and read too thin
at heading sizes. Replaced with Lora Medium (500, latin woff2,
21,928 bytes) vendored at `web/static/fonts/lora-medium.woff2`
(SHA-256 in architecture.md pins): wider proportions, sturdy strokes,
larger apparent size. Heading sizes bumped (hero clamp to 4.75rem,
mobile hero capped at 2.75rem under 480px). Instrument file deleted.
Alternatives considered: Source Serif 4 (wide/sturdy), Merriweather
(widest, slightly slabby), PT Serif (400/700 only), Georgia (system,
inconsistent off macOS/Windows). Verified visually at 1440/768/360.

## Revision v8 — skills order, contact dedup, tel:/WhatsApp (2026-12-14)

- Technical Skills moved directly after Summary (nav reordered to
  match: Summary, Skills, Experience, Projects, Contact).
- Dedicated Contact section removed. Contact links live in the hero
  (primary, prints on page 1) and in the footer (`id="contact"`).
- Phone is dual-action in one list item: number as `tel:` link plus a
  "WhatsApp" label linking `wa.me/6282243089903` (new
  `Profile.WhatsAppURL`).
- Bug found & fixed: the `tel:` href had been silently neutralised to
  `#ZgotmplZ` by `html/template`'s URL filter (only http/https/mailto
  pass for plain strings). `Profile.PhoneHref` is now typed
  `template.URL` (hardcoded trusted value); rendered
  `href="tel:+6282243089903"` verified.
- Verified: screenshots 1440/768/360, HTMX Go click, print-to-PDF
  heading order (Summary → Skills → Experience → Projects →
  Education), `go build`/`go vet` clean.

## Current state handoff (2026-12-15, post-v8 revisions)

Supersedes v4–v8 typography/contact details above. Read this section
first in a new session (plus AGENTS.md + knowledge files).

- **Typography hierarchy (final):** hero name = Lora 500
  (`--font-title`, `web/static/fonts/lora-medium.woff2`); section
  titles = Instrument Serif italic 400; experience roles + education
  degree (`.entry-title`) = Instrument Serif regular 400; project
  names = sans 600 `--text-base` (user's settled choice);
  exp sub-headings = sans 600 `--text-base`. Type scale tokens
  `--text-xs..4xl` (1.25 ratio, 16px base); hero
  `clamp(2.5rem, 6vw, 3.5rem)`. `@font-face` declarations corrected
  (Instrument regular+italic faces, Lora static 500).
- **Type scale + timeline:** all font sizes tokenized (only hero clamp
  + print 10.5pt literal). Experience is a date-left timeline ≥48rem
  (`.timeline-date` right-aligned mono period, `.timeline-body` with
  left hairline); stacks on mobile.
- **Experience org split:** `ProjectEntry` = Name/Org/Descriptor/Bullets.
  Renders `h4` name + muted `.exp-meta` line (org · descriptor).
- **Projects:** `Category` (single language, feeds filters) split from
  `Stack` (display-only pills). Flat panel cards (surface bg, 1px
  border, 6px radius, no shadow). Filters: All/Go/Node.js/PHP.
- **Contact (final):** only in hero under role line, as text links with
  icons and visible values (Email/Phone/WhatsApp/LinkedIn/GitHub),
  2-column grid ≥40rem (3 left / 2 right), 1 column below. No bottom
  Contact section, no nav Contact item, footer credit only.
  `id="contact"` is on the hero list.
- **Icons:** separate files in `web/static/icons/*.svg` via
  `<img class="contact-icon">`. LinkedIn/GitHub/WhatsApp = official
  Font Awesome brand paths recoloured `#454545`; mail/phone = stroke
  icons. No inline SVG in templates.
- **User tweaks kept:** hero role is `h2.hero-role` (`--text-2xl`),
  brand removed from nav (`.nav-inner` justify-end), footer name
  removed (`.footer-inner` justify-end), `text-transform: uppercase`
  removed from filter buttons + project tags, skills kept as
  mono-label/text rows (pill experiment reverted by user).
- **Fonts directory:** `web/static/fonts/` holds several candidate
  faces (~7 files, all embedded in the binary — user still trialling;
  active = Lora + Instrument regular/italic). Repo-root `fonts/` holds
  trial downloads + README manifest, incl. Playfair Display variable
  (trial only, unused; if adopted for title use weight 600+).
- **tel: gotcha:** `Profile.PhoneHref` is `template.URL` (see
  coding-patterns.md) — plain string renders `#ZgotmplZ`.
- **Open threads:** deploy target/domain TBD (architecture.md);
  Hookd has no public repo link yet (WIP); font final pick may still
  change (swap = `@font-face` + `--font-serif`/`--font-title` only);
  consider pruning unused candidate fonts from `web/static/fonts/`
  once settled.
- **Git:** repo has no commits yet — everything is untracked.
  Recommend an initial commit in a fresh session before more changes.

## Revision v9 — font pick locked + prune; contact redesign rejected (2026-12-16)

User decisions 2026-12-16:

- Font settled: Playfair Display (`--font-title`, declared 500; variable
  file wght 400–900, 38,460 B) + Instrument Serif regular/italic. This
  supersedes the v4 Lora pick and the Lora references in the handoff
  above; docs drift corrected in `architecture.md` pins and
  `coding-patterns.md` (historical sections above left untouched).
- Pruned `web/static/fonts/{lora-medium,merriweather-medium,pt-serif-bold,pt-serif-medium,source-serif-medium}.woff2`
  (197,428 bytes; zero remaining references in `web/`) and deleted the
  repo-root `fonts/` trial folder (user-approved).
  `web/static/fonts/` now holds only the three active faces.
- Contact icon-only redesign (inspired by the old github.io portfolio)
  considered and rejected by user: hero contact links remain icon +
  visible text per v8. No template/CSS changes.
- Verified: `go build`/`go vet` clean; curl smoke — `/`, `?tag=Go`
  fragment, bad tag 400, htmx, custom.css, and the three active fonts
  200; pruned font URLs 404; `/healthz` 200.

## Revision v10 — deploy decided (Biznet Gio VPS); pre-commit plan audit (2026-12-17)

User decisions 2026-12-17:

- Deploy target decided: Biznet Gio VPS (service restored after the
  Dec 2026 outage), Docker image built on the server, existing host
  Nginx as reverse proxy (no new proxy container; Caddy considered
  and not adopted). Custom domain to be purchased; TLS via Certbot
  once DNS points at the VPS. Analytics stays none for now (revisit
  after deploy). The `docker-compose.yml` + `.dockerignore` for the
  VPS topology are not yet written — pending task.
- Pre-commit audit of all plan files: resume-v1 deploy checkboxes
  annotated with this decision (still unchecked: execution pending);
  projects-expansion all done except the Hookd link follow-up; font
  and contact threads from the handoff above closed by v9.
- `.gitignore`: `/.agents` un-ignored so plans/knowledge join the
  initial commit; `.air.toml` ignored (local Air live-reload config,
  previously listed as purged in resume-v1).
- Consolidated open items after this audit: (1) write
  `docker-compose.yml`/`.dockerignore` + deploy to Biznet Gio,
  (2) buy custom domain + TLS, (3) Hookd public repo link when ready,
  (4) analytics decision deferred (default none), (5) initial git
  commit (this audit prepares it).
