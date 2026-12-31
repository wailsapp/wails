package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"updater/generator/idlreader"
)

// NuGet is the source of truth for SDK versions: the release-notes pages
// have moved before (microsoft-edge/webview2/release-notes/index.md stopped
// listing versions when it was split into runtime/ and sdk/ pages), the
// package index has not.
const (
	nugetIndexURL   = "https://api.nuget.org/v3-flatcontainer/microsoft.web.webview2/index.json"
	nugetPackageURL = "https://www.nuget.org/api/v2/package/Microsoft.Web.WebView2/%s"
)

var httpClient = &http.Client{Timeout: 5 * time.Minute}

func downloadBytes(url string) ([]byte, error) {
	response, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("download %s: HTTP %s", url, response.Status)
	}
	return io.ReadAll(response.Body)
}

// LatestStableVersion returns the highest stable (non-prerelease) SDK
// version published on NuGet.
func LatestStableVersion() (string, error) {
	data, err := downloadBytes(nugetIndexURL)
	if err != nil {
		return "", err
	}
	return latestStable(data)
}

func latestStable(index []byte) (string, error) {
	var listing struct {
		Versions []string `json:"versions"`
	}
	if err := json.Unmarshal(index, &listing); err != nil {
		return "", fmt.Errorf("NuGet index: %w", err)
	}
	best := ""
	for _, v := range listing.Versions {
		if strings.Contains(v, "-") || len(strings.Split(v, ".")) != 4 {
			continue // prerelease, or not a full SDK version
		}
		if best == "" {
			best = v
			continue
		}
		if c, err := CompareBrowserVersions(v, best); err == nil && c == 1 {
			best = v
		}
	}
	if best == "" {
		return "", fmt.Errorf("NuGet index lists no stable versions")
	}
	return best, nil
}

// DownloadIDL returns WebView2.idl for the SDK version, from the local cache
// (WebView2.<version>.idl) or the NuGet package, which it then caches.
func DownloadIDL(version string) ([]byte, error) {
	cache := "WebView2." + version + ".idl"
	if data, err := os.ReadFile(cache); err == nil {
		if _, err := idlreader.Parse(data); err == nil {
			return data, nil
		}
		fmt.Println("Cached", cache, "does not parse; downloading it again")
	}
	url := fmt.Sprintf(nugetPackageURL, version)
	fmt.Println("Downloading", url)
	data, err := downloadBytes(url)
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("SDK %s package: %w", version, err)
	}
	var idl []byte
	for _, file := range zr.File {
		if file.Name != "WebView2.idl" {
			continue
		}
		r, err := file.Open()
		if err != nil {
			return nil, err
		}
		idl, err = io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
	}
	if len(idl) == 0 {
		return nil, fmt.Errorf("SDK %s package has no WebView2.idl", version)
	}
	// Cache only an IDL that parses, and never a partial file.
	if _, err := idlreader.Parse(idl); err != nil {
		return nil, fmt.Errorf("SDK %s IDL: %w", version, err)
	}
	tmp := cache + ".tmp"
	if err := os.WriteFile(tmp, idl, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, cache); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	return idl, nil
}

// CompareBrowserVersions will compare the 2 given versions and return:
//
//	-1 = v1 < v2
//	 0 = v1 == v2
//	 1 = v1 > v2
func CompareBrowserVersions(v1 string, v2 string) (int, error) {
	v, err := parseVersion(v1)
	if err != nil {
		return 0, fmt.Errorf("v1 invalid: %w", err)
	}

	w, err := parseVersion(v2)
	if err != nil {
		return 0, fmt.Errorf("v2 invalid: %w", err)
	}

	return v.compare(w), nil
}

type version struct {
	major int
	minor int
	patch int
	build int

	channel string
}

func (v version) String() string {
	vv := fmt.Sprintf("%d.%d.%d.%d", v.major, v.minor, v.patch, v.build)
	if v.channel != "" {
		vv += " " + v.channel
	}

	return vv
}

func (v version) compare(o version) int {
	if c := compareInt(v.major, o.major); c != 0 {
		return c
	}
	if c := compareInt(v.minor, o.minor); c != 0 {
		return c
	}
	if c := compareInt(v.patch, o.patch); c != 0 {
		return c
	}
	return compareInt(v.build, o.build)
}

func parseVersion(v string) (version, error) {
	var p version

	// Split away channel information...
	if i := strings.Index(v, " "); i > 0 {
		p.channel = v[i+1:]
		v = v[:i]
	}

	vv := strings.Split(v, ".")
	if len(vv) > 4 {
		return p, fmt.Errorf("too many version parts")
	}

	var err error
	vv, p.major, err = parseInt(vv)
	if err != nil {
		return p, fmt.Errorf("bad major version: %w", err)
	}

	vv, p.minor, err = parseInt(vv)
	if err != nil {
		return p, fmt.Errorf("bad minor version: %w", err)
	}

	vv, p.patch, err = parseInt(vv)
	if err != nil {
		return p, fmt.Errorf("bad patch version: %w", err)
	}

	_, p.build, err = parseInt(vv)
	if err != nil {
		return p, fmt.Errorf("bad build version: %w", err)
	}

	return p, nil
}

func parseInt(v []string) ([]string, int, error) {
	if len(v) == 0 {
		return nil, 0, nil
	}

	p, err := strconv.ParseInt(v[0], 10, 32)
	if err != nil {
		return nil, 0, err
	}
	return v[1:], int(p), nil
}

func compareInt(v1, v2 int) int {
	if v1 == v2 {
		return 0
	}
	if v1 < v2 {
		return -1
	} else {
		return +1
	}
}
