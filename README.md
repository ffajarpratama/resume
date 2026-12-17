# Fajar Pratama — Resume

Personal resume/portfolio site. Go stdlib server, `html/template`,
HTMX fragments for project filtering, hand-written vanilla CSS
(design tokens in `web/static/custom.css`, light theme). No database,
no Node, no CDN, no build step beyond `go build`.

Content lives in `content.go`, transcribed from the owner's resume PDF
(source of truth; the PDF itself is not kept in this repo). Vendored
asset versions: see `.agents/knowledge/architecture.md`.

## Run

```sh
go build -o resume . && ./resume          # :8080
PORT=3000 ./resume                         # custom port
go run .                                   # dev
```

## Docker

```sh
docker build -t resume .
docker run -p 8080:8080 resume
```

Or via Compose (single service, loopback only — put the host Nginx
reverse proxy in front in production):

```sh
docker compose up -d --build   # build + run on 127.0.0.1:8080
docker compose logs -f resume
docker compose down
```

Deploy/update on the server: `git pull && docker compose up -d --build`,
then smoke-check `/` and `/healthz`. Rollback: `git checkout <previous>
&& docker compose up -d --build`.

## Routes

| Route | Purpose |
| --- | --- |
| `GET /` | Full resume page (`?tag=` filters projects, works without JS) |
| `GET /partials/projects?tag=` | HTMX fragment: filter bar + project cards |
| `GET /static/` | Vendored HTMX + `custom.css` (design system) |
| `GET /healthz` | `ok` |

## License

MIT — see [LICENSE](LICENSE).
