package main

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gosaz-dev/gosaz/internal/safepath"
)

// siteIndex holds every route Docusaurus serves for a docs site: effective
// documentation routes, src/pages routes, and regular files under static.
// It is built once per check() call so callers never see stale results.
type siteIndex struct {
	absRoot string
	docs    map[string]bool // route relative to docs-site/docs, no slashes
	pages   map[string]bool // route relative to docs-site/src/pages
	static  map[string]bool // regular file relative to docs-site/static
}

// buildSiteIndex indexes the docs site under absRoot. A missing docs-site
// tree is treated as an empty site; any other filesystem error is returned.
func buildSiteIndex(absRoot string) (*siteIndex, error) {
	idx := &siteIndex{
		absRoot: absRoot,
		docs:    map[string]bool{},
		pages:   map[string]bool{},
		static:  map[string]bool{},
	}
	if err := idx.indexDocs(); err != nil {
		return nil, err
	}
	if err := idx.indexPages(); err != nil {
		return nil, err
	}
	if err := idx.indexStatic(); err != nil {
		return nil, err
	}
	return idx, nil
}

// indexDocs walks docs-site/docs once and records each file's effective route,
// matching Docusaurus: a top-level slug wins, then id, then the file path.
func (s *siteIndex) indexDocs() error {
	docsDir := filepath.Join(s.absRoot, "docs-site", "docs")
	ok, err := optionalDir(docsDir)
	if err != nil || !ok {
		return err
	}
	return filepath.WalkDir(docsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !isMarkdownFile(d.Name()) {
			return nil
		}
		data, err := safepath.ReadFile(s.absRoot, p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(docsDir, p)
		if err != nil {
			return err
		}
		s.docs[docRoute(filepath.ToSlash(rel), data)] = true
		return nil
	})
}

// indexPages walks docs-site/src/pages and records the routes of page files.
func (s *siteIndex) indexPages() error {
	pagesDir := filepath.Join(s.absRoot, "docs-site", "src", "pages")
	ok, err := optionalDir(pagesDir)
	if err != nil || !ok {
		return err
	}
	return filepath.WalkDir(pagesDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), "_") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		switch strings.ToLower(path.Ext(d.Name())) {
		case ".js", ".jsx", ".ts", ".tsx", ".md", ".mdx":
		default:
			return nil
		}
		rel, err := filepath.Rel(pagesDir, p)
		if err != nil {
			return err
		}
		route := strings.TrimSuffix(filepath.ToSlash(rel), path.Ext(rel))
		if path.Base(route) == "index" {
			route = path.Dir(route)
			if route == "." {
				route = ""
			}
		}
		s.pages[route] = true
		return nil
	})
}

// indexStatic records regular files under docs-site/static. Directories are
// not routes: the built site only serves files.
func (s *siteIndex) indexStatic() error {
	staticDir := filepath.Join(s.absRoot, "docs-site", "static")
	ok, err := optionalDir(staticDir)
	if err != nil || !ok {
		return err
	}
	return filepath.WalkDir(staticDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(staticDir, p)
		if err != nil {
			return err
		}
		s.static[filepath.ToSlash(rel)] = true
		return nil
	})
}

// resolve reports whether route is served by the docs site.
func (s *siteIndex) resolve(route string) bool {
	norm, ok := normalizeSiteRoute(route)
	if !ok {
		return false
	}
	if norm == "/" {
		return true
	}
	if norm == "/docs" || strings.HasPrefix(norm, "/docs/") {
		return s.docs[strings.Trim(strings.TrimPrefix(norm, "/docs"), "/")]
	}
	p := strings.TrimPrefix(norm, "/")
	return s.pages[p] || s.static[p]
}

// normalizeSiteRoute turns a site route into a cleaned absolute path. It
// rejects routes that escape the site root with ".." segments.
func normalizeSiteRoute(route string) (string, bool) {
	route = strings.TrimSpace(route)
	if i := strings.IndexAny(route, "#?"); i >= 0 {
		route = route[:i]
	}
	if decoded, err := url.PathUnescape(route); err == nil {
		route = decoded
	}
	if route == "" {
		return "/", true
	}
	if !strings.HasPrefix(route, "/") || strings.HasPrefix(route, "//") {
		return "", false
	}
	if route == siteBaseURL || route == siteBaseURL+"/" {
		route = "/"
	} else if strings.HasPrefix(route, siteBaseURL+"/") {
		route = strings.TrimPrefix(route, siteBaseURL)
	}
	for _, segment := range strings.Split(route, "/") {
		if segment == ".." {
			return "", false
		}
	}
	cleaned := path.Clean(route)
	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}
	return cleaned, true
}

// docRoute computes the effective route for one documentation file.
func docRoute(rel string, data []byte) string {
	route := collapseIndexRoute(strings.TrimSuffix(rel, path.Ext(rel)))
	values := frontMatterValues(data)
	if slug, ok := values["slug"]; ok {
		if strings.HasPrefix(slug, "/") {
			route = strings.TrimPrefix(slug, "/")
		} else {
			route = path.Join(path.Dir(rel), slug)
		}
	} else if id, ok := values["id"]; ok {
		route = path.Join(path.Dir(rel), id)
	}
	return cleanDocRoute(route)
}

func collapseIndexRoute(route string) string {
	if route == "index" {
		return ""
	}
	return strings.TrimSuffix(route, "/index")
}

func cleanDocRoute(route string) string {
	cleaned := path.Clean("/" + strings.TrimSpace(route))
	return strings.Trim(strings.TrimPrefix(cleaned, "/"), "/")
}

// frontMatterValues returns the non-empty top-level slug and id values from
// the leading `---` block. Indented keys, quotes, and inline comments are
// handled per YAML conventions used by Docusaurus front matter.
func frontMatterValues(data []byte) map[string]string {
	values := map[string]string{}
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return values
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		key, raw, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key != "slug" && key != "id" {
			continue
		}
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if value[0] == '"' || value[0] == '\'' {
			quote := value[0]
			if end := strings.IndexByte(value[1:], quote); end >= 0 {
				value = value[1 : 1+end]
			} else {
				value = value[1:]
			}
		} else {
			value = strings.TrimSpace(stripYAMLComment(value))
		}
		if value == "" {
			continue
		}
		values[key] = value
	}
	return values
}

func stripYAMLComment(value string) string {
	for i := 0; i < len(value); i++ {
		if value[i] == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
			return value[:i]
		}
	}
	return value
}

func optionalDir(p string) (bool, error) {
	info, err := os.Stat(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".mdx")
}
