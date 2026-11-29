package mirror

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// RewriteAll rewrites the links in the mirrored site so it works offline, for
// the --convert-links flag.
//
// It walks hostDir and, in every .html, .htm and .css file, turns each link to
// a downloaded file of the mirrored host (absolute, root-relative or relative)
// into a path relative to the file that contains it. Directory links become
// their index.html. Targets are resolved with ResolveLocalPath, the same
// mapping the crawler uses to save files. Links to other hosts, mailto:,
// data:, fragment-only links and links to files that were not downloaded are
// left unchanged. Files without changes are not written again.
//
// Parameters:
//   - hostDir: The folder of the mirrored site. Its base name must be the host
//     (e.g., "www.example.com").
//
// Returns:
//   - An error if a file cannot be read or written, nil otherwise.
func RewriteAll(hostDir string) error {
	// Each pattern has four parts: the text before the link, the opening
	// quote, the link and the closing quote. Only the link is changed.
	linkPatterns := []*regexp.Regexp{
		// href="..." and src='...'
		regexp.MustCompile(`(?i)(\s(?:href|src)\s*=\s*)(["'])([^"']*)(["'])`),
		// href=... without quotes
		regexp.MustCompile(`(?i)(\s(?:href|src)\s*=\s*)()([^\s"'>]+)()`),
		// url(...) in CSS, with or without quotes
		regexp.MustCompile(`(?i)(url\(\s*)(["']?)([^"')\s]+)(["']?\s*\))`),
	}

	return filepath.Walk(hostDir, func(file string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		// Only pages and style sheets contain links.
		ext := strings.ToLower(filepath.Ext(file))
		if ext != ".html" && ext != ".htm" && ext != ".css" {
			return nil
		}
		return rewriteLinksInFile(hostDir, file, info.Mode(), linkPatterns)
	})
}

// rewriteLinksInFile changes every link in file to its local version and
// saves the file, if anything changed.
func rewriteLinksInFile(hostDir, file string, mode os.FileMode, linkPatterns []*regexp.Regexp) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	before := string(data)
	after := before
	for _, pattern := range linkPatterns {
		after = replaceLinks(after, pattern, hostDir, file)
	}

	if after == before {
		return nil
	}
	return os.WriteFile(file, []byte(after), mode)
}

// replaceLinks finds every link that matches pattern in text and changes it
// to its local version, keeping the text around the link as it was.
func replaceLinks(text string, pattern *regexp.Regexp, hostDir, file string) string {
	return pattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := pattern.FindStringSubmatch(match)
		before, openQuote, link, closeQuote := parts[1], parts[2], parts[3], parts[4]
		return before + openQuote + localLink(hostDir, file, link) + closeQuote
	})
}

// localLink returns the path from file to the saved copy of link. It returns
// link unchanged when it points to another site or to a file that was not
// downloaded.
func localLink(hostDir, file, link string) string {
	if link == "" || strings.HasPrefix(link, "#") {
		return link
	}
	parsedLink, err := url.Parse(link)
	if err != nil {
		return link
	}

	// 1. The full URL of the link, as a browser finds it from the original page.
	host := filepath.Base(hostDir)
	fileInSite, err := filepath.Rel(hostDir, file)
	if err != nil {
		return link
	}
	pageURL := &url.URL{Scheme: "http", Host: host, Path: "/" + filepath.ToSlash(fileInSite)}
	fullURL := pageURL.ResolveReference(parsedLink)
	if (fullURL.Scheme != "http" && fullURL.Scheme != "https") || fullURL.Host != host {
		return link
	}

	// 2. Where the crawler saved it. Files that were not downloaded keep their
	// original link, so absolute ones still load online.
	savedFile, err := ResolveLocalPath(hostDir, fullURL.String())
	if err != nil {
		return link
	}
	if _, err := os.Stat(savedFile); err != nil {
		return link
	}

	// 3. The path from the folder of file to the saved file. url.URL escapes
	// names with ' ', '?', '#' or ':' so the browser does not misread them.
	relativePath, err := filepath.Rel(filepath.Dir(file), savedFile)
	if err != nil {
		return link
	}
	newLink := &url.URL{Path: filepath.ToSlash(relativePath), RawFragment: parsedLink.RawFragment, Fragment: parsedLink.Fragment}
	return newLink.String()
}
