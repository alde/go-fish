// Package gofish extracts structured metadata from media filenames.
package gofish

import (
	"path/filepath"
	"strings"
)

type Result struct {
	Title            string `json:"title,omitempty"`
	AlternativeTitle string `json:"alternative_title,omitempty"`
	EpisodeTitle     string `json:"episode_title,omitempty"`
	Type             string `json:"type,omitempty"`
	Season           int    `json:"season,omitempty"`
	Episode          []int  `json:"episode,omitempty"`
	Year             int    `json:"year,omitempty"`
	Date             string `json:"date,omitempty"`
	Part             int    `json:"part,omitempty"`
	ScreenSize       string `json:"screen_size,omitempty"`
	Source           string `json:"source,omitempty"`
	VideoCodec       string `json:"video_codec,omitempty"`
	AudioCodec       string `json:"audio_codec,omitempty"`
	AudioChannels    string `json:"audio_channels,omitempty"`
	ReleaseGroup     string `json:"release_group,omitempty"`
	Container        string `json:"container,omitempty"`
	Language         string `json:"language,omitempty"`
	SubtitleLanguage string `json:"subtitle_language,omitempty"`
	StreamingService string `json:"streaming_service,omitempty"`
	Edition          string `json:"edition,omitempty"`
	Proper           bool   `json:"proper,omitempty"`
	FrameRate        string `json:"frame_rate,omitempty"`
	ColorDepth       string `json:"color_depth,omitempty"`
	Country          string `json:"country,omitempty"`
}

func Parse(filename string) Result {
	var r Result

	r.Container = extractContainer(filename)
	name := stripExtension(filename)

	tokens := tokenize(name)

	matchContainer(tokens, &r)
	matchSeasonEpisode(tokens, &r)
	matchDate(tokens, &r)
	matchYear(tokens, &r)
	matchScreenSize(tokens, &r)
	matchSource(tokens, &r)
	matchVideoCodec(tokens, &r)
	matchAudioCodec(tokens, &r)
	matchAudioChannels(tokens, &r)
	matchProper(tokens, &r)
	matchEdition(tokens, &r)
	matchStreamingService(tokens, &r)
	matchColorDepth(tokens, &r)
	matchFrameRate(tokens, &r)
	matchLanguage(tokens, &r)
	matchPart(tokens, &r)
	matchCountry(tokens, &r)
	matchBareEpisode(tokens, &r)
	matchReleaseGroup(tokens, &r)
	matchTitle(tokens, &r)

	if len(r.Episode) > 0 || r.Season > 0 || r.Date != "" {
		r.Type = "episode"
	} else if r.Title != "" {
		r.Type = "movie"
	}

	return r
}

func extractContainer(filename string) string {
	ext := filepath.Ext(filename)
	return strings.TrimPrefix(ext, ".")
}

func stripExtension(filename string) string {
	ext := filepath.Ext(filename)
	return strings.TrimSuffix(filename, ext)
}
