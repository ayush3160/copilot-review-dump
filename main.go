package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/davecgh/go-spew/spew"
)

type reviewComment struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	Path      string    `json:"path"`
	Position  *int      `json:"position"`
	Line      *int      `json:"line"`
	Side      string    `json:"side"`
	CommitID  string    `json:"commit_id"`
	HTMLURL   string    `json:"html_url"`
	Outdated  bool      `json:"outdated"`
	CreatedAt time.Time `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
}

type githubClient struct {
	ghPath string
}

func newGitHubClient() (*githubClient, error) {
	ghPath, err := exec.LookPath("gh")
	if err != nil {
		return nil, fmt.Errorf("gh cli not found in PATH")
	}
	return &githubClient{
		ghPath: ghPath,
	}, nil
}

func (c *githubClient) listReviewComments(ctx context.Context, owner, repo string, prNumber int) ([]reviewComment, error) {
	perPage := 100
	page := 1
	var all []reviewComment

	for {
		endpoint := fmt.Sprintf("/repos/%s/%s/pulls/%d/comments?per_page=%d&page=%d", owner, repo, prNumber, perPage, page)
		cmd := exec.CommandContext(ctx, c.ghPath, "api",
			"-H", "Accept: application/vnd.github+json",
			"-H", "X-GitHub-Api-Version: 2022-11-28",
			endpoint,
		)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		stderr, err := cmd.StderrPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}

		body, err := io.ReadAll(stdout)
		if err != nil {
			return nil, err
		}
		errBody, _ := io.ReadAll(stderr)
		if err := cmd.Wait(); err != nil {
			msg := strings.TrimSpace(string(errBody))
			if msg == "" {
				msg = err.Error()
			}
			return nil, fmt.Errorf("gh api error: %s", msg)
		}

		var pageItems []reviewComment
		if err := json.Unmarshal(body, &pageItems); err != nil {
			return nil, err
		}
		all = append(all, pageItems...)

		if len(pageItems) < perPage {
			break
		}
		page++
	}

	return all, nil
}

func parseRepo(repoFlag string) (string, string, error) {
	parts := strings.Split(strings.TrimSpace(repoFlag), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo format, expected owner/repo")
	}
	return parts[0], parts[1], nil
}

func matchesAuthor(login, authorFilter string) bool {
	login = strings.ToLower(strings.TrimSpace(login))
	authorFilter = strings.TrimSpace(authorFilter)
	if authorFilter == "" {
		return false
	}
	for _, entry := range strings.Split(authorFilter, ",") {
		if login == strings.ToLower(strings.TrimSpace(entry)) {
			return true
		}
	}
	return false
}

func markdownForComments(repo string, prNumber int, comments []reviewComment) string {
	var b strings.Builder
	b.WriteString("# GitHub Copilot Review Comments\n\n")
	b.WriteString(fmt.Sprintf("- Repo: `%s`\n", repo))
	b.WriteString(fmt.Sprintf("- PR: `%d`\n", prNumber))
	b.WriteString(fmt.Sprintf("- Exported: `%s`\n\n", time.Now().UTC().Format(time.RFC3339)))

	if len(comments) == 0 {
		b.WriteString("No matching review comments found.\n")
		return b.String()
	}

	for i, c := range comments {
		b.WriteString(fmt.Sprintf("## %d. %s\n\n", i+1, c.CreatedAt.UTC().Format(time.RFC3339)))
		b.WriteString(fmt.Sprintf("- Author: `%s`\n", c.User.Login))
		if c.Path != "" {
			b.WriteString(fmt.Sprintf("- File: `%s`\n", c.Path))
		}
		if c.Line != nil {
			b.WriteString(fmt.Sprintf("- Line: `%d`\n", *c.Line))
		} else if c.Position != nil {
			b.WriteString(fmt.Sprintf("- Position: `%d`\n", *c.Position))
		}
		if c.Side != "" {
			b.WriteString(fmt.Sprintf("- Side: `%s`\n", c.Side))
		}
		if c.CommitID != "" {
			b.WriteString(fmt.Sprintf("- Commit: `%s`\n", c.CommitID))
		}
		if c.HTMLURL != "" {
			b.WriteString(fmt.Sprintf("- URL: `%s`\n", c.HTMLURL))
		}
		b.WriteString("\n")
		b.WriteString("```markdown\n")
		b.WriteString(strings.TrimSpace(c.Body))
		b.WriteString("\n```\n\n")
	}

	return b.String()
}

func outputPath(owner, repo string, prNumber int, outDir string) (string, error) {
	base := fmt.Sprintf("%s_%s_pr%d.md", owner, repo, prNumber)
	if outDir == "" {
		return base, nil
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(outDir, base), nil
}

func main() {
	var (
		repoFlag   = flag.String("repo", "", "Repository in owner/repo format (required)")
		prFlag     = flag.Int("pr", 0, "Pull request number (required)")
		authorFlag = flag.String("author", "Copilot", "Comma-separated author logins to include")
		outDirFlag = flag.String("out", "", "Output directory (optional)")
	)
	flag.Parse()

	if *repoFlag == "" || *prFlag == 0 {
		fmt.Fprintln(os.Stderr, "missing required flags: --repo and --pr")
		flag.Usage()
		os.Exit(2)
	}

	owner, repo, err := parseRepo(*repoFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	client, err := newGitHubClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()

	all, err := client.listReviewComments(ctx, owner, repo, *prFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	spew.Dump(all)

	var filtered []reviewComment
	for _, c := range all {
		if c.Outdated {
			continue
		}
		if matchesAuthor(c.User.Login, *authorFlag) {
			filtered = append(filtered, c)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	md := markdownForComments(*repoFlag, *prFlag, filtered)
	outPath, err := outputPath(owner, repo, *prFlag, strings.TrimSpace(*outDirFlag))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := os.WriteFile(outPath, []byte(md), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Wrote %d comments to %s\n", len(filtered), outPath)
}
