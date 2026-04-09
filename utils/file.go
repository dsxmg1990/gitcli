package utils

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// IsGitRepo 判断指定路径下是否存在 .git 目录。
func IsGitRepo(path string) bool {
	gitPath := filepath.Join(path, ".git")
	if _, err := os.Stat(gitPath); err == nil {
		return true
	}
	return false
}

// WriteFileWithPlatformLineEnding 按当前系统换行符写入文件。
func WriteFileWithPlatformLineEnding(filename, content string) error {
	if runtime.GOOS == "windows" {
		content = replaceLFtoCRLF(content)
	}
	return os.WriteFile(filename, []byte(content), 0644)
}

func replaceLFtoCRLF(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}
