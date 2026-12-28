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
	label := escapeLinkLabel(s.label())
	line := label
	if address, isValid := safeURL(s.URL); isValid {
		line = "[" + label + "](" + address + ")"
	}
	if date := oneLine(s.PublishDate); date != "" {
		line += " (" + date + ")"
	}
	if excerpt := escapeExcerpt(oneLine(strings.Join(s.Excerpts, " "))); excerpt != "" {
		line += " — " + excerpt
	}
	return line
}

func safeURL(raw string) (string, bool) {
	cleaned := strings.Map(func(letter rune) rune {
		if letter < ' ' || letter == 0x7f {
			return -1
		}
		return letter
	}, strings.TrimSpace(raw))
	parsed, err := url.Parse(cleaned)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", false
	}
	return strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29", "<", "%3C", ">", "%3E").Replace(cleaned), true
}

func escapeLinkLabel(text string) string {
	text = oneLine(text)
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, "[", `\[`)
	text = strings.ReplaceAll(text, "]", `\]`)
	text = strings.ReplaceAll(text, "<", `\<`)
	text = strings.ReplaceAll(text, ">", `\>`)
	return text
}

func escapeExcerpt(text string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"`", "\\`",
		"<", `\<`,
		">", `\>`,
	).Replace(text)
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
