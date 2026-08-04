package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/topi314/campfire-widget/internal/xquery"
)

var allowedThemes = []string{"auto", "light", "dark"}

type widgetView struct {
	Style    string
	Theme    string
	ClubID   string
	ClubName string
	Events   []eventView
	Error    string
	Empty    bool
}

type eventView struct {
	Name              string
	URL               string
	Address           string
	Time              time.Time
	TimeISO           string
	Accepted          int
	CampfireLiveEvent string
	CoverPhotoURL     string
}

func (s *Server) Widget(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	clubID := strings.TrimSpace(query.Get("club"))
	style := xquery.ParseString(query, "style", "default")
	theme := strings.ToLower(xquery.ParseString(query, "theme", "auto"))
	timezone := xquery.ParseString(query, "timezone", "UTC")
	limit := xquery.ParseInt(query, "limit", 10)

	view := widgetView{
		Style:  style,
		Theme:  theme,
		ClubID: clubID,
	}

	if clubID == "" {
		view.Error = "Missing required query parameter: club"
		s.renderWidget(w, view, http.StatusBadRequest)
		return
	}

	if !slices.Contains(s.Styles, style) {
		view.Error = fmt.Sprintf("Unknown style %q. Available: %s", style, strings.Join(s.Styles, ", "))
		view.Style = "default"
		s.renderWidget(w, view, http.StatusBadRequest)
		return
	}

	if !slices.Contains(allowedThemes, theme) {
		view.Error = fmt.Sprintf("Unknown theme %q. Available: %s", theme, strings.Join(allowedThemes, ", "))
		view.Theme = "auto"
		s.renderWidget(w, view, http.StatusBadRequest)
		return
	}

	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}

	events, err := s.Client.UpcomingClubEvents(ctx, clubID, timezone)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch upcoming events",
			slog.String("club_id", clubID),
			slog.Any("err", err),
		)
		view.Error = "Failed to load upcoming events. Please try again later."
		s.renderWidget(w, view, http.StatusBadGateway)
		return
	}

	if len(events) > limit {
		events = events[:limit]
	}

	for _, event := range events {
		if view.ClubName == "" && event.Club.Name != "" {
			view.ClubName = event.Club.Name
		}
		cover := strings.TrimSpace(event.CoverPhotoURL)
		if cover == "" {
			cover = strings.TrimSpace(event.Club.AvatarURL)
		}
		view.Events = append(view.Events, eventView{
			Name:              event.Name,
			URL:               event.URL,
			Address:           event.Address,
			Time:              event.Time,
			TimeISO:           event.Time.UTC().Format(time.RFC3339),
			Accepted:          event.Accepted,
			CampfireLiveEvent: event.CampfireLiveEvent.Name,
			CoverPhotoURL:     cover,
		})
	}

	view.Empty = len(view.Events) == 0
	s.renderWidget(w, view, http.StatusOK)
}

func (s *Server) renderWidget(w http.ResponseWriter, view widgetView, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := s.Templates().ExecuteTemplate(w, "widget.gohtml", view); err != nil {
		slog.Error("Failed to render widget template", slog.Any("err", err))
	}
}
