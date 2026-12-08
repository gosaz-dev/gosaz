package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/gosaz-dev/gosaz/internal/safepath"
	"go.yaml.in/yaml/v3"
)

const (
	maxDescriptionRunes = 1024
	versionFileRelPath  = "cli/core/version.go"
)

var fallbackVersionRe = regexp.MustCompile(`const\s+fallbackVersion\s*=\s*"([^"]+)"`)

type problem struct {
	path    string // path relative to root, slash-separated
	message string
}

func (p problem) String() string {
	return fmt.Sprintf("%s: %s", p.path, p.message)
}

type skillFrontmatter struct {
	Name          string `yaml:"name"`
	Description   string `yaml:"description"`
	License       string `yaml:"license"`
	Compatibility string `yaml:"compatibility"`
	Metadata      struct {
		Author  string `yaml:"author"`
		Version string `yaml:"version"`
	} `yaml:"metadata"`
}

type evalQuery struct {
	Query           string `json:"query"`
	ExpectedTrigger *bool  `json:"expected_trigger"`
}

// readReleaseVersion extracts fallbackVersion from cli/core/version.go and
// strips any leading "v".
func readReleaseVersion(absRoot string) (string, error) {
	versionPath := filepath.Join(absRoot, filepath.FromSlash(versionFileRelPath))
	raw, err := safepath.ReadFile(absRoot, versionPath)
	if err != nil {
		return "", fmt.Errorf("skillcheck: read %s: %w", versionFileRelPath, err)
	}
	m := fallbackVersionRe.FindSubmatch(raw)
	if m == nil {
		return "", fmt.Errorf("skillcheck: fallbackVersion not found in %s", versionFileRelPath)
	}
	v := strings.TrimPrefix(strings.TrimSpace(string(m[1])), "v")
	if v == "" {
		return "", fmt.Errorf("skillcheck: empty fallbackVersion in %s", versionFileRelPath)
	}
	return v, nil
}

// collectSkillFiles returns the sorted list of absolute SKILL.md paths to
// validate: skills/*/SKILL.md and .agents/skills/gosaz/SKILL.md.
func collectSkillFiles(absRoot string) ([]string, error) {
	info, err := os.Stat(absRoot)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("skillcheck: root %s is not a directory", absRoot)
	}

	var files []string
	seen := map[string]bool{}
	addFile := func(abs string) {
		st, err := os.Stat(abs)
		if err != nil || st.IsDir() {
			return
		}
		if !seen[abs] {
			seen[abs] = true
			files = append(files, abs)
		}
	}

	matches, err := filepath.Glob(filepath.Join(absRoot, "skills", "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	for _, m := range matches {
		addFile(m)
	}

	addFile(filepath.Join(absRoot, ".agents", "skills", "gosaz", "SKILL.md"))

	sort.Strings(files)
	return files, nil
}

func extractFrontmatter(content string) (string, bool) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || lines[0] != "---" {
		return "", false
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			return strings.Join(lines[1:i], "\n"), true
		}
	}
	return "", false
}

func checkSkill(absRoot, skillMDPath, releaseVersion string) ([]problem, error) {
	relMD, err := filepath.Rel(absRoot, skillMDPath)
	if err != nil {
		return nil, err
	}
	relMD = filepath.ToSlash(relMD)

	skillDir := filepath.Dir(skillMDPath)
	dirName := filepath.Base(skillDir)
	relDir, err := filepath.Rel(absRoot, skillDir)
	if err != nil {
		return nil, err
	}
	relDir = filepath.ToSlash(relDir)

	var problems []problem
	add := func(relPath, format string, args ...any) {
		problems = append(problems, problem{
			path:    relPath,
			message: fmt.Sprintf(format, args...),
		})
	}

	raw, err := safepath.ReadFile(absRoot, skillMDPath)
	if err != nil {
		return nil, err
	}

	fmRaw, ok := extractFrontmatter(string(raw))
	if !ok {
		add(relMD, "missing or unclosed YAML frontmatter")
	} else {
		var fm skillFrontmatter
		if err := yaml.Unmarshal([]byte(fmRaw), &fm); err != nil {
			add(relMD, "invalid YAML frontmatter: %v", err)
		} else {
			name := strings.TrimSpace(fm.Name)
			if name == "" {
				add(relMD, "missing required frontmatter key name")
			} else if name != dirName {
				add(relMD, "frontmatter name %q does not match directory name %q", name, dirName)
			}

			desc := strings.TrimSpace(fm.Description)
			descLen := utf8.RuneCountInString(desc)
			if descLen == 0 {
				add(relMD, "missing required frontmatter key description")
			} else if descLen > maxDescriptionRunes {
				add(relMD, "frontmatter description is %d characters (max %d)", descLen, maxDescriptionRunes)
			}

			if strings.TrimSpace(fm.License) == "" {
				add(relMD, "missing required frontmatter key license")
			}
			if strings.TrimSpace(fm.Compatibility) == "" {
				add(relMD, "missing required frontmatter key compatibility")
			}
			if strings.TrimSpace(fm.Metadata.Author) == "" {
				add(relMD, "missing required frontmatter key metadata.author")
			}

			ver := strings.TrimSpace(fm.Metadata.Version)
			if ver == "" {
				add(relMD, "missing required frontmatter key metadata.version")
			} else if ver != releaseVersion {
				add(relMD, "metadata.version %q does not match release version %q", ver, releaseVersion)
			}
		}
	}

	openaiPath := filepath.Join(skillDir, "agents", "openai.yaml")
	if st, err := os.Stat(openaiPath); err != nil || st.IsDir() {
		add(relDir+"/agents/openai.yaml", "missing required file")
	}

	evalPath := filepath.Join(skillDir, "eval_queries.json")
	evalRel := relDir + "/eval_queries.json"
	evalRaw, err := safepath.ReadFile(absRoot, evalPath)
	if err != nil {
		add(evalRel, "missing required file")
	} else {
		var queries []evalQuery
		if err := json.Unmarshal(evalRaw, &queries); err != nil {
			add(evalRel, "invalid JSON array: %v", err)
		} else {
			hasTrue := false
			hasFalse := false
			for i, q := range queries {
				if strings.TrimSpace(q.Query) == "" {
					add(evalRel, "entry %d missing non-empty query", i)
				}
				if q.ExpectedTrigger == nil {
					add(evalRel, "entry %d missing expected_trigger boolean", i)
					continue
				}
				if *q.ExpectedTrigger {
					hasTrue = true
				} else {
					hasFalse = true
				}
			}
			if !hasTrue {
				add(evalRel, "must contain at least one entry with expected_trigger=true")
			}
			if !hasFalse {
				add(evalRel, "must contain at least one entry with expected_trigger=false")
			}
		}
	}

	return problems, nil
}

func check(root string) (int, []problem, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return 0, nil, err
	}
	releaseVersion, err := readReleaseVersion(absRoot)
	if err != nil {
		return 0, nil, err
	}
	files, err := collectSkillFiles(absRoot)
	if err != nil {
		return 0, nil, err
	}
	if len(files) == 0 {
		return 0, nil, fmt.Errorf("skillcheck: no skill files found under %s", root)
	}

	var problems []problem
	for _, f := range files {
		found, err := checkSkill(absRoot, f, releaseVersion)
		if err != nil {
			return 0, nil, err
		}
		problems = append(problems, found...)
	}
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
	fmt.Fprintf(w, "skillcheck: %d skills, 0 problems\n", n)
	return 0, nil
}
