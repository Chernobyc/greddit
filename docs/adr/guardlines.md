# Development and CI security checks

- **Development tools.** Reuse Task and Docker Compose so local checks and CI share pinned tools. Installing each CLI on the host takes more setup.
- **Formatting.** Use standard `gofmt` and `templ fmt`, with Git attributes and EditorConfig for consistent line endings and editor defaults across platforms.
- **Lint.** Use the widely adopted `golangci-lint` with `gosec`. The maintainer already knows it, and one command replaces several separate linter invocations.
- **Generated code.** Regenerate sqlc and templ output in a temporary copy and compare it with Git. Generating during every build would add generator setup to the application build.
- **Pre-commit.** Use a Git hook to check staged files with the existing Compose tools. A separate hook manager would add another installation step.
- **CI.** Use GitHub Actions on pushes and pull requests. It is built into the repository host and reuses the local Task commands.
- **Vulnerability scans.** Use `govulncheck` for Go dependencies and Trivy for the final image. Trivy reports all findings and blocks fixable high and critical issues.
- **Dependency updates.** Run Renovate daily for direct and indirect dependencies, images, Actions, and CLIs. Dependabot alerts feed security PRs, and Renovate regenerates sqlc and templ output.
- **Bundled assets.** Update Bootstrap and HTMX with SHA-256 verification. Keeping them bundled avoids requiring a frontend package manager for the demo.
