package updatecheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"TcNo-Acc-Switcher/internal/api"
	"TcNo-Acc-Switcher/internal/appclient"
)

var errInvalidVersionResponse = errors.New("updatecheck: server returned an invalid version response")

const (
	failStateFile    = "TcNo-Acc-Switcher.lastUpdateCheckFail.json"
	httpTimeout      = 15 * time.Second
	LaunchCheckDelay = 700 * time.Millisecond
)

type failStateJSON struct {
	At string `json:"at"`
}

type LaunchAPICheckResult struct {
	Latest  string
	Message string
	Err     error
}

// ParseVersionClock parses a semver version string (e.g. "4.0.0" or "v4.0.0")
// into a comparable time.Time. MAJOR.MINOR.PATCH maps to year.month.day.
func ParseVersionClock(s string) (time.Time, error) {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", ""), "\n", ""))
	s = strings.TrimPrefix(s, "v")

	var y, m, d int
	if n, _ := fmt.Sscanf(s, "%d.%d.%d", &y, &m, &d); n == 3 {
		return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC), nil
	}
	return time.Time{}, fmt.Errorf("updatecheck: invalid semver format: %q", s)
}

func IsUpToDate(current, latest string) bool {
	cur, errC := ParseVersionClock(current)
	lat, errL := ParseVersionClock(latest)
	if errC != nil || errL != nil {
		return false
	}
	return lat.Equal(cur) || cur.After(lat)
}

func FetchLatestVersion(ctx context.Context, client *http.Client, currentVersion string) (version string, message string, err error) {
	version, message, err = fetchLatestVersion(ctx, client, currentVersion, updateAPIURL(currentVersion))
	if err != nil && isRateLimitError(err) {
		if tag, tagErr := resolveLatestReleaseTag(ctx, client, LatestReleaseURL()); tagErr == nil {
			return tag, tag, nil
		}
	}
	return version, message, err
}

func isRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "HTTP 403") || strings.Contains(msg, "HTTP 429")
}

// resolveLatestReleaseTag resolves the latest release tag by inspecting the
// redirect Location of https://github.com/<owner>/<repo>/releases/latest.
// Unlike api.github.com, this endpoint is not subject to the 60 req/hr
// unauthenticated REST API rate limit on shared IPs / VPNs.
func resolveLatestReleaseTag(ctx context.Context, client *http.Client, latestURL string) (string, error) {
	if appclient.IsOfflineMode() {
		return "", appclient.ErrOfflineMode
	}
	if client == nil {
		client = appclient.Shared
	}
	noRedirectClient := *client
	noRedirectClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, latestURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "TcNo-Acc-Switcher-Updater")

	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if resp.StatusCode < 300 || resp.StatusCode >= 400 || loc == "" {
		return "", fmt.Errorf("updatecheck: latest release redirect returned HTTP %d", resp.StatusCode)
	}
	const marker = "/releases/tag/"
	idx := strings.Index(loc, marker)
	if idx < 0 {
		return "", fmt.Errorf("%w: unexpected redirect location %q", errInvalidVersionResponse, loc)
	}
	tag := loc[idx+len(marker):]
	if cut := strings.IndexAny(tag, "?#/"); cut >= 0 {
		tag = tag[:cut]
	}
	tag = strings.TrimSpace(tag)
	if _, err := ParseVersionClock(tag); err != nil {
		return "", fmt.Errorf("%w: %v", errInvalidVersionResponse, err)
	}
	return tag, nil
}

func fetchLatestVersion(ctx context.Context, client *http.Client, currentVersion, url string) (version string, message string, err error) {
	if appclient.IsOfflineMode() {
		return "", "", appclient.ErrOfflineMode
	}
	if client == nil {
		client = appclient.Shared
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", api.UserAgent(strings.TrimSpace(currentVersion)))
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("updatecheck: HTTP %d", resp.StatusCode)
	}
	var release struct {
		TagName string `json:"tag_name"`
		Name    string `json:"name"`
		Body    string `json:"body"`
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return "", "", fmt.Errorf("%w: invalid GitHub release response: %v", errInvalidVersionResponse, err)
	}
	version = strings.TrimSpace(release.TagName)
	if _, err := ParseVersionClock(version); err != nil {
		return "", "", fmt.Errorf("%w: %v", errInvalidVersionResponse, err)
	}
	message = strings.TrimSpace(release.Body)
	if message == "" {
		message = strings.TrimSpace(release.Name)
	}
	return version, message, nil
}

// FetchLaunchAPICheck queries the fork's latest release for launch update fallback data.
func FetchLaunchAPICheck(ctx context.Context, currentVersion string) LaunchAPICheckResult {
	if appclient.IsOfflineMode() {
		return LaunchAPICheckResult{Err: appclient.ErrOfflineMode}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()

	latest, message, err := FetchLatestVersion(ctx, appclient.Shared, currentVersion)
	return LaunchAPICheckResult{
		Latest:  latest,
		Message: message,
		Err:     err,
	}
}

// HandleLaunchAPICheckResult applies launch fallback UI behaviour to an API
// result that may already have been fetched for launch telemetry.
// Fail toasts are throttled to once per day.
func HandleLaunchAPICheckResult(result LaunchAPICheckResult, exeDir string, currentVersion string, onUpdateAvailable func(message string), onCheckFailed func()) {
	err := result.Err
	if err != nil {
		if appclient.IsConnectivityError(err) || errors.Is(err, errInvalidVersionResponse) {
			return
		}
		if shouldEmitFailToast(exeDir) {
			_ = writeFailTimestamp(exeDir)
			if onCheckFailed != nil {
				onCheckFailed()
			}
		}
		return
	}
	if IsUpToDate(currentVersion, result.Latest) {
		return
	}
	if onUpdateAvailable != nil {
		onUpdateAvailable(result.Message)
	}
}

// RunLaunchAPICheck runs the GitHub release fallback used on launch.
func RunLaunchAPICheck(ctx context.Context, exeDir string, currentVersion string, onUpdateAvailable func(message string), onCheckFailed func()) {
	HandleLaunchAPICheckResult(FetchLaunchAPICheck(ctx, currentVersion), exeDir, currentVersion, onUpdateAvailable, onCheckFailed)
}

// RunManualCheck returns "available", "up-to-date", "offline", or "failed".
func RunManualCheck(ctx context.Context, currentVersion string, onUpdateAvailable func(message string)) string {
	if appclient.IsOfflineMode() {
		return "offline"
	}
	latest, message, err := FetchLatestVersion(ctx, appclient.Shared, currentVersion)
	if err != nil {
		if appclient.IsConnectivityError(err) {
			return "offline"
		}
		return "failed"
	}
	if IsUpToDate(currentVersion, latest) {
		return "up-to-date"
	}
	if onUpdateAvailable != nil {
		onUpdateAvailable(message)
	}
	return "available"
}
