# Copilot Review Exporter

Exports non-outdated GitHub Copilot review comments for a given repo and PR into a Markdown file.

## Requirements

- Go 1.21+
- GitHub CLI `gh` installed and authenticated (`gh auth login`)

## Usage

```bash
go run . --repo owner/repo --pr 123
```

Optional flags:

- `--author` comma-separated logins to include (default `github-copilot[bot]`)
- `--out` output directory (default current directory)

Example:

```bash
go run . --repo octo-org/octo-repo --pr 42 --author github-copilot[bot] --out ./out
```
