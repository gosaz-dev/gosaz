package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillcheckFixtures(t *testing.T) {
	tests := []struct {
		name         string
		fixture      string
		wantCode     int
		wantContains []string
	}{
		{
			name:         "valid skill and gosaz skill ignoring speckit",
			fixture:      "valid",
			wantCode:     0,
			wantContains: []string{"skillcheck: 2 skills, 0 problems"},
		},
		{
			name:     "wrong name",
			fixture:  "wrong_name",
			wantCode: 1,
			wantContains: []string{
				`skills/sample-skill/SKILL.md: frontmatter name "mismatched-name" does not match directory name "sample-skill"`,
			},
		},
		{
			name:     "wrong version",
			fixture:  "wrong_version",
			wantCode: 1,
			wantContains: []string{
				`skills/sample-skill/SKILL.md: metadata.version "0.2" does not match release version "0.5.0"`,
			},
		},
		{
			name:     "missing eval file",
			fixture:  "missing_eval",
			wantCode: 1,
			wantContains: []string{
				`skills/sample-skill/eval_queries.json: missing required file`,
			},
		},
		{
			name:     "bad yaml",
			fixture:  "bad_yaml",
			wantCode: 1,
			wantContains: []string{
				`skills/sample-skill/SKILL.md: invalid YAML frontmatter:`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			code, err := run(filepath.Join("testdata", tc.fixture), &out)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d; output:\n%s", code, tc.wantCode, out.String())
			}
			got := out.String()
			for _, want := range tc.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("output missing %q;\ngot:\n%s", want, got)
				}
			}
		})
	}
}
