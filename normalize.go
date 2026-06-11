package gofish

import "strings"

var videoCodecNorm = map[string]string{
	"h264":  "x264",
	"h.264": "x264",
	"avc":   "x264",
	"h265":  "x265",
	"h.265": "x265",
	"hevc":  "x265",
	"x264":  "x264",
	"x265":  "x265",
	"av1":   "AV1",
	"xvid":  "XviD",
	"divx":  "DivX",
	"mpeg2": "MPEG2",
	"vp9":   "VP9",
}

var sourceNorm = map[string]string{
	"bluray":  "BluRay",
	"blu":     "BluRay",
	"bdrip":   "BluRay",
	"brrip":   "BluRay",
	"web":     "WEB",
	"web-dl":  "WEB-DL",
	"webdl":   "WEB-DL",
	"webrip":  "WEBRip",
	"web-rip": "WEBRip",
	"hdtv":    "HDTV",
	"pdtv":    "PDTV",
	"dsr":     "DSR",
	"dvdrip":  "DVDRip",
	"dvd-rip": "DVDRip",
	"dvdscr":  "DVDScr",
	"hdrip":   "HDRip",
	"cam":     "CAM",
	"ts":      "TS",
	"tc":      "TC",
	"sdtv":    "SDTV",
	"ppv":     "PPV",
	"vod":     "VOD",
}

var audioCodecNorm = map[string]string{
	"aac":      "AAC",
	"ac3":      "AC3",
	"eac3":     "EAC3",
	"dts":      "DTS",
	"dts-hd":   "DTS-HD",
	"dtshd":    "DTS-HD",
	"dts-hd.ma": "DTS-HD MA",
	"truehd":   "TrueHD",
	"flac":     "FLAC",
	"mp3":      "MP3",
	"opus":     "Opus",
	"pcm":      "PCM",
	"lpcm":     "LPCM",
	"ddp":      "DDP",
	"ddp5.1":   "DDP5.1",
	"ddp7.1":   "DDP7.1",
	"ddp2.0":   "DDP2.0",
	"dd":       "DD",
	"dd5.1":    "DD5.1",
	"atmos":    "Atmos",
}

var streamingServiceNorm = map[string]string{
	"amzn":  "Amazon",
	"nf":    "Netflix",
	"dsnp":  "Disney+",
	"hmax":  "HBO Max",
	"atvp":  "Apple TV+",
	"pcok":  "Peacock",
	"pmtp":  "Paramount+",
	"hulu":  "Hulu",
	"crav":  "Crave",
	"stan":  "Stan",
	"it":    "iT",
	"red":   "YouTube Red",
	"iP":    "BBC iPlayer",
	"dsnp+": "Disney+",
}

var editionNorm = map[string]string{
	"directors cut":    "Director's Cut",
	"dc":              "Director's Cut",
	"extended":        "Extended",
	"unrated":         "Unrated",
	"theatrical":      "Theatrical",
	"remastered":      "Remastered",
	"imax":            "IMAX",
	"special edition": "Special Edition",
	"criterion":       "Criterion",
}

var languageNorm = map[string]string{
	"english":    "English",
	"eng":        "English",
	"en":         "English",
	"french":     "French",
	"fra":        "French",
	"fr":         "French",
	"german":     "German",
	"ger":        "German",
	"de":         "German",
	"spanish":    "Spanish",
	"spa":        "Spanish",
	"es":         "Spanish",
	"italian":    "Italian",
	"ita":        "Italian",
	"it":         "Italian",
	"portuguese": "Portuguese",
	"por":        "Portuguese",
	"pt":         "Portuguese",
	"russian":    "Russian",
	"rus":        "Russian",
	"ru":         "Russian",
	"japanese":   "Japanese",
	"jpn":        "Japanese",
	"ja":         "Japanese",
	"korean":     "Korean",
	"kor":        "Korean",
	"ko":         "Korean",
	"chinese":    "Chinese",
	"chi":        "Chinese",
	"zh":         "Chinese",
	"swedish":    "Swedish",
	"swe":        "Swedish",
	"sv":         "Swedish",
	"danish":     "Danish",
	"dan":        "Danish",
	"da":         "Danish",
	"norwegian":  "Norwegian",
	"nor":        "Norwegian",
	"no":         "Norwegian",
	"finnish":    "Finnish",
	"fin":        "Finnish",
	"fi":         "Finnish",
	"dutch":      "Dutch",
	"nld":        "Dutch",
	"nl":         "Dutch",
	"polish":     "Polish",
	"pol":        "Polish",
	"pl":         "Polish",
	"hindi":      "Hindi",
	"hin":        "Hindi",
	"hi":         "Hindi",
	"arabic":     "Arabic",
	"ara":        "Arabic",
	"ar":         "Arabic",
	"turkish":    "Turkish",
	"tur":        "Turkish",
	"tr":         "Turkish",
	"thai":       "Thai",
	"tha":        "Thai",
	"th":         "Thai",
	"multi":      "Multi",
	"dual":       "Dual",
}

var countryNorm = map[string]string{
	"us":  "US",
	"usa": "US",
	"uk":  "UK",
	"gb":  "UK",
	"au":  "AU",
	"ca":  "CA",
	"nz":  "NZ",
	"de":  "DE",
	"fr":  "FR",
	"es":  "ES",
	"it":  "IT",
	"jp":  "JP",
	"kr":  "KR",
	"se":  "SE",
	"dk":  "DK",
	"no":  "NO",
	"fi":  "FI",
	"nl":  "NL",
	"br":  "BR",
	"in":  "IN",
}

func normalizeVideoCodec(s string) string {
	if v, ok := videoCodecNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeSource(s string) string {
	if v, ok := sourceNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeAudioCodec(s string) string {
	if v, ok := audioCodecNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeStreamingService(s string) string {
	if v, ok := streamingServiceNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeEdition(s string) string {
	if v, ok := editionNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeLanguage(s string) string {
	if v, ok := languageNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}

func normalizeCountry(s string) string {
	if v, ok := countryNorm[strings.ToLower(s)]; ok {
		return v
	}
	return ""
}
