package web

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestInitWebPathMap(t *testing.T) {
	testFS := fstest.MapFS{
		"index.html":         {},
		"css/index.css":      {},
		"empty-dir/.gitkeep": {},
	}
	walkDir := func(root string, fn fs.WalkDirFunc) error {
		return fs.WalkDir(testFS, root, fn)
	}

	originalPathMap := WEB_PATH_MAP
	defer func() {
		WEB_PATH_MAP = originalPathMap
	}()
	WEB_PATH_MAP = make(map[string]bool)

	if err := initWebPathMap(walkDir, ".", "/web/"); err != nil {
		t.Fatalf("initWebPathMap err : %v", err)
	}

	wantPaths := []string{"/web/index.html", "/web/css/index.css", "/web/empty-dir/.gitkeep"}
	if len(WEB_PATH_MAP) != len(wantPaths) {
		t.Fatalf("WEB_PATH_MAP = %v, want %v paths", WEB_PATH_MAP, len(wantPaths))
	}
	for _, wantPath := range wantPaths {
		if !WEB_PATH_MAP[wantPath] {
			t.Errorf("WEB_PATH_MAP missing %s", wantPath)
		}
	}
}
