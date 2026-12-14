# Claude instructions

Use `AGENTS.md` as the canonical agent instructions for this repository. It defines the repository boundary, Go-only implementation rule, validation commands, content guardrails, and push policy.

The shortest offline validation loop is:

```bash
go test ./...
go vet ./...
test -z "$(gofmt -l cmd/profile-feed)"
```
