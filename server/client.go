package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type Club struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type CampfireLiveEvent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Event struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	Address           string            `json:"address"`
	CoverPhotoURL     string            `json:"cover_photo_url"`
	Details           string            `json:"details"`
	URL               string            `json:"url"`
	Time              time.Time         `json:"time"`
	EndTime           time.Time         `json:"end_time"`
	Club              Club              `json:"club"`
	CampfireLiveEvent CampfireLiveEvent `json:"campfire_live_event"`
	Accepted          int               `json:"accepted"`
	CheckedIn         int               `json:"checked_in"`
}

func (c *Client) UpcomingClubEvents(ctx context.Context, clubID, timezone string) ([]Event, error) {
	endpoint, err := url.Parse(fmt.Sprintf("%s/api/clubs/%s/events", c.baseURL, url.PathEscape(clubID)))
	if err != nil {
		return nil, fmt.Errorf("failed to build API URL: %w", err)
	}

	query := endpoint.Query()
	query.Set("upcoming", "true")
	if timezone != "" {
		query.Set("timezone", timezone)
	}
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch events: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotFound {
		return []Event{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var events []Event
	if err = json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("failed to decode events: %w", err)
	}

	return events, nil
}
