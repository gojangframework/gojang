# Contributing to Gojang

First off, thank you for considering contributing to Gojang! It's people like you that make Gojang a great framework for building web applications.

## Code of Conduct

This project and everyone participating in it is governed by common sense and mutual respect. By participating, you are expected to uphold this standard. Please be kind and courteous in all interactions.

## How Can I Contribute?

### Reporting Bugs

Search the [existing issues](https://github.com/gojangframework/gojang/issues)
before opening a bug report. Include enough detail for someone else to reproduce it.

**Great Bug Report Template:**

```markdown
**Description:**
A clear and concise description of the bug.

**To Reproduce:**
Steps to reproduce the behavior:
1. Go to '...'
2. Click on '...'
3. See error

**Expected Behavior:**
What you expected to happen.

**Actual Behavior:**
What actually happened.

**Environment:**
- OS: [e.g. Windows 11, macOS 13, Ubuntu 22.04]
- Go Version: [e.g. 1.26.0]
- Gojang Version: [e.g. commit hash or tag]
- Browser and version: [for UI bugs]

**Additional Context:**
Relevant screenshots or error logs with secrets and personal data removed.
```

### Suggesting Enhancements

Open an [issue](https://github.com/gojangframework/gojang/issues) to suggest an enhancement:

- **Use a clear and descriptive title**
- **Provide a detailed description** of the suggested enhancement
- **Explain why this enhancement would be useful** to most Gojang users
- **List some examples** of how it would be used
- **Mention if you'd be willing to implement it**

### Pull Requests

1. Fork the repository and create a branch from `main`.
2. Make focused changes and run the relevant tests below.
3. Update affected documentation and add user-facing changes under
   **Unreleased** in [CHANGELOG.md](CHANGELOG.md).
4. Open a pull request against `main` and describe what changed and how you tested it.
   Maintainers review the changes and the CI results before merging.

### Running Tests

Use Go 1.26.0 or newer and install [Task](https://taskfile.dev/installation/).
`task test` regenerates the Ent models and runs the Go suite. You can also run
Go tests directly using the default settings in your shell.

```bash
go test ./...
go test -cover ./...
go test ./app/gojang/http/handlers
```

The separate Linux race job uses a C compiler.
To run the PostgreSQL migration test locally, set `GOJANG_TEST_POSTGRES_URL`
to a test database URL whose user can create schemas.

For HTMX changes, use Node.js 20 or newer to install the browser test
dependencies and run the Playwright suite.

```bash
npm ci
npx playwright install
task test-ui
```

This suite uses an isolated Go server and tests Chromium, Firefox, and WebKit.
See the [HTMX migration guide](docs/htmx4-migration.md#verification-and-release)
before upgrading the bundled asset.

### Code Style

- Format changed Go files with `gofmt`.
- Run `go vet ./...` for static checks.
- Use meaningful variable and function names
- Add comments for exported functions
- Keep functions focused and single-purpose

**Good:**
```go
// CreateProduct creates a new product with the given details
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
    // Implementation
}
```

**Less Good:**
```go
func (h *ProductHandler) CP(w http.ResponseWriter, r *http.Request) { // What's CP?
    // Implementation
}
```

### Naming Conventions

- **Files:** `lowercase_with_underscores.go` or `lowercasecamelcase.go`
- **Types:** `PascalCase` (exported) or `camelCase` (unexported)
- **Functions:** `PascalCase` (exported) or `camelCase` (unexported)
- **Variables:** `camelCase` or short names for short scopes (`i`, `err`)

## Performance Considerations

When contributing, keep performance in mind:

- ✅ Use eager loading for relationships: `.WithAuthor()`
- ✅ Add database indexes on frequently queried fields
- ✅ Paginate large result sets
- ✅ Avoid N+1 queries
- ✅ Cache static assets
- ❌ Don't load unbounded result sets
- ❌ Don't make unnecessary database calls in loops

## Security Considerations

Security is paramount. When contributing:

- ✅ Validate all user input
- ✅ Use parameterized queries (Ent handles this)
- ✅ Let Go's `html/template` escape untrusted values.
- ✅ Keep state-changing routes behind the existing CSRF middleware.
- ✅ Use `utils.HashPassword` for password hashes.
- ❌ Never log sensitive data (passwords, tokens, etc.)
- ❌ Never trust user input
- ❌ Never build SQL queries by concatenating user input.

Report suspected security issues privately by [email](mailto:gojangframework@gmail.com).

## Release Process

1. Move the **Unreleased** entries into a dated version section in
   [CHANGELOG.md](CHANGELOG.md).
2. Update the version references in the README and docs, and update the UI
   test package version. Confirm the Go minimum and bundled HTMX version. Set
   the prior stable tag for the PostgreSQL upgrade test in
   [the CI workflow](.github/workflows/test.yml).
3. Create and push an annotated tag for the chosen version. Replace `vX.Y.Z`
   in `git tag -a vX.Y.Z -m "Gojang vX.Y.Z"` and `git push origin vX.Y.Z`.
4. Wait for [the test workflow](https://github.com/gojangframework/gojang/actions/workflows/test.yml)
   to pass on the tag, including the browser matrix, PostgreSQL upgrade test,
   and Go vulnerability check.
5. Publish a [GitHub release](https://github.com/gojangframework/gojang/releases)
   with the changelog, a link to that tag's test run, and any migration or
   rollback steps. State when an upgrade needs downtime or a backup restore.

## Questions?

- Ask a question in [GitHub Discussions](https://github.com/gojangframework/gojang/discussions).
- Email [gojangframework@gmail.com](mailto:gojangframework@gmail.com).
- [Connect on LinkedIn](https://www.linkedin.com/in/harrychanhokim/).

## Thank You!

Every contribution helps make Gojang better for everyone. We appreciate your time and effort! 🙏

---

**Happy Contributing! 🚀**
