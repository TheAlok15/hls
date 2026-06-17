# HLS Video Streaming Server

A simple Go-based video streaming server that converts uploaded videos into HLS (HTTP Live Streaming) format using FFmpeg and serves them over HTTP.

This project was built to understand how modern video streaming platforms work under the hood, including:

* HLS playlists
* Video segmentation
* Adaptive bitrate streaming
* FFmpeg transcoding
* Static file serving in Go

---

## Features

* Upload a video using a REST endpoint
* Generate multiple video renditions (480p and 720p)
* Create HLS playlists (`.m3u8`)
* Generate video segments (`.ts`)
* Serve HLS assets over HTTP
* Adaptive bitrate playback based on network conditions

---

## Architecture

```text
Client Upload
      |
      v
+----------------+
|   Go Server    |
+----------------+
      |
      v
Store Original Video
      |
      v
+----------------+
|    FFmpeg      |
+----------------+
      |
      +----------------------+
      |                      |
      v                      v
480p Rendition         720p Rendition
      |                      |
      v                      v
480/index.m3u8        720/index.m3u8
      |                      |
      v                      v
.ts Segments          .ts Segments
      |
      v
master.m3u8
      |
      v
HTTP File Server
      |
      v
Browser / HLS Player
```

---

## HLS Flow

```text
video.mp4
    |
    v
FFmpeg
    |
    +-------------------+
    |                   |
    v                   v
480p Playlist      720p Playlist
    |                   |
    v                   v
TS Segments       TS Segments
    |
    v
master.m3u8
    |
    v
Player Requests Playlist
    |
    v
Player Downloads Segments
    |
    v
Video Playback
```

---

## Project Structure

```text
.
├── main.go
├── index.html
├── storage
│   ├── media
│   └── output
│       ├── 480
│       └── 720
└── README.md
```

---

## Requirements

* Go 1.22+
* FFmpeg installed and available in PATH

Verify FFmpeg:

```bash
ffmpeg -version
```

---

## Run

Start the server:

```bash
go run main.go
```

Server runs on:

```text
http://localhost:3000
```

---

## Upload Endpoint

```http
POST /upload
```

Form Data:

```text
media=<video-file>
```

Example using curl:

```bash
curl -X POST \
  -F "media=@sample.mp4" \
  http://localhost:3000/upload
```

---

## Generated Output

After upload, FFmpeg creates:

```text
output/
├── master.m3u8
├── 480/
│   ├── index.m3u8
│   ├── segment_000.ts
│   └── ...
└── 720/
    ├── index.m3u8
    ├── segment_000.ts
    └── ...
```

---

## Playback

The browser requests:

```text
master.m3u8
```

Then selects an appropriate quality level:

```text
480p
or
720p
```

based on network conditions.

The player continuously downloads `.ts` segments and plays them in sequence.

---

## What I Learned

* How HLS works internally
* Difference between master and media playlists
* How FFmpeg generates HLS assets
* Serving static files in Go
* Browser request flow during video playback
* Adaptive bitrate streaming basics
* Debugging using Chrome DevTools Network tab

---

## Future Improvements

* Dynamic rendition generation
* Thumbnail generation
* Video metadata extraction
* Progress tracking for transcoding
* Upload validation
* Object storage integration (S3/MinIO)
* WebRTC based live streaming
* Docker support

---

## License

MIT
