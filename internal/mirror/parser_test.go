package mirror

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractLinksAnchor(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte(`<a href="/about">About</a>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	if links[0] != "/about" {
		t.Errorf("expected link '/about', got '%s'", links[0])
	}
}
func TestExtractLinksImg(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte(`<img src="/image.jpg" />`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	if links[0] != "/image.jpg" {
		t.Errorf("expected link '/image.jpg',got '%s'", links[0])
	}
}
func TestExtractLinksLink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte(`<link rel="stylesheet" href="/style.css" />`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	if links[0] != "/style.css" {
		t.Errorf("expected link '/style.css',got '%s'", links[0])
	}
}
func TestExtractLinksDeduplicated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte(`<a href="/about">About</a> <a href="/about">About</a>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	if links[0] != "/about" {
		t.Errorf("expected link '/about',got '%s'", links[0])
	}
}
func TestExtractLinksEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte(`<p>Hello World</p>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 0 {
		t.Fatalf("expected no links, got %d", len(links))
	}
}
func TestExtractLinksCSS(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "style.css")
	if err := os.WriteFile(path, []byte(`url("/images/bg.jpg")`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	if links[0] != "/images/bg.jpg" {
		t.Errorf("expected link '/images/bg.jpg', got '%s'", links[0])
	}
}
func TestExtractLinksSingleQuotes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")

	if err := os.WriteFile(path, []byte(`<a href='/about'>About</a>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}

	if links[0] != "/about" {
		t.Errorf("expected link '/about', got '%s'", links[0])
	}
}

func TestExtractLinksUnquoted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")

	if err := os.WriteFile(path, []byte(`<a href=/about>About</a>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}

	if links[0] != "/about" {
		t.Errorf("expected link '/about', got '%s'", links[0])
	}
}

func TestExtractLinksCSSUnquoted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "style.css")

	if err := os.WriteFile(path, []byte(`body { background: url(img/bg.png); }`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}

	if links[0] != "img/bg.png" {
		t.Errorf("expected link 'img/bg.png', got '%s'", links[0])
	}
}

func TestExtractLinksEntities(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")

	if err := os.WriteFile(path, []byte(`<a href="/search?a=1&amp;b=2">Search</a>`), 0644); err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %s", err)
	}

	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}

	if links[0] != "/search?a=1&b=2" {
		t.Errorf("expected link '/search?a=1&b=2', got '%s'", links[0])
	}
}
func TestExtractLinksIgnoresDataHref(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")

	content := `<a data-href="/wrong" href="/correct">About</a>`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}

	if links[0] != "/correct" {
		t.Errorf("expected '/correct', got '%s'", links[0])
	}
}
func TestExtractLinksIgnoresScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")

	if err := os.WriteFile(path, []byte(`<script src="/a.js"></script>`), 0644); err != nil {
		t.Fatal(err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(links) != 0 {
		t.Errorf("expected no links, got %v", links)
	}
}
func TestExtractLinksIgnoresLinksInsideScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	content := `<a href="real.html">real</a>
<script>
  var tpl = '<img src="' + e.thumb + '"><a href="' + e.visitUrl + '">';
</script>
<img src="pic.png">`

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"real.html", "pic.png"}
	if len(links) != len(want) {
		t.Fatalf("expected %v, got %v", want, links)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("link %d: expected %q, got %q", i, want[i], links[i])
		}
	}
}

func TestExtractLinksKeepsLinksAfterScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	content := `<script>var x = 1;</script><a href="after.html">after</a>`

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	links, err := ExtractLinks(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(links) != 1 || links[0] != "after.html" {
		t.Fatalf("expected [after.html], got %v", links)
	}
}
