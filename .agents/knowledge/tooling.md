# Tooling — resume

## Shell: `rtk` first

| Need | Command |
|---|---|
| list / tree | `rtk ls <dir>` |
| read | `rtk read <path>` (slices for >200L) |
| search | `rtk grep <pattern> <path>` |
| build/vet | `rtk go build ./...`, `rtk go vet ./...` |

## Smoke check (after any template/handler change)

```sh
go build -o /tmp/resume . && PORT=18923 /tmp/resume &
curl -s -o /dev/null -w '%{http_code}\n' localhost:18923/                                  # 200
curl -s -o /dev/null -w '%{http_code}\n' 'localhost:18923/partials/projects?tag=Go'        # 200
curl -s -o /dev/null -w '%{http_code}\n' 'localhost:18923/partials/projects?tag=Bad'       # 400
curl -s -o /dev/null -w '%{http_code}\n' localhost:18923/static/vendor/htmx.min.js         # 200
curl -s -o /dev/null -w '%{http_code}\n' localhost:18923/healthz                           # 200
kill %1
```

## graphify gate

Use only when graph exists: `[ -f graphify-out/graph.json ] && graphify query "…"`.
No graph → `rtk grep`/`rtk read`. Never run indexing unasked.

## Conventions retained

- Caveman/terse chat output; code/commits/docs normal prose.
- Max 3 source files read per turn unless task needs more; grep first.
- No subagents for exploration. No commits/push without explicit ask.
