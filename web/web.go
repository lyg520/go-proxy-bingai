package web

import (
	"adams549659584/go-proxy-bingai/common"
	"embed"
	"io/fs"
	"net/http"
	"path/filepath"
)

//go:embed *
var webFS embed.FS

var WEB_PATH_MAP = make(map[string]bool)

func init() {
	var err error
	if common.IS_DEBUG_MODE {
		err = initWebPathMapByDir()
	} else {
		err = initWebPathMapByFS()
	}
	if err != nil {
		panic(err)
	}
}

func initWebPathMapByDir() error {
	return initWebPathMap(filepath.WalkDir, "web", "/")
}

func initWebPathMapByFS() error {
	return initWebPathMap(func(root string, fn fs.WalkDirFunc) error {
		return fs.WalkDir(webFS, root, fn)
	}, ".", "/web/")
}

// initWebPathMap 遍历 root 下所有文件，以 pathPrefix 为前缀记录访问路径
func initWebPathMap(walkDir func(root string, fn fs.WalkDirFunc) error, root string, pathPrefix string) error {
	return walkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			WEB_PATH_MAP[pathPrefix+path] = true
		}
		return nil
	})
}

func GetWebFS() http.FileSystem {
	if common.IS_DEBUG_MODE {
		return http.Dir("web")
	} else {
		return http.FS(webFS)
	}
}
