package gofish

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Result
	}{
		// === Episodes: standard patterns ===
		{
			name:  "standard episode with full metadata",
			input: "The.Bear.S03E01.1080p.WEB-DL.x265.DDP5.1-NTb.mkv",
			want: Result{
				Title: "The Bear", Type: "episode", Season: 3, Episode: []int{1},
				ScreenSize: "1080p", Source: "WEB-DL", VideoCodec: "x265",
				AudioCodec: "DDP5.1", AudioChannels: "5.1", ReleaseGroup: "NTb", Container: "mkv",
			},
		},
		{
			name:  "episode lowercase sXXeXX",
			input: "the.office.s02e03.720p.hdtv.mkv",
			want: Result{
				Title: "the office", Type: "episode", Season: 2, Episode: []int{3},
				ScreenSize: "720p", Source: "HDTV", Container: "mkv",
			},
		},
		{
			name:  "episode with spaces",
			input: "The Office S02E03 720p HDTV.mkv",
			want: Result{
				Title: "The Office", Type: "episode", Season: 2, Episode: []int{3},
				ScreenSize: "720p", Source: "HDTV", Container: "mkv",
			},
		},
		{
			name:  "episode with underscores",
			input: "The_Office_S02E03_720p_HDTV.mkv",
			want: Result{
				Title: "The Office", Type: "episode", Season: 2, Episode: []int{3},
				ScreenSize: "720p", Source: "HDTV", Container: "mkv",
			},
		},
		{
			name:  "cross-season format NxNN",
			input: "Show.3x01.720p.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 3, Episode: []int{1},
				ScreenSize: "720p", Container: "mkv",
			},
		},

		// === Episodes: multi-episode ===
		{
			name:  "multi-episode two",
			input: "House.of.the.Dragon.S02E09E10.1080p.mkv",
			want: Result{
				Title: "House of the Dragon", Type: "episode", Season: 2, Episode: []int{9, 10},
				ScreenSize: "1080p", Container: "mkv",
			},
		},
		{
			name:  "multi-episode three",
			input: "Show.S01E01E02E03.720p.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1, 2, 3},
				ScreenSize: "720p", Container: "mkv",
			},
		},

		// === Episodes: daily shows ===
		{
			name:  "daily show with date",
			input: "Conan.2024.03.15.Guest.Name.720p.WEB.mkv",
			want: Result{
				Title: "Conan", Type: "episode", Year: 2024, Date: "2024-03-15",
				ScreenSize: "720p", Source: "WEB", Container: "mkv",
			},
		},
		{
			name:  "daily show date only",
			input: "Last.Week.Tonight.2023.11.05.mkv",
			want: Result{
				Title: "Last Week Tonight", Type: "episode", Year: 2023, Date: "2023-11-05",
				Container: "mkv",
			},
		},

		// === Movies: standard ===
		{
			name:  "movie with year and full metadata",
			input: "Dune.Part.Two.2024.2160p.BluRay.x265-GROUP.mkv",
			want: Result{
				Title: "Dune Part Two", Type: "movie", Year: 2024,
				ScreenSize: "2160p", Source: "BluRay", VideoCodec: "x265",
				ReleaseGroup: "GROUP", Container: "mkv",
			},
		},
		{
			name:  "movie simple",
			input: "Inception.2010.1080p.BluRay.x264-GRP.mkv",
			want: Result{
				Title: "Inception", Type: "movie", Year: 2010,
				ScreenSize: "1080p", Source: "BluRay", VideoCodec: "x264",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Edge case: year in title ===
		{
			name:  "year in title not consumed as year",
			input: "2001.A.Space.Odyssey.1968.mkv",
			want: Result{
				Title: "2001 A Space Odyssey", Type: "movie", Year: 1968,
				Container: "mkv",
			},
		},
		{
			name:  "year in title Blade Runner 2049",
			input: "Blade.Runner.2049.2017.1080p.BluRay.x264-GRP.mkv",
			want: Result{
				Title: "Blade Runner 2049", Type: "movie", Year: 2017,
				ScreenSize: "1080p", Source: "BluRay", VideoCodec: "x264",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Unicode ===
		{
			name:  "swedish characters",
			input: "Björnes.Magasin.S01E01.mkv",
			want: Result{
				Title: "Björnes Magasin", Type: "episode", Season: 1, Episode: []int{1},
				Container: "mkv",
			},
		},

		// === Screen size normalisation ===
		{
			name:  "4K normalised to 2160p",
			input: "Movie.Title.2023.4K.BluRay.x265-GRP.mkv",
			want: Result{
				Title: "Movie Title", Type: "movie", Year: 2023,
				ScreenSize: "2160p", Source: "BluRay", VideoCodec: "x265",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "UHD normalised to 2160p",
			input: "Movie.2023.UHD.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "2160p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Video codec normalisation ===
		{
			name:  "HEVC normalised to x265",
			input: "Show.S01E01.HEVC.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				VideoCodec: "x265", Container: "mkv",
			},
		},
		{
			name:  "H.264 normalised to x264",
			input: "Show.S01E01.H.264.720p.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				VideoCodec: "x264", ScreenSize: "720p", Container: "mkv",
			},
		},
		{
			name:  "AV1 codec",
			input: "Movie.2023.1080p.AV1-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "1080p", VideoCodec: "AV1",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Source variants ===
		{
			name:  "WEB-DL source",
			input: "Show.S01E01.WEB-DL.1080p-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				Source: "WEB-DL", ScreenSize: "1080p",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "WEBRip source",
			input: "Show.S01E01.WEBRip.720p-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				Source: "WEBRip", ScreenSize: "720p",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "BluRay via Blu-Ray",
			input: "Movie.2020.Blu-Ray.1080p-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2020,
				Source: "BluRay", ScreenSize: "1080p",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "DVDRip source",
			input: "Old.Movie.2005.DVDRip.XviD.avi",
			want: Result{
				Title: "Old Movie", Type: "movie", Year: 2005,
				Source: "DVDRip", VideoCodec: "XviD", Container: "avi",
			},
		},

		// === Audio codecs ===
		{
			name:  "DDP5.1 audio",
			input: "Show.S01E01.1080p.AMZN.WEB-DL.DDP5.1.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "1080p", StreamingService: "Amazon", Source: "WEB-DL",
				AudioCodec: "DDP5.1", AudioChannels: "5.1", VideoCodec: "x264",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "DTS standalone with separate channels",
			input: "Movie.2023.1080p.BluRay.DTS.5.1.x264-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "1080p", Source: "BluRay", AudioCodec: "DTS",
				AudioChannels: "5.1", VideoCodec: "x264",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "AAC audio",
			input: "Show.S01E01.720p.AAC.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "720p", AudioCodec: "AAC", VideoCodec: "x264",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "FLAC audio",
			input: "Movie.2022.1080p.BluRay.FLAC.x265-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2022,
				ScreenSize: "1080p", Source: "BluRay", AudioCodec: "FLAC",
				VideoCodec: "x265", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "DTS-HD audio",
			input: "Movie.2021.1080p.BluRay.DTS-HD.x265-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2021,
				ScreenSize: "1080p", Source: "BluRay", AudioCodec: "DTS-HD",
				VideoCodec: "x265", ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === PROPER / REPACK ===
		{
			name:  "PROPER flag",
			input: "Show.S01E01.PROPER.720p.HDTV-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				Proper: true, ScreenSize: "720p", Source: "HDTV",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "REPACK flag",
			input: "Show.S01E01.REPACK.720p.HDTV-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				Proper: true, ScreenSize: "720p", Source: "HDTV",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Edition ===
		{
			name:  "directors cut edition",
			input: "Movie.Directors.Cut.2020.1080p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2020,
				Edition: "Director's Cut", ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "extended edition",
			input: "Movie.Extended.2019.1080p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2019,
				Edition: "Extended", ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "remastered edition",
			input: "Movie.Remastered.2018.1080p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2018,
				Edition: "Remastered", ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "IMAX edition",
			input: "Movie.IMAX.2023.2160p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				Edition: "IMAX", ScreenSize: "2160p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Streaming services ===
		{
			name:  "Netflix NF",
			input: "Show.S01E01.1080p.NF.WEB-DL.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "1080p", StreamingService: "Netflix", Source: "WEB-DL",
				VideoCodec: "x264", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "Disney+ DSNP",
			input: "Show.S01E01.1080p.DSNP.WEB-DL.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "1080p", StreamingService: "Disney+", Source: "WEB-DL",
				VideoCodec: "x264", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "Apple TV+ ATVP",
			input: "Show.S01E01.1080p.ATVP.WEB-DL.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "1080p", StreamingService: "Apple TV+", Source: "WEB-DL",
				VideoCodec: "x264", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "HBO Max HMAX",
			input: "Show.S01E01.1080p.HMAX.WEB-DL.x264-GRP.mkv",
			want: Result{
				Title: "Show", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "1080p", StreamingService: "HBO Max", Source: "WEB-DL",
				VideoCodec: "x264", ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Color depth / HDR ===
		{
			name:  "HDR color depth",
			input: "Movie.2023.2160p.BluRay.HDR.x265-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "2160p", Source: "BluRay", ColorDepth: "HDR",
				VideoCodec: "x265", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "10bit color depth",
			input: "Movie.2023.2160p.BluRay.10bit.x265-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "2160p", Source: "BluRay", ColorDepth: "10bit",
				VideoCodec: "x265", ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Containers ===
		{
			name:  "mkv container",
			input: "Movie.2023.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				Container: "mkv",
			},
		},
		{
			name:  "mp4 container",
			input: "Some.Show.S02E05.480p.mp4",
			want: Result{
				Title: "Some Show", Type: "episode", Season: 2, Episode: []int{5},
				ScreenSize: "480p", Container: "mp4",
			},
		},
		{
			name:  "avi container",
			input: "Movie.avi",
			want: Result{
				Title: "Movie", Type: "movie",
				Container: "avi",
			},
		},

		// === Bare / minimal filenames ===
		{
			name:  "no metadata bare filename underscore",
			input: "random_video.mp4",
			want: Result{
				Title: "random video", Type: "movie",
				Container: "mp4",
			},
		},
		{
			name:  "no metadata bare filename dots",
			input: "my.home.video.mp4",
			want: Result{
				Title: "my home video", Type: "movie",
				Container: "mp4",
			},
		},
		{
			name:  "only title and container",
			input: "Movie.mkv",
			want: Result{
				Title: "Movie", Type: "movie",
				Container: "mkv",
			},
		},

		// === Country codes ===
		{
			name:  "country US uppercase",
			input: "The.Office.US.S01E01.720p.mkv",
			want: Result{
				Title: "The Office", Type: "episode", Season: 1, Episode: []int{1},
				Country: "US", ScreenSize: "720p", Container: "mkv",
			},
		},
		{
			name:  "country AU lowercase",
			input: "taskmaster.au.s01e01.1080p.web.h264-cbfm.mkv",
			want: Result{
				Title: "taskmaster", Type: "episode", Season: 1, Episode: []int{1},
				Country: "AU", ScreenSize: "1080p", Source: "WEB", VideoCodec: "x264",
				ReleaseGroup: "cbfm", Container: "mkv",
			},
		},
		{
			name:  "no false positive on in",
			input: "Murder.in.the.Building.S01E01.720p.mkv",
			want: Result{
				Title: "Murder in the Building", Type: "episode", Season: 1, Episode: []int{1},
				ScreenSize: "720p", Container: "mkv",
			},
		},

		// === Part detection ===
		{
			name:  "part as Part.N",
			input: "Movie.Part.2.2023.1080p.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Part: 2, Year: 2023,
				ScreenSize: "1080p", Container: "mkv",
			},
		},

		// === Brackets ===
		{
			name:  "anime bracket group stripped",
			input: "[SubGroup] Show Title - 01 (1080p).mkv",
			want: Result{
				Title: "Show Title", Type: "episode", Season: 0, Episode: []int{1},
				ScreenSize: "1080p", Container: "mkv",
			},
		},
		{
			name:  "parenthesised year",
			input: "Movie (2023) 1080p BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Frame rate ===
		{
			name:  "frame rate 24fps",
			input: "Movie.2023.1080p.24fps.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "1080p", FrameRate: "24fps", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "frame rate 23.976fps",
			input: "Movie.2023.1080p.23.976fps.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "1080p", FrameRate: "23.976fps", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Language ===
		{
			name:  "language Swedish",
			input: "Movie.2023.Swedish.1080p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				Language: "Swedish", ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "language Multi",
			input: "Movie.2023.Multi.1080p.BluRay-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				Language: "Multi", ScreenSize: "1080p", Source: "BluRay",
				ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Dolby Vision ===
		{
			name:  "Dolby Vision DV",
			input: "Movie.2023.2160p.DV.x265-GRP.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "2160p", ColorDepth: "Dolby Vision",
				VideoCodec: "x265", ReleaseGroup: "GRP", Container: "mkv",
			},
		},

		// === Part as pt ===
		{
			name:  "part as pt2",
			input: "Movie.pt2.2023.1080p.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Part: 2, Year: 2023,
				ScreenSize: "1080p", Container: "mkv",
			},
		},

		// === 8K screen size ===
		{
			name:  "8K normalised to 4320p",
			input: "Movie.2023.8K.mkv",
			want: Result{
				Title: "Movie", Type: "movie", Year: 2023,
				ScreenSize: "4320p", Container: "mkv",
			},
		},

		// === Complex real-world examples ===
		{
			name:  "full metadata scene release",
			input: "Breaking.Bad.S05E16.Felina.1080p.BluRay.x264.DTS-GRP.mkv",
			want: Result{
				Title: "Breaking Bad", Type: "episode", Season: 5, Episode: []int{16},
				ScreenSize: "1080p", Source: "BluRay", VideoCodec: "x264",
				AudioCodec: "DTS", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
		{
			name:  "movie with multiple technical tags",
			input: "Oppenheimer.2023.2160p.AMZN.WEB-DL.DDP5.1.x265.HDR-GRP.mkv",
			want: Result{
				Title: "Oppenheimer", Type: "movie", Year: 2023,
				ScreenSize: "2160p", StreamingService: "Amazon", Source: "WEB-DL",
				AudioCodec: "DDP5.1", AudioChannels: "5.1", VideoCodec: "x265",
				ColorDepth: "HDR", ReleaseGroup: "GRP", Container: "mkv",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.input)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", tt.input, diff)
			}
		})
	}
}

func TestParseContainer(t *testing.T) {
	containers := map[string]string{
		"file.mkv":  "mkv",
		"file.mp4":  "mp4",
		"file.avi":  "avi",
		"file.wmv":  "wmv",
		"file.flv":  "flv",
		"file.ts":   "ts",
		"file.m4v":  "m4v",
		"file.webm": "webm",
		"noext":     "",
	}
	for input, want := range containers {
		t.Run(input, func(t *testing.T) {
			got := Parse(input)
			if got.Container != want {
				t.Errorf("Parse(%q).Container = %q, want %q", input, got.Container, want)
			}
		})
	}
}

func TestParseType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Show.S01E01.mkv", "episode"},
		{"Movie.2023.mkv", "movie"},
		{"Daily.2023.03.15.mkv", "episode"},
		{"plain.mkv", "movie"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Parse(tt.input)
			if got.Type != tt.want {
				t.Errorf("Parse(%q).Type = %q, want %q", tt.input, got.Type, tt.want)
			}
		})
	}
}
