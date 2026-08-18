package web

import (
	"adams549659584/go-proxy-bingai/common"
	"io"
	"os"
	"testing"
)

func TestWebPathMapContainsEmbeddedFiles(t *testing.T) {
	if len(WEB_PATH_MAP) == 0 {
		t.Fatal("WEB_PATH_MAP should be populated from the embedded files")
	}
	if !WEB_PATH_MAP["/web/index.html"] {
		t.Error("WEB_PATH_MAP should contain /web/index.html")
	}
	for path := range WEB_PATH_MAP {
		if len(path) == 0 || path[0] != '/' {
			t.Errorf("path %q should start with a slash", path)
		}
	}
}

func TestInitWebPathMapByFSSkipsDirectories(t *testing.T) {
	original := WEB_PATH_MAP
	t.Cleanup(func() { WEB_PATH_MAP = original })

	WEB_PATH_MAP = make(map[string]bool)
	if err := initWebPathMapByFS(); err != nil {
		t.Fatalf("initWebPathMapByFS() error = %v", err)
	}
	if WEB_PATH_MAP["/web/js"] {
		t.Error("directories should not be added to WEB_PATH_MAP")
	}
	if !WEB_PATH_MAP["/web/index.html"] {
		t.Error("files should be added to WEB_PATH_MAP")
	}
}

func TestInitWebPathMapByDir(t *testing.T) {
	originalMap := WEB_PATH_MAP
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		WEB_PATH_MAP = originalMap
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})

	// initWebPathMapByDir walks the ./web directory, which only exists at the repo root
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	WEB_PATH_MAP = make(map[string]bool)
	if err := initWebPathMapByDir(); err != nil {
		t.Fatalf("initWebPathMapByDir() error = %v", err)
	}
	if !WEB_PATH_MAP["/web/index.html"] {
		t.Errorf("WEB_PATH_MAP = %v, want it to contain /web/index.html", WEB_PATH_MAP)
	}
	if WEB_PATH_MAP["/web/js"] {
		t.Error("directories should not be added to WEB_PATH_MAP")
	}
}

func TestInitWebPathMapByDirFailsWithoutWebDir(t *testing.T) {
	originalMap := WEB_PATH_MAP
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		WEB_PATH_MAP = originalMap
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})

	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	WEB_PATH_MAP = make(map[string]bool)
	if err := initWebPathMapByDir(); err == nil {
		t.Error("initWebPathMapByDir() should fail when there is no web directory")
	}
}

func TestGetWebFSServesEmbeddedFiles(t *testing.T) {
	file, err := GetWebFS().Open("/index.html")
	if err != nil {
		t.Fatalf("Open(/index.html) error = %v", err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(content) == 0 {
		t.Error("index.html should not be empty")
	}
}

func TestGetWebFSUsesLocalDirInDebugMode(t *testing.T) {
	original := common.IS_DEBUG_MODE
	t.Cleanup(func() { common.IS_DEBUG_MODE = original })

	common.IS_DEBUG_MODE = true
	if _, err := GetWebFS().Open("/index.html"); err == nil {
		t.Error("in debug mode the file system is rooted at ./web, which does not exist inside this package")
	}
}
