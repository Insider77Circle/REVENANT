package ingest

// GitHubSource fetches a repository archive at a pinned commit. The commit must
// be a full SHA so a source can never drift under the registry. The download
// host is allowlisted, redirects cannot leave that host, the archive is capped,
// and tar entries are rejected if they could escape the extraction root.

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultCodeloadBase = "https://codeload.github.com"
	MaxDownloadBytes    = 64 << 20
)

// AllowedDownloadHosts is the allowlist for archive downloads. Tests add their
// local server host explicitly; production ships with codeload only.
var AllowedDownloadHosts = map[string]bool{
	"codeload.github.com": true,
}

var (
	repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	shaPattern  = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

type GitHubSource struct {
	Name    string
	Repo    string
	Commit  string
	BaseURL string
	Client  *http.Client
}

func (g GitHubSource) ID() string { return g.Name }

func (g GitHubSource) Fetch(ctx context.Context, limits Limits) (Result, error) {
	repo := strings.TrimSpace(g.Repo)
	commit := strings.ToLower(strings.TrimSpace(g.Commit))
	if !repoPattern.MatchString(repo) {
		return Result{}, errors.New("repo must be owner/name")
	}
	if !shaPattern.MatchString(commit) {
		return Result{}, errors.New("commit must be a full 40-character sha")
	}

	base := strings.TrimRight(strings.TrimSpace(g.BaseURL), "/")
	if base == "" {
		base = DefaultCodeloadBase
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Hostname() == "" {
		return Result{}, errors.New("invalid codeload base url")
	}
	if !AllowedDownloadHosts[parsed.Hostname()] {
		return Result{}, fmt.Errorf("download host %q is not allowlisted", parsed.Hostname())
	}

	client := g.Client
	if client == nil {
		client = &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return errors.New("too many redirects")
				}
				if req.URL.Hostname() != parsed.Hostname() {
					return errors.New("cross-host redirect refused")
				}
				return nil
			},
		}
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/%s/tar.gz/%s", base, repo, commit), nil)
	if err != nil {
		return Result{}, err
	}
	request.Header.Set("User-Agent", "artex-loopc/1")

	response, err := client.Do(request)
	if err != nil {
		return Result{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("codeload returned %d", response.StatusCode)
	}
	if response.ContentLength > MaxDownloadBytes {
		return Result{}, errors.New("archive exceeds the download cap")
	}

	gzipReader, err := gzip.NewReader(io.LimitReader(response.Body, MaxDownloadBytes))
	if err != nil {
		return Result{}, err
	}
	defer gzipReader.Close()

	result := Result{Source: g.Name, Kind: "github", Repo: repo, Commit: commit}
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, err
		}

		// GitHub archives wrap everything in a single repo-sha/ directory.
		name := header.Name
		slash := strings.Index(name, "/")
		if slash < 0 {
			continue
		}
		name = name[slash+1:]
		if name == "" {
			continue
		}
		if unsafePath(name) {
			return Result{}, fmt.Errorf("unsafe archive path %q", header.Name)
		}
		if header.Typeflag != tar.TypeReg {
			result.Skipped = append(result.Skipped, name+" (not a regular file)")
			continue
		}
		if skipPath(name) {
			result.Skipped = append(result.Skipped, name+" (ignored path)")
			continue
		}
		if len(result.Artifacts) >= limits.MaxFiles || result.Bytes+header.Size > limits.MaxBytes {
			break
		}
		if header.Size > limits.MaxFileBytes {
			result.Skipped = append(result.Skipped, name+" (size)")
			continue
		}
		data, err := io.ReadAll(io.LimitReader(reader, limits.MaxFileBytes+1))
		if err != nil {
			return Result{}, err
		}
		if int64(len(data)) > limits.MaxFileBytes {
			result.Skipped = append(result.Skipped, name+" (size)")
			continue
		}
		artifact, skip := BuildArtifact(name, data)
		if skip != "" {
			result.Skipped = append(result.Skipped, name+" ("+skip+")")
			continue
		}
		result.Artifacts = append(result.Artifacts, artifact)
		result.Bytes += int64(len(data))
	}

	Finalize(&result)
	result.License = LicenseFromArtifacts(result.Artifacts)
	return result, nil
}

func unsafePath(name string) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, ":") {
		return true
	}
	for _, segment := range strings.Split(name, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return true
		}
	}
	return false
}

func skipPath(name string) bool {
	segments := strings.Split(name, "/")
	for _, segment := range segments[:len(segments)-1] {
		if skipDirs[segment] || strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
}
