# go-fish

A Go library for extracting structured metadata from media filenames. Inspired by Python's [guessit](https://github.com/guessit-io/guessit).

## Install

Library:

```bash
go get github.com/alde/go-fish
```

CLI:

```bash
go install github.com/alde/go-fish/cmd/gofish@latest
```

## Usage

```go
package main

import (
    "fmt"
    gofish "github.com/alde/go-fish"
)

func main() {
    r := gofish.Parse("The.Bear.S03E01.1080p.WEB-DL.x265.DDP5.1-NTb.mkv")
    fmt.Println(r.Title)         // "The Bear"
    fmt.Println(r.Type)          // "episode"
    fmt.Println(r.Season)        // 3
    fmt.Println(r.Episode)       // [1]
    fmt.Println(r.ScreenSize)    // "1080p"
    fmt.Println(r.Source)        // "WEB-DL"
    fmt.Println(r.VideoCodec)    // "x265"
    fmt.Println(r.AudioCodec)    // "DDP5.1"
    fmt.Println(r.AudioChannels) // "5.1"
    fmt.Println(r.ReleaseGroup)  // "NTb"
    fmt.Println(r.Container)     // "mkv"
}
```

### CLI

```bash
$ gofish "The.Bear.S03E01.1080p.WEB-DL.x265.DDP5.1-NTb.mkv"
{
  "title": "The Bear",
  "type": "episode",
  "season": 3,
  "episode": [1],
  "screen_size": "1080p",
  "source": "WEB-DL",
  "video_codec": "x265",
  "audio_codec": "DDP5.1",
  "audio_channels": "5.1",
  "release_group": "NTb",
  "container": "mkv"
}
```

Accepts multiple filenames — each prints a separate JSON object.

## Detected Properties

### Core

| Property | Example | Description |
|----------|---------|-------------|
| `Title` | `"The Bear"` | Extracted from tokens before the first metadata marker |
| `Type` | `"episode"` / `"movie"` | Inferred from season/episode presence |
| `Season` | `3` | From `S03E01` or `3x01` patterns |
| `Episode` | `[1]` / `[9, 10]` | Supports multi-episode (`S02E09E10`) |
| `Year` | `2024` | 4-digit year (1900-2099), handles years in titles |
| `ScreenSize` | `"1080p"` | `720p`, `1080p`, `2160p`; `4K`/`UHD` normalised to `2160p` |
| `Container` | `"mkv"` | File extension |

### Technical

| Property | Example | Description |
|----------|---------|-------------|
| `Source` | `"WEB-DL"` | `BluRay`, `WEB-DL`, `WEBRip`, `HDTV`, `DVDRip`, etc. |
| `VideoCodec` | `"x265"` | `HEVC`/`H.265` normalised to `x265`; `H.264` to `x264` |
| `AudioCodec` | `"DDP5.1"` | `AAC`, `AC3`, `DTS`, `DTS-HD`, `FLAC`, `DDP`, etc. |
| `AudioChannels` | `"5.1"` | Extracted from audio codec or standalone |
| `ReleaseGroup` | `"NTb"` | Last token after final `-` |
| `Proper` | `true` | `PROPER`, `REPACK`, `RERIP` |
| `Edition` | `"Director's Cut"` | `Extended`, `Remastered`, `IMAX`, `Unrated`, etc. |
| `Country` | `"US"` | ISO country codes |

### Extended

| Property | Example | Description |
|----------|---------|-------------|
| `Language` | `"Swedish"` | Language keywords (not short ISO codes to avoid false positives) |
| `Date` | `"2024-03-15"` | For daily shows |
| `StreamingService` | `"Amazon"` | `AMZN`, `NF`, `DSNP`, `HMAX`, `ATVP`, etc. |
| `FrameRate` | `"23.976fps"` | FPS patterns |
| `ColorDepth` | `"HDR"` | `HDR`, `HDR10`, `10bit`, `Dolby Vision` |
| `Part` | `2` | `Part.2`, `pt2` |

## How It Works

```
filename
  -> strip extension (Container)
  -> tokenize on . _ - (space), preserving grouped tokens (WEB-DL, DDP5.1, etc.)
  -> run matchers in priority order, each claims tokens
  -> unclaimed tokens before first match = Title
  -> infer Type from presence of season/episode/date
```

Zero dependencies beyond the standard library (test dependency on `go-cmp` only).

## Edge Cases

- **Years in titles**: `"2001.A.Space.Odyssey.1968"` correctly identifies 1968 as the year, not 2001
- **Blade Runner 2049**: `"Blade.Runner.2049.2017"` picks 2017 as the year
- **Multi-episode**: `S01E01E02E03` returns `Episode: [1, 2, 3]`
- **Grouped tokens**: `WEB-DL`, `DTS-HD`, `DDP5.1` preserved as single tokens
- **Bare filenames**: `"random_video.mp4"` returns title only, no false positives
- **Brackets**: `[SubGroup]` stripped, `(1080p)` content preserved
- **Unicode**: `"Björnes.Magasin"` handled correctly

## Prior Art

- [guessit](https://github.com/guessit-io/guessit) (Python)
- [go-parse-torrent-name](https://github.com/middelink/go-parse-torrent-name) (Go, simpler)
- [parse-torrent-title](https://github.com/jzjzjzj/parse-torrent-title) (JS)
