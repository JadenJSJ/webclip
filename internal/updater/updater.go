// Package updater checks and applies checksum-verified WebClip releases.
package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

const maxReleaseAssetBytes = 256 << 20

var ErrDevelopmentBuild = errors.New("self-update is unavailable for development builds")

type Result struct {
	Current    string
	Latest     string
	ReleaseURL string
	Executable string
	Available  bool
	Updated    bool
}

type Client struct {
	owner      string
	repository string
	apiBaseURL string
	http       *http.Client
	executable func() (string, error)
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	HTMLURL string        `json:"html_url"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	APIURL             string `json:"url"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func (a githubAsset) downloadURL() string {
	if a.APIURL != "" {
		return a.APIURL
	}
	return a.BrowserDownloadURL
}

func New(repository string) (*Client, error) {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return nil, errors.New("update repository must use owner/repository format")
	}
	return &Client{
		owner:      parts[0],
		repository: parts[1],
		apiBaseURL: "https://api.github.com",
		http:       &http.Client{Timeout: 5 * time.Minute},
		executable: os.Executable,
	}, nil
}

func (c *Client) Check(ctx context.Context, current string) (Result, error) {
	result, _, _, _, err := c.check(ctx, current)
	return result, err
}

func (c *Client) Apply(ctx context.Context, current string) (Result, error) {
	result, _, archive, checksums, err := c.check(ctx, current)
	if err != nil || !result.Available {
		return result, err
	}
	checksumsData, err := c.download(ctx, checksums)
	if err != nil {
		return result, fmt.Errorf("download checksums: %w", err)
	}
	wantHash, err := checksumFor(checksumsData, archive.Name)
	if err != nil {
		return result, err
	}
	archiveData, err := c.download(ctx, archive)
	if err != nil {
		return result, fmt.Errorf("download release archive: %w", err)
	}
	gotHash := sha256.Sum256(archiveData)
	if !bytes.Equal(gotHash[:], wantHash) {
		return result, errors.New("release archive checksum mismatch")
	}
	binary, err := extractBinary(archive.Name, archiveData)
	if err != nil {
		return result, err
	}
	executable, err := c.executable()
	if err != nil {
		return result, fmt.Errorf("locate executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return result, fmt.Errorf("resolve executable: %w", err)
	}
	if err := replaceExecutable(executable, binary); err != nil {
		return result, fmt.Errorf("replace executable: %w", err)
	}
	result.Executable = executable
	result.Updated = true
	return result, nil
}

func (c *Client) check(ctx context.Context, current string) (Result, githubRelease, githubAsset, githubAsset, error) {
	currentVersion, err := parseVersion(current)
	if err != nil {
		return Result{Current: current}, githubRelease{}, githubAsset{}, githubAsset{}, err
	}
	release, err := c.latest(ctx)
	if err != nil {
		return Result{Current: currentVersion.String()}, githubRelease{}, githubAsset{}, githubAsset{}, err
	}
	latestVersion, err := semver.NewVersion(strings.TrimPrefix(release.TagName, "v"))
	if err != nil {
		return Result{Current: currentVersion.String()}, githubRelease{}, githubAsset{}, githubAsset{}, fmt.Errorf("parse latest release version: %w", err)
	}
	result := Result{
		Current:    currentVersion.String(),
		Latest:     latestVersion.String(),
		ReleaseURL: release.HTMLURL,
		Available:  latestVersion.GreaterThan(currentVersion),
	}
	if !result.Available {
		return result, release, githubAsset{}, githubAsset{}, nil
	}
	archiveName := archiveName(runtime.GOOS, runtime.GOARCH)
	archive, ok := findAsset(release.Assets, archiveName)
	if !ok {
		return result, release, githubAsset{}, githubAsset{}, fmt.Errorf("release does not contain %s", archiveName)
	}
	checksums, ok := findAsset(release.Assets, "checksums.txt")
	if !ok {
		return result, release, githubAsset{}, githubAsset{}, errors.New("release does not contain checksums.txt")
	}
	return result, release, archive, checksums, nil
}

func (c *Client) latest(ctx context.Context) (githubRelease, error) {
	endpoint := strings.TrimSuffix(c.apiBaseURL, "/") + "/repos/" + url.PathEscape(c.owner) + "/" + url.PathEscape(c.repository) + "/releases/latest"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return githubRelease{}, err
	}
	c.setHeaders(request, "application/vnd.github+json")
	response, err := c.http.Do(request)
	if err != nil {
		return githubRelease{}, fmt.Errorf("check latest release: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("check latest release: GitHub returned %s", response.Status)
	}
	var release githubRelease
	decoder := json.NewDecoder(io.LimitReader(response.Body, 4<<20))
	if err := decoder.Decode(&release); err != nil {
		return githubRelease{}, fmt.Errorf("decode latest release: %w", err)
	}
	return release, nil
}

func (c *Client) download(ctx context.Context, asset githubAsset) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.downloadURL(), nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(request, "application/octet-stream")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned %s", response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxReleaseAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxReleaseAssetBytes {
		return nil, errors.New("release asset exceeds 256 MiB")
	}
	return data, nil
}

func (c *Client) setHeaders(request *http.Request, accept string) {
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", "webclip-updater")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
}

func findAsset(assets []githubAsset, name string) (githubAsset, bool) {
	for _, asset := range assets {
		if asset.Name == name && asset.downloadURL() != "" {
			return asset, true
		}
	}
	return githubAsset{}, false
}

func archiveName(goos, goarch string) string {
	if goos == "windows" {
		return "webclip_" + goos + "_" + goarch + ".zip"
	}
	return "webclip_" + goos + "_" + goarch + ".tar.gz"
}

func checksumFor(data []byte, filename string) ([]byte, error) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.TrimPrefix(fields[1], "*") != filename {
			continue
		}
		digest, err := hex.DecodeString(fields[0])
		if err != nil || len(digest) != sha256.Size {
			return nil, fmt.Errorf("invalid checksum for %s", filename)
		}
		return digest, nil
	}
	return nil, fmt.Errorf("checksums.txt does not contain %s", filename)
}

func extractBinary(archiveName string, data []byte) ([]byte, error) {
	wantName := "webclip"
	if strings.HasSuffix(archiveName, ".zip") {
		wantName += ".exe"
		reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("open release zip: %w", err)
		}
		for _, file := range reader.File {
			if path.Base(file.Name) != wantName || file.FileInfo().IsDir() {
				continue
			}
			opened, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer opened.Close()
			return readBinary(opened)
		}
		return nil, fmt.Errorf("release archive does not contain %s", wantName)
	}
	gzipReader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open release tarball: %w", err)
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read release tarball: %w", err)
		}
		if header.Typeflag == tar.TypeReg && path.Base(header.Name) == wantName {
			return readBinary(tarReader)
		}
	}
	return nil, fmt.Errorf("release archive does not contain %s", wantName)
}

func readBinary(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxReleaseAssetBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxReleaseAssetBytes {
		return nil, errors.New("release binary exceeds 256 MiB")
	}
	return data, nil
}

func replaceExecutable(executable string, data []byte) error {
	info, err := os.Stat(executable)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(executable), ".webclip-update-*")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(info.Mode().Perm()); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	backup := executable + ".old"
	if err := os.Remove(backup); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove previous backup: %w", err)
	}
	if err := os.Rename(executable, backup); err != nil {
		return err
	}
	if err := os.Rename(temporaryName, executable); err != nil {
		_ = os.Rename(backup, executable)
		return err
	}
	// Windows can keep the renamed executable locked until this process exits.
	// A leftover .old file is removed by the next update.
	_ = os.Remove(backup)
	return nil
}

func parseVersion(value string) (*semver.Version, error) {
	if value == "" || value == "dev" || value == "unknown" {
		return nil, ErrDevelopmentBuild
	}
	version, err := semver.NewVersion(strings.TrimPrefix(value, "v"))
	if err != nil {
		return nil, fmt.Errorf("invalid build version %q: %w", value, err)
	}
	return version, nil
}
