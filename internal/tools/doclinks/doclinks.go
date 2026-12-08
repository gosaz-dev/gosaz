package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/gosaz-dev/gosaz/internal/safepath"
)

// problem is a single missing link target.
type problem struct {
	file   string // path relative to root, slash-separated
	line   int    // 1-based line number
	target string // cleaned link target (fragment/query stripped)
}

func (p problem) String() string {
	return fmt.Sprintf("%s:%d: missing %s", p.file, p.line, p.target)
}

var (
	referenceDefRe = regexp.MustCompile(`^\s*\[[^^\]][^\]]*\]:\s*(<[^>]+>|\S+)`)
	tickRe         = regexp.MustCompile(`\x60([^\x60]+)\x60`)
	uriSchemeRe    = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.-]*):`)
	configToRe     = regexp.MustCompile(`\bto:\s*['"]([^'"]+)['"]`)
)

var backtickSuffixes = []string{".md", ".go", ".yml", ".yaml", ".json"}

var backtickPathRoots = map[string]bool{
	"admin":     true,
	"api":       true,
	"cli":       true,
	"codegen":   true,
	"db":        true,
	"errors":    true,
	"filter":    true,
	"identity":  true,
	"internal":  true,
	"log":       true,
	"netutil":   true,
	"orm":       true,
	"registry":  true,
	"schema":    true,
	"server":    true,
	"stores":    true,
	"utils":     true,
	"validate":  true,
	"gosaz":     true,
	"docs":      true,
	"docs-site": true,
	"skills":    true,
	"tests":     true,
	"examples":  true,
	"scripts":   true,
	".agents":   true,
	".github":   true,
}

// collectFiles returns the sorted list of absolute paths to scan under root.
func collectFiles(root string) ([]string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(absRoot)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("doclinks: root %s is not a directory", root)
	}
	var files []string
	seen := map[string]bool{}
	add := func(rel string) {
		abs := filepath.Join(absRoot, filepath.FromSlash(rel))
		info, err := os.Stat(abs)
		if err != nil || info.IsDir() {
			return
		}
		if !seen[abs] {
			seen[abs] = true
			files = append(files, abs)
		}
	}
	for _, rel := range []string{
		"README.md",
		"AGENTS.md",
		"CONTRIBUTING.md",
		"SECURITY.md",
	} {
		add(rel)
	}
	for _, tree := range []string{"docs", "docs-site/docs", "skills", ".agents/skills", "tests"} {
		treePath := filepath.Join(absRoot, filepath.FromSlash(tree))
		if _, err := os.Stat(treePath); os.IsNotExist(err) {
			continue
		}
		if err := filepath.WalkDir(treePath, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(absRoot, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				// DOCUMENTATION-POLICY.md keeps these historical drafts and local speckit skills untracked.
				if rel == "docs/design/tasks" || strings.HasPrefix(d.Name(), "speckit-") {
					return filepath.SkipDir
				}
				if path != treePath && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "dist" || d.Name() == "build") {
					return filepath.SkipDir
				}
				return nil
			}
			switch rel {
			case "docs/design/admin-ui-tasks.md", "docs/design/backend-tasks.md", "docs/design/backend-handoff.md":
				return nil
			}
			if strings.HasSuffix(d.Name(), ".md") {
				add(rel)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

// targetExists reports whether path exists as a file or a directory.
// Links to existing directories (for example "examples/ecommerce/")
// are valid targets, so directories count as existing.
func targetExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// siteBaseURL is the Docusaurus baseUrl configured in docs-site/docusaurus.config.js.
const siteBaseURL = "/gosaz"

// slugIndexMu guards slugIndexCache. The slug map is built once per root so a
// check run reads the docs front matter only once.
var (
	slugIndexMu    sync.Mutex
	slugIndexCache = map[string]map[string]bool{}
)

// docsSlugIndex returns the set of documentation routes declared by front
// matter `slug:` values under docs-site/docs.
func docsSlugIndex(absRoot string) map[string]bool {
	slugIndexMu.Lock()
	defer slugIndexMu.Unlock()
	if slugs, ok := slugIndexCache[absRoot]; ok {
		return slugs
	}
	slugs := map[string]bool{}
	docsDir := filepath.Join(absRoot, "docs-site", "docs")
	if info, err := os.Stat(docsDir); err == nil && info.IsDir() {
		_ = filepath.WalkDir(docsDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".md") && !strings.HasSuffix(d.Name(), ".mdx") {
				return nil
			}
			data, err := safepath.ReadFile(absRoot, path)
			if err != nil {
				return nil
			}
			if slug, ok := frontMatterSlug(data); ok {
				slugs[normalizeSitePath(slug)] = true
			}
			return nil
		})
	}
	slugIndexCache[absRoot] = slugs
	return slugs
}

// frontMatterSlug returns the `slug:` value from the leading `---` front
// matter block, if any. Other front matter is ignored.
func frontMatterSlug(data []byte) (string, bool) {
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", false
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "slug" {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"'`), true
	}
	return "", false
}

// normalizeSitePath turns a site route or slug into the path form used by the
// docs tree: no leading or trailing slash ("/docs/filters/" -> "filters").
func normalizeSitePath(route string) string {
	p := strings.TrimPrefix(strings.TrimSpace(route), "/")
	return strings.TrimSuffix(p, "/")
}

// resolveSiteRoute reports whether an absolute Docusaurus route resolves to a
// documentation page or a static file. Routes outside /docs (after stripping
// the optional baseUrl) are looked up under docs-site/static.
func resolveSiteRoute(absRoot, route string) bool {
	route = strings.TrimSpace(route)
	if i := strings.IndexAny(route, "#?"); i >= 0 {
		route = route[:i]
	}
	if !strings.HasPrefix(route, "/") || strings.HasPrefix(route, "//") {
		return true
	}
	if route == siteBaseURL {
		route = "/"
	} else if strings.HasPrefix(route, siteBaseURL+"/") {
		route = strings.TrimPrefix(route, siteBaseURL)
	}
	if route == "/docs" || strings.HasPrefix(route, "/docs/") {
		p := normalizeSitePath(strings.TrimPrefix(route, "/docs"))
		return docsPageExists(absRoot, p)
	}
	staticPath := strings.TrimPrefix(route, "/")
	if staticPath == "" {
		return true
	}
	return targetExists(filepath.Join(absRoot, "docs-site", "static", filepath.FromSlash(staticPath)))
}

// docsPageExists reports whether path p is a documentation page, either as a
// markdown file (or its index) or through a front matter slug.
func docsPageExists(absRoot, p string) bool {
	docsDir := filepath.Join(absRoot, "docs-site", "docs")
	var candidates []string
	if p == "" {
		candidates = []string{
			filepath.Join(docsDir, "index.md"),
			filepath.Join(docsDir, "index.mdx"),
		}
	} else {
		base := filepath.Join(docsDir, filepath.FromSlash(p))
		candidates = []string{
			base + ".md",
			base + ".mdx",
			filepath.Join(base, "index.md"),
			filepath.Join(base, "index.mdx"),
		}
	}
	for _, candidate := range candidates {
		if targetExists(candidate) {
			return true
		}
	}
	return docsSlugIndex(absRoot)[p]
}

// cleanLinkTarget normalizes a markdown link target. absolute reports a
// site-absolute route that resolveSiteRoute must check. It reports false for
// targets the checker must skip (external URLs, anchors, empty targets).
func cleanLinkTarget(raw string) (target string, absolute bool, ok bool) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return "", false, false
	}
	if strings.HasPrefix(t, "<") {
		if i := strings.Index(t, ">"); i >= 0 {
			t = t[1:i]
		}
	} else if fields := strings.Fields(t); len(fields) > 0 {
		t = fields[0]
	}
	if m := uriSchemeRe.FindStringSubmatch(t); m != nil {
		scheme := strings.ToLower(m[1])
		if scheme != "file" {
			return "", false, false
		}
		t = t[len(m[0]):]
		t = strings.TrimPrefix(t, "//")
	}
	if strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") {
		return "", false, false
	}
	if strings.HasPrefix(t, "/") {
		return t, true, true
	}
	if i := strings.Index(t, "#"); i >= 0 {
		t = t[:i]
	}
	if i := strings.Index(t, "?"); i >= 0 {
		t = t[:i]
	}
	t = strings.TrimSpace(t)
	if t == "" {
		return "", false, false
	}
	if decoded, err := url.PathUnescape(t); err == nil {
		t = decoded
	}
	t = strings.TrimSpace(t)
	if t == "" {
		return "", false, false
	}
	return t, false, true
}

// backtickCandidate reports whether a backticked token looks like a
// repository file path worth checking.
func backtickCandidate(tok string) bool {
	if !strings.Contains(tok, "/") {
		return false
	}
	matched := strings.HasSuffix(tok, "/")
	for _, suffix := range backtickSuffixes {
		if strings.HasSuffix(tok, suffix) {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	if strings.ContainsAny(tok, " *<>{\x60$") {
		return false
	}
	firstSegment, _, _ := strings.Cut(tok, "/")
	return backtickPathRoots[firstSegment]
}

func parseFenceOpen(line string) (char rune, length int, ok bool) {
	trimmed := strings.TrimLeft(line, " \t")
	if len(trimmed) < 3 {
		return 0, 0, false
	}
	r := rune(trimmed[0])
	if r != '`' && r != '~' {
		return 0, 0, false
	}
	k := 0
	for k < len(trimmed) && rune(trimmed[k]) == r {
		k++
	}
	if k < 3 {
		return 0, 0, false
	}
	if r == '`' && strings.ContainsRune(trimmed[k:], '`') {
		return 0, 0, false
	}
	return r, k, true
}

func isFenceClose(line string, openChar rune, openLen int) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < openLen {
		return false
	}
	for _, r := range trimmed {
		if r != openChar {
			return false
		}
	}
	return true
}

func maskCodeSpans(s string) string {
	b := []byte(s)
	n := len(b)
	i := 0
	for i < n {
		if b[i] == '`' {
			start := i
			for i < n && b[i] == '`' {
				i++
			}
			tickCount := i - start

			found := false
			j := i
			for j < n {
				if b[j] == '`' {
					closeStart := j
					for j < n && b[j] == '`' {
						j++
					}
					closeCount := j - closeStart
					if closeCount == tickCount {
						for k := start; k < j; k++ {
							b[k] = ' '
						}
						i = j
						found = true
						break
					}
				} else {
					j++
				}
			}
			if !found {
				i = start + tickCount
			}
		} else {
			i++
		}
	}
	return string(b)
}

func parseLinkDestination(s string) (string, int, bool) {
	if len(s) < 2 || s[0] != '(' {
		return "", 0, false
	}
	parenDepth := 0
	inQuotes := false
	var quoteChar byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i > 0 && s[i-1] == '\\' {
			continue
		}
		if inQuotes {
			if c == quoteChar {
				inQuotes = false
			}
			continue
		}
		if c == '"' || c == '\'' {
			inQuotes = true
			quoteChar = c
			continue
		}
		if c == '(' {
			parenDepth++
		} else if c == ')' {
			parenDepth--
			if parenDepth == 0 {
				return s[1:i], i + 1, true
			}
		}
	}
	return "", 0, false
}

func extractLinks(line string) []string {
	var links []string
	var stack []int

	isEscaped := func(i int) bool {
		count := 0
		for k := i - 1; k >= 0 && line[k] == '\\'; k-- {
			count++
		}
		return count%2 == 1
	}

	i := 0
	n := len(line)
	for i < n {
		if isEscaped(i) {
			i++
			continue
		}
		c := line[i]
		if c == '[' {
			stack = append(stack, i)
			i++
		} else if c == ']' && len(stack) > 0 {
			stack = stack[:len(stack)-1]
			if i+1 < n && line[i+1] == '(' {
				dest, endOffset, ok := parseLinkDestination(line[i+1:])
				if ok {
					links = append(links, dest)
					i = i + 1 + endOffset
					continue
				}
			}
			i++
		} else {
			i++
		}
	}
	return links
}

// resolveTarget reports whether a cleaned markdown target exists. Site
// absolute routes resolve against the Docusaurus site; relative targets
// resolve against the containing directory.
func resolveTarget(absRoot, dir, target string, absolute bool) bool {
	if absolute {
		return resolveSiteRoute(absRoot, target)
	}
	return targetExists(filepath.Join(dir, filepath.FromSlash(target)))
}

// checkFile scans a single file for missing link targets.
func checkFile(absRoot, absPath string) ([]problem, error) {
	data, err := safepath.ReadFile(absRoot, absPath)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)
	dir := filepath.Dir(absPath)
	var problems []problem
	var fenceChar rune
	var fenceLen int
	for i, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "<!-- doclinks:ignore -->") {
			continue
		}
		if fenceLen > 0 {
			if isFenceClose(line, fenceChar, fenceLen) {
				fenceChar = 0
				fenceLen = 0
			}
			continue
		}
		if char, length, ok := parseFenceOpen(line); ok {
			fenceChar = char
			fenceLen = length
			continue
		}
		lineno := i + 1
		lineForLinks := maskCodeSpans(line)
		for _, raw := range extractLinks(lineForLinks) {
			target, absolute, ok := cleanLinkTarget(raw)
			if !ok {
				continue
			}
			if !resolveTarget(absRoot, dir, target, absolute) {
				problems = append(problems, problem{file: rel, line: lineno, target: target})
			}
		}
		if m := referenceDefRe.FindStringSubmatch(line); m != nil {
			target, absolute, ok := cleanLinkTarget(m[1])
			if ok && !resolveTarget(absRoot, dir, target, absolute) {
				problems = append(problems, problem{file: rel, line: lineno, target: target})
			}
		}
		for _, m := range tickRe.FindAllStringSubmatch(line, -1) {
			tok := strings.TrimSpace(m[1])
			if !backtickCandidate(tok) {
				continue
			}
			// Markdown links are relative to their containing document, while
			// backticked repository paths conventionally start at repository root.
			if !targetExists(filepath.Join(absRoot, filepath.FromSlash(tok))) {
				problems = append(problems, problem{file: rel, line: lineno, target: tok})
			}
		}
	}
	return problems, nil
}

// checkDocusaurusConfig checks the `to:` route targets in the Docusaurus
// config (navbar, footer, and redirects). `from:` and `href:` values are not
// site routes and are skipped.
func checkDocusaurusConfig(absRoot string) ([]problem, error) {
	absPath := filepath.Join(absRoot, "docs-site", "docusaurus.config.js")
	info, err := os.Stat(absPath)
	if err != nil || info.IsDir() {
		return nil, nil
	}
	data, err := safepath.ReadFile(absRoot, absPath)
	if err != nil {
		return nil, err
	}
	const rel = "docs-site/docusaurus.config.js"
	var problems []problem
	for i, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "doclinks:ignore") {
			continue
		}
		for _, m := range configToRe.FindAllStringSubmatch(line, -1) {
			route := m[1]
			if !strings.HasPrefix(route, "/") || strings.HasPrefix(route, "//") {
				continue
			}
			if !resolveSiteRoute(absRoot, route) {
				problems = append(problems, problem{file: rel, line: i + 1, target: route})
			}
		}
	}
	return problems, nil
}

// check scans every documentation file under root and returns the missing
// link targets in deterministic (file, line) order.
func check(root string) (int, []problem, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return 0, nil, err
	}
	files, err := collectFiles(absRoot)
	if err != nil {
		return 0, nil, err
	}
	if len(files) == 0 {
		return 0, nil, fmt.Errorf("doclinks: no documentation files found under %s", root)
	}
	var problems []problem
	for _, f := range files {
		found, err := checkFile(absRoot, f)
		if err != nil {
			return 0, nil, err
		}
		problems = append(problems, found...)
	}
	configProblems, err := checkDocusaurusConfig(absRoot)
	if err != nil {
		return 0, nil, err
	}
	problems = append(problems, configProblems...)
	sort.Slice(problems, func(i, j int) bool {
		if problems[i].file != problems[j].file {
			return problems[i].file < problems[j].file
		}
		if problems[i].line != problems[j].line {
			return problems[i].line < problems[j].line
		}
		return problems[i].target < problems[j].target
	})
	return len(files), problems, nil
}

func run(root string, w io.Writer) (int, error) {
	n, problems, err := check(root)
	if err != nil {
		return 2, err
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(w, p.String())
		}
		return 1, nil
	}
	fmt.Fprintf(w, "doclinks: %d files, 0 missing\n", n)
	return 0, nil
}
