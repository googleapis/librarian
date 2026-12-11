# Gemini Code Assist Style Guide

When reviewing code in this repository:

- **Follow Librarian conventions:** Ensure changes conform to
  [`doc/howwewritesoftware.md`](/doc/howwewritesoftware.md) and
  [`doc/howwewritego.md`](/doc/howwewritego.md).
- **Target Go 1.27 or later:** This project requires Go >= 1.27 (matching
  `go.mod`) and uses Go 1.27 language and standard library features (such as
  `strings.CutLast` and directly initializing promoted fields of embedded
  structs in composite literals). Exclude review warnings based on older Go
  versions; CI verifies compilation and linting on the Go version in `go.mod`.
