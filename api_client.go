package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	neturl "net/url"
	"strings"
	"time"
)

// APIClient wraps HTTP access to the Freedom Forum frontpages API.
type APIClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAPIClient constructs an APIClient with a normalised base URL (no trailing slash).
func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Newspaper is the minimal structure returned by GET /api/newspapers.
type Newspaper struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewspaperDatesResponse is returned by GET /api/newspapers/{id}/dates.
type NewspaperDatesResponse struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Dates []string `json:"dates"`
}

// frontpageMetadataResponse is returned by GET /api/newspapers/{id}/{date}.
type frontpageMetadataResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Date     string `json:"date"`
	ImageURL string `json:"image_url"`
}

// Frontpage is the structure served by our screensaver API.
// ImageURL is absolute so the browser can load it directly.
type Frontpage struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Date     string `json:"date"`
	ImageURL string `json:"image_url"`
}

// GetNewspapers fetches the list of newspapers from the backend API.
func (c *APIClient) GetNewspapers(ctx context.Context) ([]Newspaper, error) {
	endpoint := c.baseURL + "/api/newspapers"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for %s: %w", endpoint, err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s from %s", resp.Status, endpoint)
	}

	var newspapers []Newspaper
	if err := json.NewDecoder(resp.Body).Decode(&newspapers); err != nil {
		return nil, fmt.Errorf("decoding response from %s: %w", endpoint, err)
	}

	return newspapers, nil
}

// GetDatesForNewspaper fetches cached dates for a newspaper.
func (c *APIClient) GetDatesForNewspaper(ctx context.Context, id string) (*NewspaperDatesResponse, error) {
	escapedID := neturl.PathEscape(id)
	endpoint := fmt.Sprintf("%s/api/newspapers/%s/dates", c.baseURL, escapedID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for %s: %w", endpoint, err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s from %s", resp.Status, endpoint)
	}

	var result NewspaperDatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response from %s: %w", endpoint, err)
	}
	return &result, nil
}

// GetFrontpageForDate fetches metadata for a specific date.
func (c *APIClient) GetFrontpageForDate(ctx context.Context, id, date string) (*frontpageMetadataResponse, error) {
	escapedID := neturl.PathEscape(id)
	escapedDate := neturl.PathEscape(date)
	endpoint := fmt.Sprintf("%s/api/newspapers/%s/%s", c.baseURL, escapedID, escapedDate)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for %s: %w", endpoint, err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s from %s", resp.Status, endpoint)
	}

	var meta frontpageMetadataResponse
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, fmt.Errorf("decoding response from %s: %w", endpoint, err)
	}
	return &meta, nil
}

// LoadLatestFrontpages walks all newspapers, finds the latest cached date for each
// (lexicographically max "YYYY-MM-DD"), fetches metadata, and returns the list.
// Errors for individual newspapers are logged and skipped.
func LoadLatestFrontpages(ctx context.Context, client *APIClient) ([]Frontpage, error) {
	newspapers, err := client.GetNewspapers(ctx)
	if err != nil {
		return nil, err
	}

	var frontpages []Frontpage

	for _, np := range newspapers {
		datesResp, err := client.GetDatesForNewspaper(ctx, np.ID)
		if err != nil {
			log.Printf("error getting dates for newspaper %q: %v", np.ID, err)
			continue
		}

		if len(datesResp.Dates) == 0 {
			log.Printf("no cached dates for newspaper %q; skipping", np.ID)
			continue
		}

		latest := latestDate(datesResp.Dates)
		if latest == "" {
			log.Printf("could not determine latest date for newspaper %q; skipping", np.ID)
			continue
		}

		meta, err := client.GetFrontpageForDate(ctx, np.ID, latest)
		if err != nil {
			log.Printf("error getting frontpage metadata for newspaper %q, date %q: %v", np.ID, latest, err)
			continue
		}

		absoluteURL, err := makeAbsoluteURL(client.baseURL, meta.ImageURL)
		if err != nil {
			log.Printf("error building absolute image URL for newspaper %q, date %q: %v", np.ID, latest, err)
			continue
		}

		frontpages = append(frontpages, Frontpage{
			ID:       meta.ID,
			Name:     meta.Name,
			Date:     meta.Date,
			ImageURL: absoluteURL,
		})
	}

	return frontpages, nil
}

// latestDate returns the lexicographically largest date string from a slice.
// With dates formatted as YYYY-MM-DD this corresponds to the latest date.
func latestDate(dates []string) string {
	if len(dates) == 0 {
		return ""
	}
	latest := dates[0]
	for _, d := range dates[1:] {
		if d > latest {
			latest = d
		}
	}
	return latest
}

// makeAbsoluteURL joins the API base URL with the relative image URL from the
// backend so the browser can resolve it directly.
func makeAbsoluteURL(baseURL, imagePath string) (string, error) {
	if imagePath == "" {
		return "", fmt.Errorf("empty image path")
	}

	base, err := neturl.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parsing base URL %q: %w", baseURL, err)
	}
	rel, err := neturl.Parse(imagePath)
	if err != nil {
		return "", fmt.Errorf("parsing image path %q: %w", imagePath, err)
	}

	return base.ResolveReference(rel).String(), nil
}


