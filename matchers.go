package gofish

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	seasonEpisodeRe    = regexp.MustCompile(`(?i)^S(\d{1,2})E(\d{1,3})(?:E(\d{1,3}))?(?:E(\d{1,3}))?$`)
	crossSeasonRe      = regexp.MustCompile(`(?i)^(\d{1,2})x(\d{1,3})$`)
	screenSizeRe       = regexp.MustCompile(`(?i)^(\d{3,4}p|4K|8K|UHD)$`)
	yearRe             = regexp.MustCompile(`^((?:19|20)\d{2})$`)
	dateRe             = regexp.MustCompile(`^((?:19|20)\d{2})$`)
	channelsRe         = regexp.MustCompile(`^(\d\.\d)$`)
	fpsRe              = regexp.MustCompile(`(?i)^(\d{2}(?:\.\d{1,3})?fps)$`)
	colorDepthRe       = regexp.MustCompile(`(?i)^(10bit|8bit|12bit|HDR|HDR10|HDR10\+|DV|DoVi|Dolby\.?Vision)$`)
	partRe             = regexp.MustCompile(`(?i)^(?:Part|pt)(\d+)$`)
	properRe           = regexp.MustCompile(`(?i)^(PROPER|REPACK|RERIP)$`)
	bareEpisodeRe      = regexp.MustCompile(`^\d{1,3}$`)
)

func matchContainer(_ []*token, _ *Result) {}

func matchSeasonEpisode(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if m := seasonEpisodeRe.FindStringSubmatch(t.value); m != nil {
			r.Season, _ = strconv.Atoi(m[1])
			ep, _ := strconv.Atoi(m[2])
			r.Episode = []int{ep}
			if m[3] != "" {
				ep2, _ := strconv.Atoi(m[3])
				r.Episode = append(r.Episode, ep2)
			}
			if m[4] != "" {
				ep3, _ := strconv.Atoi(m[4])
				r.Episode = append(r.Episode, ep3)
			}
			t.claimed = true
			return
		}
		if m := crossSeasonRe.FindStringSubmatch(t.value); m != nil {
			r.Season, _ = strconv.Atoi(m[1])
			ep, _ := strconv.Atoi(m[2])
			r.Episode = []int{ep}
			t.claimed = true
			return
		}
	}
}

func matchDate(tokens []*token, r *Result) {
	for i := 0; i+2 < len(tokens); i++ {
		if tokens[i].claimed || tokens[i+1].claimed || tokens[i+2].claimed {
			continue
		}
		if !dateRe.MatchString(tokens[i].value) {
			continue
		}
		month, err1 := strconv.Atoi(tokens[i+1].value)
		day, err2 := strconv.Atoi(tokens[i+2].value)
		if err1 != nil || err2 != nil {
			continue
		}
		if month >= 1 && month <= 12 && day >= 1 && day <= 31 {
			r.Date = tokens[i].value + "-" + pad(month) + "-" + pad(day)
			r.Year, _ = strconv.Atoi(tokens[i].value)
			tokens[i].claimed = true
			tokens[i+1].claimed = true
			tokens[i+2].claimed = true
			return
		}
	}
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func matchYear(tokens []*token, r *Result) {
	if r.Year != 0 {
		return
	}

	var candidates []int
	for i, t := range tokens {
		if !t.claimed && yearRe.MatchString(t.value) {
			candidates = append(candidates, i)
		}
	}

	// When multiple year candidates exist, prefer the last one that's followed
	// by metadata (not more title words). This handles "Blade Runner 2049 2017".
	for i := len(candidates) - 1; i >= 0; i-- {
		idx := candidates[i]
		if !isYearInTitle(tokens, idx) {
			r.Year, _ = strconv.Atoi(tokens[idx].value)
			tokens[idx].claimed = true
			return
		}
	}
}

func isYearInTitle(tokens []*token, idx int) bool {
	if idx+1 >= len(tokens) {
		return false
	}
	next := tokens[idx+1]
	if next.claimed {
		return false
	}
	lower := strings.ToLower(next.value)

	if normalizeSource(lower) != "" || normalizeVideoCodec(lower) != "" ||
		normalizeAudioCodec(lower) != "" || screenSizeRe.MatchString(next.value) ||
		normalizeLanguage(lower) != "" || normalizeStreamingService(lower) != "" ||
		properRe.MatchString(next.value) || colorDepthRe.MatchString(next.value) {
		return false
	}
	if yearRe.MatchString(next.value) {
		return false
	}

	return isAlpha(lower)
}

func isAlpha(s string) bool {
	for _, ch := range s {
		if (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') && ch < 128 {
			return false
		}
	}
	return len(s) > 0
}

func matchScreenSize(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if screenSizeRe.MatchString(t.value) {
			r.ScreenSize = normalizeScreenSize(t.value)
			t.claimed = true
			return
		}
	}
}

func normalizeScreenSize(s string) string {
	upper := strings.ToUpper(s)
	switch upper {
	case "4K", "UHD":
		return "2160p"
	case "8K":
		return "4320p"
	default:
		return strings.ToLower(s)
	}
}

func matchSource(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeSource(t.value); v != "" {
			r.Source = v
			t.claimed = true
			return
		}
	}
}

func matchVideoCodec(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeVideoCodec(t.value); v != "" {
			r.VideoCodec = v
			t.claimed = true
			return
		}
	}
}

func matchAudioCodec(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeAudioCodec(t.value); v != "" {
			r.AudioCodec = v
			t.claimed = true
			if strings.Contains(v, ".") {
				parts := strings.SplitN(v, ".", 2)
				if len(parts) == 2 {
					// e.g. DDP5.1 — extract channels
					if channelsRe.MatchString(parts[0][len(parts[0])-1:] + "." + parts[1]) {
						ch := string(parts[0][len(parts[0])-1]) + "." + parts[1]
						r.AudioChannels = ch
					}
				}
			}
			return
		}
	}
}

func matchAudioChannels(tokens []*token, r *Result) {
	if r.AudioChannels != "" {
		return
	}
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if channelsRe.MatchString(t.value) {
			r.AudioChannels = t.value
			t.claimed = true
			return
		}
	}
	// "5.1" gets split into "5" and "1" — reconstruct from adjacent single-digit tokens
	for i := 0; i+1 < len(tokens); i++ {
		if tokens[i].claimed || tokens[i+1].claimed {
			continue
		}
		combined := tokens[i].value + "." + tokens[i+1].value
		if channelsRe.MatchString(combined) {
			r.AudioChannels = combined
			tokens[i].claimed = true
			tokens[i+1].claimed = true
			return
		}
	}
}

func matchProper(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if properRe.MatchString(t.value) {
			r.Proper = true
			t.claimed = true
			return
		}
	}
}

func matchEdition(tokens []*token, r *Result) {
	for i, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeEdition(t.value); v != "" {
			r.Edition = v
			t.claimed = true
			return
		}
		if i+1 < len(tokens) && !tokens[i+1].claimed {
			combined := t.value + " " + tokens[i+1].value
			if v := normalizeEdition(combined); v != "" {
				r.Edition = v
				t.claimed = true
				tokens[i+1].claimed = true
				return
			}
		}
	}
}

func matchStreamingService(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeStreamingService(t.value); v != "" {
			r.StreamingService = v
			t.claimed = true
			return
		}
	}
}

func matchColorDepth(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if colorDepthRe.MatchString(t.value) {
			r.ColorDepth = normalizeColorDepth(t.value)
			t.claimed = true
			return
		}
	}
}

func normalizeColorDepth(s string) string {
	lower := strings.ToLower(s)
	switch {
	case lower == "hdr" || lower == "hdr10":
		return "HDR"
	case lower == "hdr10+":
		return "HDR10+"
	case lower == "dv" || lower == "dovi" || strings.Contains(lower, "vision"):
		return "Dolby Vision"
	default:
		return lower
	}
}

func matchFrameRate(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if fpsRe.MatchString(t.value) {
			r.FrameRate = strings.ToLower(t.value)
			t.claimed = true
			return
		}
	}
}

func matchLanguage(tokens []*token, r *Result) {
	for _, t := range tokens {
		if t.claimed {
			continue
		}
		if v := normalizeLanguage(t.value); v != "" {
			lower := strings.ToLower(t.value)
			if lower == "no" || lower == "it" || lower == "de" || lower == "fr" ||
				lower == "es" || lower == "pt" || lower == "pl" || lower == "fi" ||
				lower == "da" || lower == "nl" || lower == "sv" || lower == "tr" ||
				lower == "th" || lower == "ar" || lower == "hi" || lower == "ko" ||
				lower == "ja" || lower == "zh" || lower == "ru" || lower == "en" {
				continue
			}
			r.Language = v
			t.claimed = true
			return
		}
	}
}

func matchPart(tokens []*token, r *Result) {
	for i, t := range tokens {
		if t.claimed {
			continue
		}
		if m := partRe.FindStringSubmatch(t.value); m != nil {
			r.Part, _ = strconv.Atoi(m[1])
			t.claimed = true
			return
		}
		if strings.EqualFold(t.value, "Part") && i+1 < len(tokens) && !tokens[i+1].claimed {
			if n, err := strconv.Atoi(tokens[i+1].value); err == nil {
				r.Part = n
				t.claimed = true
				tokens[i+1].claimed = true
				return
			}
		}
	}
}

func matchCountry(tokens []*token, r *Result) {
	for i, t := range tokens {
		if t.claimed {
			continue
		}
		if len(t.value) < 2 || len(t.value) > 3 {
			continue
		}
		v := normalizeCountry(t.value)
		if v == "" {
			continue
		}
		// Only claim if the next token is claimed (metadata follows),
		// avoiding false positives on title words like "in", "no", "de".
		if i+1 < len(tokens) && tokens[i+1].claimed {
			r.Country = v
			t.claimed = true
			return
		}
	}
}

func matchBareEpisode(tokens []*token, r *Result) {
	if len(r.Episode) > 0 || r.Season > 0 {
		return
	}
	for i, t := range tokens {
		if t.claimed || i == 0 {
			continue
		}
		if bareEpisodeRe.MatchString(t.value) {
			ep, _ := strconv.Atoi(t.value)
			if ep > 0 && ep < 1900 {
				r.Episode = []int{ep}
				t.claimed = true
				return
			}
		}
	}
}

func matchReleaseGroup(tokens []*token, r *Result) {
	if len(tokens) == 0 {
		return
	}
	hasAnyClaimed := false
	for _, t := range tokens {
		if t.claimed {
			hasAnyClaimed = true
			break
		}
	}
	if !hasAnyClaimed {
		return
	}
	last := tokens[len(tokens)-1]
	if !last.claimed && isAlphanumeric(last.value) {
		r.ReleaseGroup = last.value
		last.claimed = true
	}
}

func isAlphanumeric(s string) bool {
	for _, ch := range s {
		if (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') && (ch < '0' || ch > '9') {
			return false
		}
	}
	return len(s) > 0
}

func matchTitle(tokens []*token, r *Result) {
	var parts []string
	for _, t := range tokens {
		if t.claimed {
			break
		}
		parts = append(parts, t.value)
	}
	r.Title = strings.Join(parts, " ")
}
