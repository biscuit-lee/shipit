# Shipit

- Start with `git status --short --branch`. Read `WORK.md` if it exists. Inspect the affected code, tests, and docs, and preserve existing work.
- For nontrivial changes, record acceptance criteria and planned verification before editing. Create root `WORK.md` only when a task spans sessions. Record the goal, branch and base commit, completed work, actual check results, blockers, and the next action. Reconcile it with Git when resuming and remove it when the task closes.
- For API or pricing changes, read [the MVP requirements](docs/mvp/README.md), [OpenAPI](docs/mvp/openapi.yaml), and the affected fixtures. Flag differences between requirements and observed behavior. Update the existing docs and fixtures when the change affects their claims.
- For Go changes, format changed files and run `go vet ./...` and `go test ./...`. Run `go test -race ./...` for concurrency, cancellation, admission, or telemetry changes. For demo changes, run the [README smoke check](README.md#run-the-demo). For browser behavior changes, exercise the affected journey in a browser.
Before handoff, inspect the complete task diff and run Git whitespace checks.
For changes affecting API contracts, pricing or packing algorithms, concurrency, admission control, security, or multiple subsystems, automatically delegate one read-only review to an independent subagent when available.
Require actionable findings with file and line references. Fix valid issues and rerun affected tests. Skip independent review for trivial changes and report when delegation is unavailable.
- Finish every coding task with changes, acceptance criteria marked met, unmet, or unverified, and verification commands with actual results and reasons for any blocked or skipped checks. Include documentation updates, remaining risks or follow-ups, and the base revision, diff commands, and any untracked files needed for review.
- Report task completion for the user's acceptance. Commit, push, create a pull request, or merge only when the user explicitly instructs you to take that action.
