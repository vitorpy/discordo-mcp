package consts

import (
	"os"
	"path/filepath"
	"sync"
)

const (
	Name    = "discordo-mcp"
	Version = "0.1.0"
)

var cacheDir = sync.OnceValue(func() string {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		userCacheDir = os.TempDir()
	}
	return filepath.Join(userCacheDir, Name)
})

func CacheDir() string {
	return cacheDir()
}
