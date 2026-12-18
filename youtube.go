package main

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var youtubeVideoID = regexp.MustCompile("^[A-Za-z0-9_-]{11}$")

func youtubeLink(raw string) (string, error) {
	invalid := errors.New("paste a YouTube video, Shorts, or youtu.be link")
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Port() != "" {
		return "", invalid
	}
	var id string
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be":
		if len(parts) == 1 {
			id = parts[0]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		if u.Path == "/watch" {
			id = u.Query().Get("v")
		}
		if len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "live") {
			id = parts[1]
		}
	}
	if !youtubeVideoID.MatchString(id) {
		return "", invalid
	}
	return "https://www.youtube.com/watch?v=" + id, nil
}
