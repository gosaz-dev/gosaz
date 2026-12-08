package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Backtick and fence literals are spelled with hex escapes to keep the
// test fixtures explicit about which characters they contain.
const (
	bt    = "\x60"
	fence = "\x60\x60\x60"
)

func writeFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func checkFixture(t *testing.T, root string) []problem {
	t.Helper()
	_, problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	return problems
}

func TestValidRelativeLinkPasses(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\nSee [guide](docs/guide.md).\n")
	writeFixture(t, root, "docs/guide.md", "# Guide\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestLocalWorkingNotesDoNotEnterPublicDocumentationCheck(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Public docs\n")
	for _, rel := range []string{
		"docs/design/tasks/module-at-root.md",
		"docs/design/admin-ui-tasks.md",
		"docs/design/backend-tasks.md",
		"docs/design/backend-handoff.md",
	} {
		writeFixture(t, root, rel, "[historical path](missing.md)\n")
	}
	writeFixture(t, root, "docs/design/admin-ui-system.md", "[missing public guide](missing.md)\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].file != "docs/design/admin-ui-system.md" {
		t.Fatalf("expected only the public design guide to be checked, got %v", problems)
	}
}

func TestMissingRelativeLinkReportedWithLineNumber(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\nIntro line.\nSee [gone](docs/nope.md).\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	got := problems[0]
	if got.file != "README.md" || got.line != 4 || got.target != "docs/nope.md" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestExternalAndAnchorLinksSkipped(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"[web](https://example.com/docs/guide.md)\n"+
		"[plain](http://example.com/x.md)\n"+
		"[mail](mailto:someone@example.com)\n"+
		"[anchor](#section)\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestDocsSiteRouteChecked(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n[guide](/docs/guides/models)\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].target != "/docs/guides/models" {
		t.Fatalf("expected missing site route to be reported, got %v", problems)
	}
}

func TestBacktickedPaths(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"See "+bt+"docs/MISSING.md"+bt+" for details.\n"+
		"Run "+bt+"go test ./..."+bt+" to test.\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	got := problems[0]
	if got.file != "README.md" || got.line != 3 || got.target != "docs/MISSING.md" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestBacktickedPathsMustStartAtRepositoryRoot(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"Skip "+bt+"config/config.yaml"+bt+" and "+bt+"models/post.go"+bt+".\n"+
		"Report "+bt+"docs/MISSING.md"+bt+".\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	if got := problems[0]; got.file != "README.md" || got.line != 4 || got.target != "docs/MISSING.md" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestIgnoredLineSkipped(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"[gone](docs/nope.md) <!-- doclinks:ignore -->\n"+
		"See "+bt+"docs/MISSING.md"+bt+" <!-- doclinks:ignore -->\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestFencedCodeBlocksIgnored(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		fence+"\n"+
		"[gone](docs/nope.md)\n"+
		"see "+bt+"docs/nope.md"+bt+"\n"+
		fence+"\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestFragmentStripped(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs/REVIEWING.md", "# Reviewing\n")
	writeFixture(t, root, "docs/page.md", "# Page\n\nSee [review](REVIEWING.md#acceptance-review).\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestQueryStripped(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs/guide.md", "# Guide\n")
	writeFixture(t, root, "docs/page.md", "# Page\n\nSee [guide](guide.md?x=1).\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestDirectoryLinkPasses(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\nSee [sample](examples/ecommerce/).\n")
	if err := os.MkdirAll(filepath.Join(root, "examples", "ecommerce"), 0o755); err != nil {
		t.Fatal(err)
	}
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestRunSuccessOutput(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\nSee [guide](docs/guide.md).\n")
	writeFixture(t, root, "docs/guide.md", "# Guide\n")
	var out bytes.Buffer
	code, err := run(root, &out)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if got := out.String(); got != "doclinks: 2 files, 0 missing\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestRunReportsProblems(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\nSee [gone](docs/nope.md).\n")
	var out bytes.Buffer
	code, err := run(root, &out)
	if err != nil {
		t.Fatal(err)
	}
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if got := out.String(); got != "README.md:3: missing docs/nope.md\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestCollectFilesScope(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n")
	writeFixture(t, root, "docs/top.md", "# Top\n")
	writeFixture(t, root, "docs/nested/deep.md", "# Deep\n")
	writeFixture(t, root, "skills/demo/SKILL.md", "# Skill\n")
	writeFixture(t, root, "skills/demo/references/ref.md", "# Ref\n")
	writeFixture(t, root, "skills/demo/references/notes.txt", "notes\n")
	writeFixture(t, root, "tests/README.md", "# Tests\n")
	files, err := collectFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, f := range files {
		rel, err := filepath.Rel(root, f)
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, filepath.ToSlash(rel))
	}
	got := strings.Join(rels, ",")
	want := "README.md,docs/nested/deep.md,docs/top.md,skills/demo/SKILL.md,skills/demo/references/ref.md,tests/README.md"
	if got != want {
		t.Fatalf("got files %q, want %q", got, want)
	}
}

func TestNestedDocumentationLinkReported(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs/guides/nested.md", "[gone](missing.md)\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].file != "docs/guides/nested.md" || problems[0].line != 1 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestMarkdownLinksResolveOnlyFromContainingDirectory(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Root\n")
	writeFixture(t, root, "models.md", "# Root model\n")
	writeFixture(t, root, "docs/guides/a.md", "[model](models.md)\n")
	if problems := checkFixture(t, root); len(problems) != 1 {
		t.Fatalf("expected nested link to be missing, got %v", problems)
	}
	writeFixture(t, root, "docs/guides/models.md", "# Nested model\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected nested link to pass, got %v", problems)
	}
}

func TestInvalidRootFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, _, err := check(missing); err == nil || err.Error() != "doclinks: root "+missing+" is not a directory" {
		t.Fatalf("unexpected error: %v", err)
	}
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := check(file); err == nil || err.Error() != "doclinks: root "+file+" is not a directory" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNoDocumentationFilesFails(t *testing.T) {
	root := t.TempDir()
	if _, _, err := check(root); err == nil || err.Error() != "doclinks: no documentation files found under "+root {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReferenceDefinitionsChecked(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "[guide]: docs/missing.md \"Guide\"\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].file != "README.md" || problems[0].line != 1 || problems[0].target != "docs/missing.md" {
		t.Fatalf("unexpected problems: %v", problems)
	}
	writeFixture(t, root, "docs/missing.md", "# Guide\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected valid reference definition to pass, got %v", problems)
	}
}

func TestBacktickedDirectoriesChecked(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "Missing "+bt+"docs/missing-dir/"+bt+".\nValid "+bt+"gosaz/orm/"+bt+".\nIgnore "+bt+"go test ./..."+bt+".\n")
	if err := os.MkdirAll(filepath.Join(root, "gosaz", "orm"), 0o755); err != nil {
		t.Fatal(err)
	}
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].line != 1 || problems[0].target != "docs/missing-dir/" {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

func TestImageWrappedLinkOuterDestinationChecked(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"[![License](img/license.png)](LICENSE)\n")
	writeFixture(t, root, "img/license.png", "image data\n")

	// Outer destination LICENSE does not exist yet; must be reported as missing
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem for missing outer link, got %v", problems)
	}
	if got := problems[0]; got.file != "README.md" || got.line != 3 || got.target != "LICENSE" {
		t.Fatalf("unexpected problem: %v", got)
	}

	// After LICENSE is created, both destinations exist and pass
	writeFixture(t, root, "LICENSE", "MIT License\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected 0 problems after creating LICENSE, got %v", problems)
	}
}

func TestFootnoteDefinitionsExcludedFromLinkReferences(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"Statement referencing footnote.[^1]\n\n"+
		"[^1]: explanatory text\n"+
		"[^note]: This is another note.\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems for footnote definitions, got %v", problems)
	}
}

func TestFencesLongerThanThreeBackticksOrTildes(t *testing.T) {
	root := t.TempDir()
	sixTicks := strings.Repeat(bt, 6)
	writeFixture(t, root, "README.md", "# Title\n\n"+
		sixTicks+"markdown\n"+
		"```go\n"+
		"[gone](docs/nope.md)\n"+
		"```\n"+
		sixTicks+"\n"+
		"~~~~\n"+
		"[gone2](docs/nope2.md)\n"+
		"~~~~\n"+
		"See [after](docs/after.md).\n")

	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].file != "README.md" || problems[0].line != 11 || problems[0].target != "docs/after.md" {
		t.Fatalf("expected 1 problem for link after closed fence, got %v", problems)
	}
}

func TestURISchemeDetectionCaseInsensitiveAndNonFileSkipped(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"[web](HTTPS://example.com/guide.md)\n"+
		"[call](tel:+1234567890)\n"+
		"[files](ftp://example.com/archive.zip)\n"+
		"[inline](data:text/plain;base64,SGVsbG8=)\n"+
		"[chat](irc://irc.libera.chat/channel)\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems for non-file URI schemes, got %v", problems)
	}
}

func TestPercentEncodedLocalLinksDecoded(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"See [guide](docs/a%20b.md).\n"+
		"See [literal](docs/100%25real.md).\n"+
		"See [fallback](docs/invalid%zz.md).\n")
	writeFixture(t, root, "docs/a b.md", "# Guide A B\n")
	writeFixture(t, root, "docs/100%real.md", "# Real 100%\n")
	writeFixture(t, root, "docs/invalid%zz.md", "# Invalid fallback\n")

	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems for existing decoded local links, got %v", problems)
	}

	writeFixture(t, root, "README.md", "# Title\n\n"+
		"See [guide](docs/missing%20file.md).\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].target != "docs/missing file.md" {
		t.Fatalf("expected missing decoded target, got %v", problems)
	}
}

func writeDocsSiteFixture(t *testing.T, root string) {
	t.Helper()
	writeFixture(t, root, "docs-site/docs/filtering.md", "# Filtering\n")
	writeFixture(t, root, "docs-site/docs/api/overview.md", "# REST API overview\n")
	writeFixture(t, root, "docs-site/docs/introduction.md", "---\ntitle: Introduction\nslug: /\n---\n\n# Introduction\n")
	writeFixture(t, root, "docs-site/static/img/logo.svg", "<svg/>\n")
	writeFixture(t, root, "docs-site/static/llms.txt", "llms\n")
}

func buildIndex(t *testing.T, root string) *siteIndex {
	t.Helper()
	idx, err := buildSiteIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestResolveSiteRoute(t *testing.T) {
	root := t.TempDir()
	writeDocsSiteFixture(t, root)
	idx := buildIndex(t, root)

	tests := []struct {
		name  string
		route string
		want  bool
	}{
		{"missing docs page with trailing slash", "/docs/filters/", false},
		{"existing docs page with trailing slash", "/docs/filtering/", true},
		{"existing docs page without trailing slash", "/docs/filtering", true},
		{"docs root resolves through slug", "/docs/", true},
		{"nested docs page", "/docs/api/overview", true},
		{"baseUrl-prefixed docs route", "/gosaz/docs/api/overview", true},
		{"static image", "/img/logo.svg", true},
		{"static file", "/llms.txt", true},
		{"missing static file", "/img/missing.svg", false},
		{"fragment and query stripped", "/docs/filtering/?x=1#section", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := idx.resolve(tt.route); got != tt.want {
				t.Fatalf("resolve(%q) = %v, want %v", tt.route, got, tt.want)
			}
		})
	}
}

func TestMarkdownSiteRoutesChecked(t *testing.T) {
	root := t.TempDir()
	writeDocsSiteFixture(t, root)
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"See [filtering](/docs/filtering/), [intro](/docs/), and [filters](/docs/filters/).\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	if got := problems[0]; got.file != "README.md" || got.line != 3 || got.target != "/docs/filters/" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestReferenceDefinitionSiteRouteChecked(t *testing.T) {
	root := t.TempDir()
	writeDocsSiteFixture(t, root)
	writeFixture(t, root, "README.md", "[filters]: /docs/filters/\n\nSee [filters].\n")
	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	if got := problems[0]; got.file != "README.md" || got.line != 1 || got.target != "/docs/filters/" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestDocusaurusConfigToTargetsChecked(t *testing.T) {
	root := t.TempDir()
	writeDocsSiteFixture(t, root)
	writeFixture(t, root, "README.md", "# Title\n")
	writeFixture(t, root, "docs-site/docusaurus.config.js", strings.Join([]string{
		"const config = {",                     // 1
		"  navbar: {",                          // 2
		"    items: [",                         // 3
		"      {label: 'Docs', to: '/docs/'},", // 4
		"      {label: 'Filters', to: '/docs/filters'},",        // 5
		"      {label: 'Filtering', to: \"/docs/filtering\"},",  // 6
		"      {label: 'GitHub', href: 'https://example.com'},", // 7
		"    ],",         // 8
		"  },",           // 9
		"  redirects: [", // 10
		"    {from: '/docs/old', to: '/docs/filtering/'},", // 11
		"  ],", // 12
		"};",   // 13
	}, "\n"))

	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected 1 problem, got %v", problems)
	}
	got := problems[0]
	if got.file != "docs-site/docusaurus.config.js" || got.line != 5 || got.target != "/docs/filters" {
		t.Fatalf("unexpected problem: %v", got)
	}
}

func TestEffectiveDocumentationRoutes(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  map[string]bool
	}{
		{
			name:  "relative slug resolves from the file directory",
			files: map[string]string{"api/overview.md": "---\nslug: intro\n---\n"},
			want: map[string]bool{
				"/docs/api/intro":    true,
				"/docs/api/overview": false,
				"/docs/intro":        false,
			},
		},
		{
			name:  "custom slug hides the filename route",
			files: map[string]string{"foo.md": "---\nslug: /bar\n---\n"},
			want: map[string]bool{
				"/docs/bar": true,
				"/docs/foo": false,
			},
		},
		{
			name:  "id becomes the route when slug is absent",
			files: map[string]string{"api/auth-guide.md": "---\nid: authentication\n---\n"},
			want: map[string]bool{
				"/docs/api/authentication": true,
				"/docs/api/auth-guide":     false,
			},
		},
		{
			name:  "quoted slug with an inline comment",
			files: map[string]string{"custom.md": "---\nslug: \"/custom\" # comment\n---\n"},
			want: map[string]bool{
				"/docs/custom": true,
			},
		},
		{
			name:  "unquoted slug with an inline comment",
			files: map[string]string{"custom.md": "---\nslug: /custom # comment\n---\n"},
			want: map[string]bool{
				"/docs/custom": true,
			},
		},
		{
			name:  "indented slug is ignored",
			files: map[string]string{"page.md": "---\nmeta:\n  slug: /other\n---\n"},
			want: map[string]bool{
				"/docs/page":  true,
				"/docs/other": false,
			},
		},
		{
			name:  "empty slug is ignored",
			files: map[string]string{"page.md": "---\nslug:\n---\n"},
			want: map[string]bool{
				"/docs/page": true,
				"/docs/":     false,
			},
		},
		{
			name:  "index file collapses to its directory",
			files: map[string]string{"guides/index.md": "# Guides\n"},
			want: map[string]bool{
				"/docs/guides":       true,
				"/docs/guides/index": false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for rel, content := range tt.files {
				writeFixture(t, root, "docs-site/docs/"+rel, content)
			}
			idx := buildIndex(t, root)
			for route, want := range tt.want {
				if got := idx.resolve(route); got != want {
					t.Fatalf("resolve(%q) = %v, want %v", route, got, want)
				}
			}
		})
	}
}

func TestSrcPagesRoutes(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs-site/src/pages/about.tsx", "export default () => null\n")
	writeFixture(t, root, "docs-site/src/pages/guides/index.md", "# Guides\n")
	writeFixture(t, root, "docs-site/src/pages/index.js", "export default () => null\n")
	writeFixture(t, root, "docs-site/src/pages/_hidden.tsx", "export default () => null\n")
	writeFixture(t, root, "docs-site/src/pages/about.module.css", ".x {}\n")

	idx := buildIndex(t, root)
	for route, want := range map[string]bool{
		"/about":     true,
		"/guides":    true,
		"/":          true,
		"/_hidden":   false,
		"/index":     false,
		"/about.css": false,
	} {
		if got := idx.resolve(route); got != want {
			t.Fatalf("resolve(%q) = %v, want %v", route, got, want)
		}
	}
}

func TestStaticRoutesRequireRegularFilesAndDecodePercentEncoding(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs-site/static/img/logo.svg", "<svg/>\n")
	writeFixture(t, root, "docs-site/static/img/my logo.svg", "<svg/>\n")

	idx := buildIndex(t, root)
	for route, want := range map[string]bool{
		"/img/logo.svg":      true,
		"/img/my%20logo.svg": true,
		"/img/my logo.svg":   true,
		"/img":               false,
		"/img/":              false,
		"/":                  true,
	} {
		if got := idx.resolve(route); got != want {
			t.Fatalf("resolve(%q) = %v, want %v", route, got, want)
		}
	}
}

func TestPercentEncodedStaticMarkdownLinkPasses(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs-site/static/img/my logo.svg", "<svg/>\n")
	writeFixture(t, root, "README.md", "# Title\n\n[logo](/img/my%20logo.svg)\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestEscapeRouteReported(t *testing.T) {
	for _, link := range []string{"/../package.json", "/docs/../../README"} {
		t.Run(link, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "README.md", "# Title\n\n[escape]("+link+")\n")
			problems := checkFixture(t, root)
			if len(problems) != 1 || problems[0].target != link {
				t.Fatalf("expected %q to be reported, got %v", link, problems)
			}
		})
	}
}

func TestCheckRebuildsSiteIndexOnEveryCall(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n[new page](/docs/newpage)\n")

	problems := checkFixture(t, root)
	if len(problems) != 1 || problems[0].target != "/docs/newpage" {
		t.Fatalf("expected missing route before the page exists, got %v", problems)
	}

	writeFixture(t, root, "docs-site/docs/newpage.md", "# New page\n")
	if problems := checkFixture(t, root); len(problems) != 0 {
		t.Fatalf("expected route to resolve after adding the page, got %v", problems)
	}
}

func TestInlineCodeSpansExcludedFromMarkdownLinks(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "README.md", "# Title\n\n"+
		"Example syntax: "+bt+"[gone](docs/missing.md)"+bt+".\n"+
		"Double backtick example: "+bt+bt+"[also gone](docs/nope.md)"+bt+bt+".\n"+
		"Real backtick path: "+bt+"docs/real.md"+bt+".\n"+
		"Missing backtick path: "+bt+"docs/MISSING.md"+bt+".\n")
	writeFixture(t, root, "docs/real.md", "# Real\n")

	problems := checkFixture(t, root)
	if len(problems) != 1 {
		t.Fatalf("expected exactly 1 problem for missing backticked path, got %v", problems)
	}
	got := problems[0]
	if got.file != "README.md" || got.line != 6 || got.target != "docs/MISSING.md" {
		t.Fatalf("unexpected problem: %v", got)
	}
}
