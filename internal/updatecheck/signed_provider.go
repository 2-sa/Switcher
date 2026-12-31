package updatecheck

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"TcNo-Acc-Switcher/internal/appclient"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const directDownloadURLKey = "switcher_direct_download_url"

type signedGitHubProvider struct {
	inner      updater.Provider
	owner      string
	repo       string
	prerelease bool
	sigSuffix  string
	apiBase    string
	webBase    string
	client     *http.Client
}

func NewSignedGitHubProvider(cfg github.Config, sigSuffix string) (updater.Provider, error) {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = appclient.Shared
	} else {
		client := *cfg.HTTPClient
		client.Transport = appclient.OfflineTransport(client.Transport)
		cfg.HTTPClient = &client
	}
	inner, err := github.New(cfg)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(cfg.Repository, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid repository: %s", cfg.Repository)
	}
	return &signedGitHubProvider{
		inner:      inner,
		owner:      parts[0],
		repo:       parts[1],
		prerelease: cfg.Prerelease,
		sigSuffix:  sigSuffix,
		apiBase:    "https://api.github.com",
		webBase:    "https://github.com",
		client:     cfg.HTTPClient,
	}, nil
}

func (p *signedGitHubProvider) httpClient() *http.Client {
	if p.client != nil {
		return p.client
	}
	return appclient.Shared
}

func (p *signedGitHubProvider) Name() string { return p.inner.Name() }

func (p *signedGitHubProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	if appclient.IsOfflineMode() {
		return nil, appclient.ErrOfflineMode
	}
	// Prefer the non-API releases/latest redirect when not tracking prereleases
	// so users on shared IPs / VPNs / Cloudflare WARP do not hit api.github.com's
	// 60 req/hr unauthenticated rate limit.
	if !p.prerelease && p.webBase != "" {
		if rel, ok, err := p.checkViaWebRedirect(ctx, req); ok {
			return rel, err
		}
	}

	r, err := p.inner.Check(ctx, req)
	if err != nil {
		if p.webBase != "" {
			if rel, ok, webErr := p.checkViaWebRedirect(ctx, req); ok && webErr == nil {
				return rel, nil
			}
		}
		return r, err
	}
	if r == nil {
		return nil, nil
	}

	// Fail closed: every release publishes a signature, so a release we
	// cannot fetch one for must not install unverified.
	sig, err := p.fetchSignature(ctx, r.Version, r.Artifact.Filename)
	if err != nil {
		return nil, fmt.Errorf("updater: fetch release signature: %w", err)
	}

	if r.Verification == nil {
		r.Verification = &updater.Verification{}
	}
	r.Verification.SignatureAlgo = "ed25519"
	r.Verification.Signature = sig

	return r, nil
}

func (p *signedGitHubProvider) Download(ctx context.Context, r *updater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	if appclient.IsOfflineMode() {
		return appclient.ErrOfflineMode
	}
	if r != nil && r.Metadata != nil {
		if rawURL, ok := r.Metadata[directDownloadURLKey].(string); ok && strings.TrimSpace(rawURL) != "" {
			return p.downloadDirect(ctx, rawURL, dst, onProgress)
		}
	}
	return p.inner.Download(ctx, r, dst, onProgress)
}

func (p *signedGitHubProvider) checkViaWebRedirect(ctx context.Context, req updater.CheckRequest) (*updater.Release, bool, error) {
	artifactName, ok := updaterReleaseAssets[req.Platform+"/"+req.Arch]
	if !ok || strings.TrimSpace(artifactName) == "" {
		return nil, false, nil
	}
	tag, err := resolveLatestReleaseTag(ctx, p.httpClient(), fmt.Sprintf("%s/%s/%s/releases/latest", strings.TrimRight(p.webBase, "/"), p.owner, p.repo))
	if err != nil {
		return nil, false, err
	}
	version := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	if req.CurrentVersion != "" && IsUpToDate(req.CurrentVersion, version) {
		return nil, true, nil
	}

	downloadURL := fmt.Sprintf("%s/%s/%s/releases/download/%s/%s", strings.TrimRight(p.webBase, "/"), p.owner, p.repo, tag, artifactName)
	sig, err := p.downloadSig(ctx, downloadURL+".sig")
	if err != nil {
		return nil, true, fmt.Errorf("updater: fetch release signature: %w", err)
	}

	return &updater.Release{
		Version: version,
		Name:    tag,
		Artifact: updater.Artifact{
			Filename: artifactName,
			Platform: req.Platform,
			Arch:     req.Arch,
		},
		Verification: &updater.Verification{
			SignatureAlgo: "ed25519",
			Signature:     sig,
		},
		Metadata: map[string]any{
			directDownloadURLKey: downloadURL,
		},
	}, true, nil
}

func (p *signedGitHubProvider) downloadDirect(ctx context.Context, url string, dst io.Writer, onProgress func(written, total int64)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "TcNo-Acc-Switcher-Updater")

	resp, err := p.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download release: %s", resp.Status)
	}

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			nw, writeErr := dst.Write(buf[:n])
			written += int64(nw)
			if writeErr != nil {
				return writeErr
			}
			if nw != n {
				return io.ErrShortWrite
			}
			if onProgress != nil {
				onProgress(written, total)
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

// fetchSignature finds the detached signature for the artifact this platform is
// about to download: "<artifact>.sig", because a suffix pinned to ".exe.sig"
// would match nothing beside a Linux tarball or macOS zip and the fail-closed
// check would then refuse every update there. sigSuffix is the fallback for a
// release whose artifact name is not known here.
func (p *signedGitHubProvider) fetchSignature(ctx context.Context, version, artifactName string) ([]byte, error) {
	tag := "v" + strings.TrimPrefix(strings.TrimSpace(version), "v")
	if p.webBase != "" {
		if want := strings.TrimSpace(artifactName); want != "" {
			directSigURL := fmt.Sprintf("%s/%s/%s/releases/download/%s/%s.sig", strings.TrimRight(p.webBase, "/"), p.owner, p.repo, tag, want)
			if sig, err := p.downloadSig(ctx, directSigURL); err == nil {
				return sig, nil
			}
		}
	}

	url := fmt.Sprintf("%s/repos/%s/%s/releases/tags/%s", p.apiBase, p.owner, p.repo, tag)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "TcNo-Acc-Switcher-Updater")

	resp, err := p.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api: %s", resp.Status)
	}

	var release struct {
		Assets []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}

	if want := strings.TrimSpace(artifactName); want != "" {
		want += ".sig"
		for _, a := range release.Assets {
			if strings.EqualFold(a.Name, want) {
				return p.downloadSig(ctx, a.BrowserDownloadURL)
			}
		}
	}
	if p.sigSuffix != "" {
		for _, a := range release.Assets {
			if strings.HasSuffix(a.Name, p.sigSuffix) {
				return p.downloadSig(ctx, a.BrowserDownloadURL)
			}
		}
	}
	return nil, fmt.Errorf("no signature for %q (and none matching %q) in release", artifactName, p.sigSuffix)
}

func (p *signedGitHubProvider) downloadSig(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TcNo-Acc-Switcher-Updater")

	resp, err := p.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download sig: %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return nil, err
	}

	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(body)))
	if err != nil {
		return nil, fmt.Errorf("decoding signature: %w", err)
	}
	return sig, nil
}
