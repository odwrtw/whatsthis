// Package whatsthis extracts structured metadata (title, year, quality, codec,
// release group, etc.) from video filenames and release names.
package whatsthis

import (
	"path/filepath"
	"strings"

	"golang.org/x/text/language"
)

// Type represents the type of media (episode, movie, etc.).
type Type string

const (
	// Episode indicates a TV show episode.
	Episode Type = "episode"
	// ShowSeason indicates a season release, not verified completeness.
	ShowSeason Type = "show_season"
	// Show indicates a multi-season TV show collection.
	Show Type = "show"
	// Movie indicates a movie.
	Movie Type = "movie"
)

// Info holds structured metadata extracted from a filename or release name.
type Info struct {
	Type    Type   `json:"type"`
	Title   string `json:"title"`
	Episode int    `json:"episode"`
	Season  int    `json:"season"`
	// Episodes lists the sorted, unique episodes named by an explicit
	// single-season multi-episode marker (S01E02E03, S01E02-04, 1x02x03).
	// Ranges are expanded. It is nil unless at least two episodes are named.
	// For a ShowSeason, it is what the name claims, not verified completeness.
	Episodes []int `json:"episodes,omitempty"`
	// Seasons lists the sorted, unique seasons in explicit multi-season ranges.
	// It is nil for movies, episodes, and single-season releases; Season is
	// still zero for multi-season collections.
	Seasons    []int  `json:"seasons,omitempty"`
	Year       int    `json:"year"`
	ScreenSize string `json:"screen_size"`
	// ReleaseGroup is one primary attribution: an explicit trailing credit,
	// a leading bracket group, or a contextual fallback, excluding recognizable
	// websites, checksums and metadata. Unknown attribution roles are ambiguous.
	ReleaseGroup string `json:"release_group"`
	AudioCodec   string `json:"audio_codec"`
	VideoCodec   string `json:"video_codec"`
	// Languages contains explicit language tags that are not subtitle markers
	// (FRENCH, TRUEFRENCH, VFF, ENG), in encounter order without duplicates.
	// Tags serialize as BCP 47 strings (e.g., "fr", "zh-Hans"). It does not
	// verify which audio tracks are present.
	Languages []language.Tag `json:"languages"`
	// SubtitleLanguages contains language tags marked as subtitles (VOSTFR,
	// SweSub, ESubs, Eng.Sub), in encounter order without duplicates.
	SubtitleLanguages []language.Tag `json:"subtitle_languages,omitempty"`
	// Multilingual reports multiple distinct language tags across Languages and
	// SubtitleLanguages, or a generic multi/dual marker, including subtitle
	// markers. It does not imply multiple audio tracks.
	Multilingual bool   `json:"multilingual"`
	Container    string `json:"container"`
	MimeType     string `json:"mimetype"`
}

// File parses a file or extensionless release name and returns structured
// metadata. Whole-season and multi-season names are recognized before falling back to Video.
func File(input string) Info {
	if hasFileExtension(input) {
		return Video(input)
	}
	if info, ok := parseSeasonName(input); ok {
		return info
	}
	return Video(input)
}

// hasFileExtension distinguishes a filename suffix from a dot-separated
// release-name token such as .1080p, .x265 or .x265-GROUP.
func hasFileExtension(input string) bool {
	ext := strings.TrimPrefix(filepath.Ext(input), ".")
	if ext == "" || isSeasonMetadataBracket(ext) ||
		!((ext[0] >= 'a' && ext[0] <= 'z') || (ext[0] >= 'A' && ext[0] <= 'Z')) ||
		strings.ContainsAny(ext, "-[]_ ()") {
		return false
	}
	if hasWebsiteDomainSuffix(input) {
		return false
	}
	return true
}

func hasWebsiteDomainSuffix(input string) bool {
	lastDot := strings.LastIndex(input, ".")
	if lastDot <= 0 {
		return false
	}
	domainStart := strings.LastIndex(input[:lastDot], ".")
	if domainStart < 0 {
		return false
	}
	return isLikelyDomainTag(input[domainStart+1:])
}

// Video parses a video filename and returns structured metadata.
func Video(input string) Info {
	return parse(input)
}
