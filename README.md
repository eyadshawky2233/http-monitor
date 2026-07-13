# HTTP Monitor 📡

A real-time CLI tool that monitors a website's availability and response time at a configurable interval. Built with Go.

![Screenshot](screenshot.png)

## Usage

```bash
go run monitor.go <url> <interval_seconds>
```

### Example

```bash
$ go run monitor.go https://example.com 3
[14:23:01] OK 200 (134ms)
[14:23:04] OK 200 (127ms)
[14:23:07] OK 200 (141ms)
[14:23:10] OK 200 (118ms)
^C
```

## Features

- Periodic HTTP checks with configurable interval (seconds)
- Response time measurement in milliseconds
- Status code display with `OK` (2xx) / `ERR` (4xx–5xx) / `DOWN` indicators
- Human-readable timestamps on every check
- Clean, minimal output — easy to read at a glance

## Tech Stack

- Go (standard library only — `net/http`, `time`, `fmt`)

## License

MIT
