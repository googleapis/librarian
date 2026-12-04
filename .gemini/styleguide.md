# Gemini Code Assist Style Guide

This guide defines the standards for code generation, refactors, and code
reviews for this repository.

When reviewing or generating code, apply the following checks and references:

- **Follow local standards:** Ensure all changes conform to
  [`doc/howwewritesoftware.md`](/doc/howwewritesoftware.md) and
  [`doc/howwewritego.md`](/doc/howwewritego.md), which
  define the project’s architectural patterns, design decisions, and testing
  requirements.
- **Verify testing quality:** Add or update tests as needed, following the
  guidance in [Go Test Comments](../doc/styleguide/go-test-comments.md).
- **Enforce idiomatic Go:** Flag patterns that conflict with the recommendations
  in [Go Code Review Comments](../doc/styleguide/go-code-review-comments.md).
- **Write clear Markdown:** Follow the
  [Google Markdown Style Guide](../doc/styleguide/markdown-style-guide.md).
- **Write proper commit messages:** Follow the conventions in
  [`CONTRIBUTING.md` → Commit Messages](../CONTRIBUTING.md#commit-messages).
  Commit messages should be written in complete sentences and use the
  imperative mood.
- **Avoid excessive blank lines:** Use line breaks only to signal context
  shifts. Avoid unnecessary vertical padding.
- **Target Go 1.27 or later:** This project requires Go >= 1.27 (matching
  [`go.mod`](/go.mod)) and uses Go 1.27 language and standard library features
  (such as `strings.CutLast` and directly initializing promoted fields of
  embedded structs in composite literals). Exclude review warnings based on
  older Go versions; CI verifies compilation and linting on the Go version in
  `go.mod`.
