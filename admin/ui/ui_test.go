//go:build !noadminui

package ui

import (
	"io/fs"
	"strings"
	"testing"
)

func TestDefaultBuildEmbedsAdminUI(t *testing.T) {
	fsys := GetFS()
	if fsys == nil {
		t.Fatal("GetFS() returned nil")
	}

	data, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		t.Fatalf("expected embedded admin UI index.html in default build: %v", err)
	}

	html := string(data)
	if !strings.Contains(html, `<div id="root"></div>`) {
		t.Fatalf("embedded index.html does not contain Vite root element; got:\n%s", html)
	}
	if strings.Contains(html, "noadminui") {
		t.Fatalf("embedded index.html appears to be the stub page; got:\n%s", html)
	}
}
