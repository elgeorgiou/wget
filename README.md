# Wget Clone

A command-line download utility written in Go that recreates selected functionalities of GNU Wget.

The project supports HTTP and HTTPS file downloads, concurrent transfers, configurable download rate limits, background logging, and recursive website mirroring with offline link conversion.

Built entirely with the Go standard library, the application follows a modular architecture with separate responsibilities for command-line processing, downloading, progress reporting, rate limiting, and website mirroring.

## Table of Contents

- [Features](#features)
- [Requirements](#requirements)
- [Getting Started](#getting-started)
- [Usage](#usage)
- [Download Examples](#download-examples)
- [Download Output](#download-output)
- [Website Mirroring](#website-mirroring)
- [Project Structure](#project-structure)
- [Architecture](#architecture)
- [Testing](#testing)
- [Makefile Commands](#makefile-commands)
- [Known Limitations](#known-limitations)
- [Contributors](#contributors)
- [License](#license)
- [References](#references)

## Features

- HTTP and HTTPS file downloads.
- Custom output filenames and destination directories.
- Download progress reporting with transferred size, percentage, transfer speed, and estimated remaining time.
- Download start and completion timestamps.
- Configurable download rate limiting.
- Background-mode logging to `wget-log`.
- Concurrent downloads from a file containing multiple URLs.
- Recursive website mirroring.
- Resource filtering by file suffix and directory path.
- Local link conversion for offline navigation.
- Error handling and HTTP response status validation.
- Unit and integration testing using Go's standard testing tools.

## Requirements

- Go 1.22 or later.
- Git, to clone the repository.
- Make (optional, for build and development commands).
- An internet connection for downloading remote resources.

The project uses only the Go standard library and requires no third-party dependencies.

## Getting Started

### Clone the Repository

```bash
git clone https://github.com/elgeorgiou/wget.git
cd wget
```

### Build the Application

```bash
make build
```

Alternatively, build directly using Go:

```bash
go build -o wget ./cmd
```

Both commands create a `wget` executable in the project root.

### Run the Application

```bash
./wget https://example.com/file.zip
```

The application can also be executed without building a separate binary:

```bash
go run ./cmd https://example.com/file.zip
```

## Usage

```text
./wget [options] <URL>
./wget [options] -i=<file>
```

Options must be specified before the positional URL. Single-file and mirror operations accept one positional URL. To download multiple URLs, use the `-i` option.

### Supported Options

| Option | Description |
|---|---|
| `-O=<filename>` | Save a single downloaded file under a custom name. |
| `-P=<directory>` | Specify the destination directory for single or multiple file downloads. |
| `-B` | Redirect download output to `wget-log` and disable progress bar rendering. |
| `--rate-limit=<rate>` | Limit the download rate in bytes per second. Supports `k` and `M` suffixes. |
| `-i=<file>` | Download URLs listed in a text file concurrently. |
| `--mirror` | Recursively download reachable website resources. |
| `-R=<suffixes>`, `--reject=<suffixes>` | Exclude comma-separated file suffixes during mirroring. |
| `-X=<paths>`, `--exclude=<paths>` | Exclude comma-separated directory paths during mirroring. |
| `--convert-links` | Rewrite references to downloaded resources for offline navigation. |
| `-h`, `--help` | Display command-line help and exit with status code `1`. |

The `--reject`, `--exclude`, and `--convert-links` options are intended for use with `--mirror`.

## Download Examples

The URLs below are illustrative and can be replaced with valid downloadable resources.

### Basic File Download

```bash
./wget https://example.com/file.zip
```

The file is saved in the current working directory using the filename derived from the URL.

URLs with an empty path or a path ending in `/` are saved as `index.html` unless a custom filename is provided.

### Custom Filename

```bash
./wget -O=archive.zip https://example.com/file.zip
```

The downloaded file is saved as `archive.zip`.

### Custom Destination Directory

```bash
./wget -P=~/Downloads/ https://example.com/file.zip
```

The destination directory is created if it does not exist. Paths beginning with `~/` are expanded to the user's home directory.

The filename and destination options can be combined:

```bash
./wget -P=~/Downloads/ -O=archive.zip https://example.com/file.zip
```

### Rate-Limited Download

```bash
./wget --rate-limit=400k https://example.com/file.zip
```

Rate limits use decimal units:

| Value | Bytes per second |
|---|---:|
| `500` | 500 |
| `200k` | 200,000 |
| `400k` | 400,000 |
| `2M` | 2,000,000 |

Rate limits must be positive integers. Invalid suffixes, non-positive values, and values that exceed the supported integer range are rejected.

Rate limiting applies independently to each download rather than to the combined bandwidth of concurrent downloads.

### Background Logging

```bash
./wget -B https://example.com/file.zip
```

The application displays:

```text
Output will be written to "wget-log".
```

Download information is redirected to a file named `wget-log` in the current working directory.

View the log using:

```bash
cat wget-log
```

This mode disables progress bar rendering. It redirects output but does not detach the application from the terminal.

### Concurrent Downloads

Create a text file named `downloads.txt` containing the URLs to download:

```text
https://example.com/file1.zip
https://example.com/file2.zip
https://example.com/image.png
```

Run:

```bash
./wget -i=downloads.txt
```

Each URL is downloaded concurrently using a separate goroutine.

URLs in the input file are separated by whitespace, allowing one or multiple URLs per line.

Download output is buffered independently and written as a complete block when the corresponding download finishes, preventing output from different downloads from interleaving.

A destination directory and rate limit can also be specified:

```bash
./wget -i=downloads.txt -P=downloads/ --rate-limit=2M
```

Each download uses its URL-derived filename. The `-O` option is not applied to concurrent downloads.

If an individual download fails, the remaining downloads continue. The application waits for all downloads to finish before reporting the first error in input order.

## Download Output

During a standard single-file download, the application reports:

- Download start time in `YYYY-MM-DD HH:MM:SS` format.
- HTTP response status.
- Content length in bytes and its approximate size in MB or GB.
- Destination filename and path.
- Download progress, transfer speed, and estimated remaining time.
- Download completion time.

Example output:

```text
start at 2026-12-06 12:00:00
sending request, awaiting response... status 200 OK
content size: 56370 [~0.06MB]
saving file to: ./image.jpg
 55.05 KiB / 55.05 KiB [================================================] 100.00% 55.05 KiB/s 0s

Downloaded [https://example.com/image.jpg]
finished at 2026-12-06 12:00:01
```

Content sizes are reported using decimal MB and GB units, while progress sizes and transfer speeds use binary KiB and MiB units.

The progress bar contains 48 characters and is updated in place during the download. Transfer speed is calculated using the downloaded bytes and elapsed time.

The progress bar is displayed during standard single-file downloads when the response provides a known, positive content length. Progress rendering is disabled in background logging and mirror modes.

Only HTTP responses with status `200 OK` are accepted for downloading.

Errors returned to the application entry point are reported to standard error with an `ERROR:` prefix and cause the application to exit with status code `1`.

## Website Mirroring

Website mirroring downloads reachable resources discovered through HTML and CSS references and stores them locally under a directory named after the website's host.

### Basic Mirroring

```bash
./wget --mirror https://example.com/
```

The crawler:

1. Validates the starting HTTP or HTTPS URL.
2. Creates a directory named after the website's host.
3. Processes pending URLs and applies resource filters.
4. Downloads resources to their resolved local paths.
5. Extracts resource references from downloaded HTML and CSS content.
6. Resolves relative references into absolute URLs.
7. Applies host restrictions and tracks visited URLs to avoid repeated downloads.
8. Continues processing discovered resources until the queue is empty.

The crawler uses a breadth-first traversal strategy and follows discovered HTTP and HTTPS links belonging to the original host.

Resource discovery supports `href` and `src` attributes in `a`, `link`, and `img` tags, as well as CSS `url()` references. Quoted and unquoted references are supported, and HTML entities are decoded during extraction.

Script elements are excluded from resource discovery.

### Local Directory Structure

The following example illustrates how website URLs are mapped to local files:

| URL path | Local path |
|---|---|
| `/` | `example.com/index.html` |
| `/about` | `example.com/about/index.html` |
| `/blog/` | `example.com/blog/index.html` |
| `/css/style.css` | `example.com/css/style.css` |
| `/images/logo.png` | `example.com/images/logo.png` |

A mirrored website may therefore have the following structure:

```text
example.com/
├── index.html
├── about/
│   └── index.html
├── blog/
│   └── index.html
├── css/
│   └── style.css
└── images/
    └── logo.png
```

URL paths are cleaned before being mapped to local files to prevent traversal outside the website directory through parent-directory segments.

### Reject File Types

Exclude resources with specific file suffixes:

```bash
./wget --mirror -R=jpg,gif https://example.com/
```

Alternatively:

```bash
./wget --mirror --reject=jpg,gif https://example.com/
```

Suffix matching is case-insensitive. Suffixes may be specified with or without a leading dot. Query strings are ignored when matching file suffixes.

### Exclude Directories

Exclude specific website directories:

```bash
./wget --mirror -X=/assets,/private https://example.com/
```

Alternatively:

```bash
./wget --mirror --exclude=/assets,/private https://example.com/
```

Directory filtering matches complete path segments. For example, excluding `/css` does not exclude `/csslib`.

Leading and trailing slashes are optional when specifying excluded directories.

### Offline Link Conversion

```bash
./wget --mirror --convert-links https://example.com/
```

After mirroring, the application processes downloaded `.html`, `.htm`, and `.css` files and rewrites references to existing local resources using relative paths.

For example:

```html
<a href="https://example.com/about.html">About</a>
```

Becomes:

```html
<a href="about.html">About</a>
```

Link conversion preserves URL fragments and removes query strings from converted references.

References to external hosts, unsupported URL schemes, and resources that were not downloaded remain unchanged.

Files whose content does not require modification are not rewritten.

To view a website mirrored from its root URL, open `example.com/index.html` in a web browser.

### Combined Mirror Options

Mirror options can be combined:

```bash
./wget --mirror --convert-links -R=gif,jpg -X=/private https://example.com/
```

Rate limiting and background logging are also supported during mirroring:

```bash
./wget --mirror --rate-limit=400k -B https://example.com/
```

The progress bar is disabled during mirroring.

The crawler continues when an individual non-root resource cannot be downloaded. Failed resource downloads are logged, while fatal errors, such as a failed root download or link conversion failure, terminate the operation.

## Project Structure

```text
wget/
├── cmd/
│   └── main.go
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   └── app_test.go
│   ├── downloader/
│   │   ├── downloader.go
│   │   ├── downloader_test.go
│   │   ├── multi.go
│   │   └── multi_test.go
│   ├── mirror/
│   │   ├── convert.go
│   │   ├── convert_test.go
│   │   ├── crawler.go
│   │   ├── crawler_test.go
│   │   ├── parser.go
│   │   ├── parser_test.go
│   │   ├── pathresolver.go
│   │   └── pathresolver_test.go
│   ├── progress/
│   │   ├── progress.go
│   │   └── progress_test.go
│   └── ratelimit/
│       ├── ratelimit.go
│       └── ratelimit_test.go
├── .gitignore
├── go.mod
├── LICENSE
├── Makefile
└── README.md
```

## Architecture

The application separates command-line coordination from download and website mirroring functionality.

| Package | Responsibility |
|---|---|
| `cmd` | Application entry point, error reporting, and process exit status. |
| `internal/app` | Command-line parsing, option validation, configuration, and operation dispatch. |
| `internal/downloader` | HTTP requests, file creation, streamed downloads, and concurrent download coordination. |
| `internal/mirror` | Website crawling, resource discovery, URL filtering, local path resolution, and offline link conversion. |
| `internal/progress` | Progress bar formatting, transfer speed calculation, and estimated remaining time. |
| `internal/ratelimit` | Reader-based transfer throttling. |

### Execution Flow

```text
Command-line arguments
         |
      cmd/main
         |
      app.Run
         |
         +-- Single download --> downloader.DownloadFile
         |
         +-- Multi-download ---> downloader.DownloadAll
         |                              |
         |                       downloader.DownloadFile
         |
         +-- Website mirror ---> mirror.Mirror
                                        |
                                 downloader.DownloadFile
```

The downloader uses the progress and rate-limiting packages when required.

The mirror package separates crawling, reference extraction, path resolution, and link conversion into dedicated files.

### Implementation Details

- **Streamed downloads:** Response bodies are read and written in chunks rather than loaded entirely into memory.
- **Concurrency:** Goroutines and `sync.WaitGroup` coordinate multiple file downloads.
- **Output synchronization:** A mutex protects shared output during concurrent downloads.
- **Rate limiting:** An `io.Reader` wrapper controls the transfer rate using cumulative bytes read and elapsed time.
- **URL normalization:** The crawler normalizes visited URL keys to reduce duplicate downloads.
- **Dependency injection:** The crawler accepts a download function, allowing its behavior to be tested independently of real network requests.
- **Standard library:** Networking, filesystem operations, concurrency, URL processing, and testing use built-in Go packages.

## Testing

The project includes unit and integration tests covering:

- Successful downloads and HTTP error responses.
- Custom filenames and destination directories.
- Downloaded file content.
- Progress reporting and timestamp formatting.
- Background logging.
- Concurrent downloads and synchronized output.
- Rate-limit validation and throttling.
- Resource reference extraction and duplicate removal.
- Website traversal and host filtering.
- File suffix and directory exclusion.
- Local path resolution and traversal protection.
- Offline link conversion.
- Command-line argument validation.

Network-dependent behavior is tested using local HTTP servers created with `net/http/httptest`. The crawler also supports injected mock download functions for isolated testing.

Temporary directories isolate generated files from the project source.

### Test Results

The project has successfully passed the following automated checks:

| Check | Command | Result |
|---|---|---|
| Unit and integration tests | `go test ./...` | Passed |
| Race detector | `go test -race ./...` | Passed |
| Static analysis | `go vet ./...` | Passed |
| Statement coverage | `make cover` | 87.1% |

All results have been verified against the current implementation and can be reproduced locally using the commands below.

### Run All Tests

```bash
make test
```

Alternatively:

```bash
go test ./...
```

### Run Tests with the Race Detector

```bash
make race
```

Alternatively:

```bash
go test -race ./...
```

The race detector helps identify unsafe concurrent access to shared memory.

### Generate Coverage

```bash
make cover
```

Alternatively:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

The coverage report displays statement coverage for individual functions and the overall project.

To display only the overall coverage:

```bash
go tool cover -func=coverage.out | tail -n 1
```

To inspect coverage visually in a browser:

```bash
go tool cover -html=coverage.out
```

### Static Analysis

```bash
make vet
```

Alternatively:

```bash
go vet ./...
```

### Format Source Code

```bash
make fmt
```

Alternatively:

```bash
gofmt -l -w .
```

### Run Development Checks

```bash
make check
```

This command formats the Go source files, runs static analysis, and executes the test suite with the race detector.

## Makefile Commands

| Command | Description |
|---|---|
| `make` | Run development checks and build the executable. |
| `make build` | Build the `wget` executable. |
| `make run ARGS="..."` | Build and run the application with the supplied arguments. |
| `make test` | Run all tests. |
| `make race` | Run all tests with the race detector. |
| `make cover` | Generate a coverage profile and display function-level coverage. |
| `make vet` | Run Go static analysis. |
| `make fmt` | Format Go source files. |
| `make check` | Run formatting, static analysis, and race-enabled tests. |
| `make clean` | Remove the executable and coverage output. |
| `make help` | Display available development commands. |

## Known Limitations

This project implements a selected subset of GNU Wget functionality rather than a complete replacement.

- Only HTTP and HTTPS downloads are supported.
- Background mode redirects output to a log file without detaching the process.
- Resource discovery uses regular expressions rather than a full HTML or CSS parser.
- JavaScript execution and dynamically generated resource discovery are not supported.
- The crawler follows discovered links on the original host, although HTTP redirects are handled by Go's default HTTP client.
- Offline navigation depends on which resources were successfully discovered and downloaded.
- Query-string variations of the same URL path may map to the same local file.
- Concurrent downloads with identical URL-derived filenames may target the same destination file.
- Existing destination files may be overwritten.
- Automatic retries and interrupted download resumption are not implemented.
- Mirrored resources are stored under the host directory in the current working directory. The `-P` and `-O` options do not override this structure.

## Contributors

- [Eleana](https://github.com/elgeorgiou)
- [Vasiliki](https://github.com/vxanthio)
- [Giota](https://github.com/Moch1xd)

## License

This project is licensed under the MIT License.

Copyright (c) 2026 elgeorgiou, vxanthio, Moch1xd.

See the [LICENSE](LICENSE) file for details.

## References

- [GNU Wget Manual](https://www.gnu.org/software/wget/manual/wget.html)
- [Go Documentation](https://go.dev/doc/)
- [Go Standard Library](https://pkg.go.dev/std)
- [Go Testing Package](https://pkg.go.dev/testing)