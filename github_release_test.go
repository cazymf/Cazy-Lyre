package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type updateRoundTripper func(*http.Request) (*http.Response, error)

func (f updateRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGithubRateLimitFallback(t *testing.T) {
	const repo = "cazymf/Cazy-Lyre"
	const browser = "https://github.com/" + repo + "/releases/"
	const api = "https://api.github.com/repos/" + repo + "/releases?per_page=40"
	const asset = browser + "download/v3.17.1/Cazy_Lyre_Windows.zip"
	hash := strings.Repeat("a", 64)
	for _, tt := range []struct {
		status   int
		location string
		hash     string
		failure  bool
	}{
		{403, browser + "tag/v3.17.1", hash, false},
		{429, "/" + repo + "/releases/tag/v3.17.1", hash, false},
		{403, "https://example.com/" + repo + "/releases/tag/v3.17.1", hash, true},
		{403, "https://github.com/" + repo + "2/releases/tag/v3.17.1", hash, true},
		{403, browser + "tag/v3.17.1-beta", hash, true},
		{403, browser + "tag/v3.17.1", "invalid", true},
	} {
		client := &http.Client{Transport: updateRoundTripper(func(r *http.Request) (*http.Response, error) {
			response := &http.Response{Request: r, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}
			switch r.URL.String() {
			case api:
				response.StatusCode = tt.status
			case browser + "latest":
				response.StatusCode = http.StatusFound
				response.Header.Set("Location", tt.location)
			case asset + ".sha256":
				response.StatusCode = http.StatusOK
				response.Body = io.NopCloser(strings.NewReader(tt.hash + "  Cazy_Lyre_Windows.zip\n"))
			default:
				return nil, fmt.Errorf("unexpected request to %s", r.URL)
			}
			return response, nil
		})}
		manifest, err := fetchLatestGithubLyre(client, repo)
		if tt.failure {
			if err == nil || manifest.Version != "" {
				t.Fatalf("accepted invalid release or checksum: %+v", tt)
			}
		} else if err != nil || manifest.Version != "3.17.1" || manifest.URL != asset || manifest.SHA256 != hash {
			t.Fatalf("HTTP %d fallback: %+v, %v", tt.status, manifest, err)
		}
	}
}

func TestGithubRepo(t *testing.T) {
	for _, x := range []string{"cazymf/Cazy-Lyre", "owner/repo-2"} {
		if e := validGithubRepo(x); e != nil {
			t.Fatal(e)
		}
	}
	for _, x := range []string{"https://github.com/cazymf/Cazy-Lyre", "../evil", "owner/../private", "user/repo?x=1", "owner"} {
		if e := validGithubRepo(x); e == nil {
			t.Fatalf("accepted %q", x)
		}
	}
}
func TestSelectGithubLatest(t *testing.T) {
	url := "https://github.com/cazymf/Cazy-Lyre/releases/download/v3.10.0/Cazy_Lyre_Windows.zip"
	rs := []githubRelease{{Tag: "v3.8.0", Assets: []githubAsset{{Name: "Cazy_Lyre_Windows.zip", URL: strings.ReplaceAll(url, "v3.10.0", "v3.8.0"), Digest: "sha256:" + strings.Repeat("a", 64)}}}, {Tag: "v3.10.0", Assets: []githubAsset{{Name: "Cazy_Lyre_Windows.zip", URL: url, Digest: "sha256:" + strings.Repeat("b", 64)}}}, {Tag: "v9.0.0", Prerelease: true, Assets: []githubAsset{{Name: "Cazy_Lyre_Windows.zip", URL: url, Digest: "sha256:" + strings.Repeat("c", 64)}}}}
	m, _, e := chooseGithubLyre(rs)
	if e != nil || m.Version != "3.10.0" || m.SHA256 != strings.Repeat("b", 64) {
		t.Fatalf("got %#v %v", m, e)
	}
}
func TestGithubRejectOtherDomains(t *testing.T) {
	for _, u := range []string{"http://github.com/a", "https://github.com.evil.test/file", "https://evil.example/file", "file:///tmp/a.zip"} {
		if requireGithubDownloadURL(u) == nil {
			t.Fatalf("accepted %s", u)
		}
	}
}
