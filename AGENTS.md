# Universal Router development

Go implementation at repo root (main.go, router.go, modes.go); the Blood contender lives in contenders/blood/. Run `go test ./...` and `go build -o universal-router .`. The 17 skill manuals live in skills/ and are embedded at build time; the single installable skill is universal-router/SKILL.md. After changing routes or manuals, rerun the tests and rebuild. Explicit user scope, host permissions, and the user request stay authoritative. Do not publish private transcripts or credentials.
