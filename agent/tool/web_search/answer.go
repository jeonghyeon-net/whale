package web_search

import (
	"encoding/json/v2"
	"net/url"
	"strings"
)

type answer struct {
	text    string
	sources []source
}

type source struct {
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	PublishDate string   `json:"publish_date"`
	Excerpts    []string `json:"excerpts"`
}

func (r *result) answer() answer {
	var found struct {
		Results []source `json:"results"`
	}
	text := r.text()
	if err := json.Unmarshal([]byte(text), &found); err != nil || found.Results == nil {
		return {text: text}
	}
	return {sources: found.Results}
}

func (s source) String() string {
	line := "[" + oneLine(s.label()) + "](" + s.URL + ")"
	if s.PublishDate != "" {
		line += " (" + s.PublishDate + ")"
	}
	if excerpt := oneLine(strings.Join(s.Excerpts, " ")); excerpt != "" {
		line += " — " + excerpt
	}
	return line
}

func (s source) label() string {
	if s.Title != "" {
		return s.Title
	}
	if address, err := url.Parse(s.URL); err == nil && address.Host != "" {
		return address.Host
	}
	return s.URL
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
