package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// LatestReleaseURL is GitHub's API for the newest release, excluding pre-releases.
const LatestReleaseURL = "https://api.github.com/repos/glidingnz/igc-sync/releases/latest"

// FetchLatestVersion returns the tag of the latest release, e.g. "v1.2.3".
func FetchLatestVersion(url string, client *http.Client) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("fetching latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("latest release returned status %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("decoding latest release: %w", err)
	}
	return release.TagName, nil
}
