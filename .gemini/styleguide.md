# Gemini Code Assist Style Guide

When reviewing code in this repository:

- **Follow Librarian conventions:** Ensure changes conform to
  [`doc/howwewritesoftware.md`](/doc/howwewritesoftware.md) and
  [`doc/howwewritego.md`](/doc/howwewritego.md).
- **Enforce idiomatic Go and tests:** Flag patterns that conflict with
  [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and
  [Go Test Comments](https://go.dev/wiki/TestComments).
- **Write clear Markdown (human-facing docs only):** Follow the
  [Google Markdown Style Guide](https://google.github.io/styleguide/docguide/style.html)
  when editing human-facing Markdown docs (`doc/**/*.md`, `README.md`,
  `CONTRIBUTING.md`), excluding agent instruction files (`AGENTS.md`,
  `.agents/`, `.gemini/`).
- **Avoid excessive blank lines:** Use line breaks only to signal context
  shifts. Avoid unnecessary vertical padding.
- **Target Go 1.27 or later:** This project requires Go >= 1.27 (matching
  `go.mod`) and uses Go 1.27 language and standard library features (such as
  `strings.CutLast` and directly initializing promoted fields of embedded
  structs in composite literals). Exclude review warnings based on older Go
  versions; CI verifies compilation and linting on the Go version in `go.mod`.
