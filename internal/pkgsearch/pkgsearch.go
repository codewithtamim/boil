package pkgsearch

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const proxyURL = "https://proxy.golang.org"
const searchURL = "https://pkg.go.dev/search"
const httpTimeout = 15 * time.Second

// SearchResult represents a package found from search.
type SearchResult struct {
	ModulePath  string
	Description string
	ImportedBy  string
}

// Search queries pkg.go.dev for Go packages matching the given term.
// Returns a list of packages (module path, description, imported-by count).
func Search(query string) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	u := fmt.Sprintf("%s?q=%s&m=package&limit=25", searchURL, url.QueryEscape(query))
	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(u)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	html := string(body)

	return parseSearchResults(html)
}

// parseSearchResults extracts package results from pkg.go.dev search HTML.
// pkg.go.dev uses links like href="/github.com/owner/repo" for package pages.
func parseSearchResults(html string) ([]SearchResult, error) {
	// Match href="/module/path" - main package links (no ?tab=)
	// e.g. href="/github.com/google/uuid" but not href="/github.com/google/uuid?tab=importedby"
	re := regexp.MustCompile(`href="/([a-zA-Z0-9][a-zA-Z0-9.-]+\.[a-zA-Z0-9.-]+/[a-zA-Z0-9./-]*)"(?:[^>]*)>`)
	matches := re.FindAllStringSubmatch(html, -1)

	seen := make(map[string]bool)
	var results []SearchResult

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		path := m[1]
		// Exclude tab links
		if strings.Contains(path, "?") {
			path = strings.Split(path, "?")[0]
		}
		// Must have domain (contains .) and path (contains /)
		if !strings.Contains(path, ".") || !strings.Contains(path, "/") {
			continue
		}
		// Skip stdlib and non-package paths
		if strings.HasPrefix(path, "std") || strings.HasPrefix(path, "C") ||
			strings.HasPrefix(path, "search") || strings.HasPrefix(path, "static") {
			continue
		}
		if seen[path] {
			continue
		}
		seen[path] = true
		results = append(results, SearchResult{ModulePath: path})
	}

	return results, nil
}

// ValidateModule checks if a module exists via proxy.golang.org.
func ValidateModule(modulePath string) (string, error) {
	path := strings.TrimSpace(modulePath)
	if path == "" {
		return "", fmt.Errorf("module path cannot be empty")
	}
	if !strings.Contains(path, ".") && !strings.HasPrefix(path, "github.com/") {
		return "", fmt.Errorf("invalid module path format")
	}

	escaped := url.PathEscape(path)
	u := fmt.Sprintf("%s/%s/@v/list", proxyURL, escaped)

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(u)
	if err != nil {
		return "", fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("module not found: %s", path)
	}

	scanner := bufio.NewScanner(resp.Body)
	var latest string
	for scanner.Scan() {
		v := strings.TrimSpace(scanner.Text())
		if v != "" {
			latest = v
		}
	}
	if latest == "" {
		return "", fmt.Errorf("no versions found for %s", path)
	}
	return latest, nil
}

// ModuleInfo from proxy.golang.org
type moduleInfo struct {
	Version string `json:"Version"`
	Time   string `json:"Time"`
}

// GetLatestVersion fetches the latest version of a module.
func GetLatestVersion(modulePath string) (string, error) {
	path := strings.TrimSpace(modulePath)
	escaped := url.PathEscape(path)
	u := fmt.Sprintf("%s/%s/@latest", proxyURL, escaped)

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ValidateModule(modulePath)
	}

	var info moduleInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return "", err
	}
	return info.Version, nil
}
