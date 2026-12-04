package downloader

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"strings"
	"sync"
)

// DownloadAll downloads all urls concurrently, one goroutine per url, for the
// -i flag.
//
// Each download gets its own copy of baseCfg with URL set to that url. Every
// file keeps the name from its own url; when two urls have the same file
// name, the next ones are saved as name.1, name.2 and so on, like wget. The
// output of each download is kept aside and written to baseCfg.Out as one
// block once that download finishes, so concurrent downloads never mix their
// lines.
//
// Parameters:
//   - urls: The URLs to download.
//   - baseCfg: The settings shared by every download (OutputDir, RateLimit, Out).
//
// Returns:
//   - One error per url, in the same order as urls (nil if that download
//     succeeded).
func DownloadAll(urls []string, baseCfg DownloadConfig) []error {
	errs := make([]error, len(urls))
	var wg sync.WaitGroup
	var printing sync.Mutex
	seen := make(map[string]int)

	for i, link := range urls {
		// The name DownloadFile gives this file: the last part of the url
		// path, or index.html for "/" (the same rule as in DownloadFile).
		name := "index.html"
		if parsedURL, err := url.Parse(link); err == nil {
			base := path.Base(parsedURL.Path)
			if !strings.HasSuffix(parsedURL.Path, "/") && base != "." && base != "/" {
				name = base
			}
		}

		// Names are chosen here, before the goroutines start, so the first
		// url always keeps the plain name and the next ones get .1, .2.
		fileName := name
		if seen[name] > 0 {
			fileName = fmt.Sprintf("%s.%d", name, seen[name])
		}
		seen[name]++

		wg.Add(1)
		go func() {
			defer wg.Done()

			output, err := downloadOne(link, fileName, baseCfg)
			errs[i] = err

			if baseCfg.Out != nil {
				// Only one download prints at a time.
				printing.Lock()
				baseCfg.Out.Write(output)
				printing.Unlock()
			}
		}()
	}
	wg.Wait()
	return errs
}

// downloadOne downloads link as fileName and returns everything the download
// printed, instead of printing it straight away.
func downloadOne(link, fileName string, baseCfg DownloadConfig) ([]byte, error) {
	var output bytes.Buffer

	cfg := baseCfg
	cfg.URL = link
	cfg.FileName = fileName
	cfg.Out = &output

	_, err := DownloadFile(cfg)
	return output.Bytes(), err
}
