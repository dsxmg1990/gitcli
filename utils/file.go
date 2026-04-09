package utils

import (
	"os"
	"runtime"
	"strings"
)

// IsGitRepo 判断指定路径是否为 Git 仓库
//
// 参数:
//
//	path - 目标路径
//
// 返回值:
//
//	bool - 如果存在 .git 文件夹返回 true，否则 false
func IsGitRepo(path string) bool {
	if _, err := os.Stat(path + "/.git"); err == nil {
		return true
	}
	return false
}

// WriteFileWithPlatformLineEnding 写文件，并根据操作系统自动调整换行符
//
// 参数:
//
//	filename - 文件名（可带路径）
//	content  - 文件内容
//
// 返回值:
//
//	error - 写入失败返回错误，否则为 nil
//
// 说明:
//   - Windows 系统会将 LF 替换为 CRLF
//   - 其他系统保持 LF
func WriteFileWithPlatformLineEnding(filename, content string) error {
	if runtime.GOOS == "windows" {
		content = replaceLFtoCRLF(content)
	}
	return os.WriteFile(filename, []byte(content), 0644)
}

// replaceLFtoCRLF 将字符串中的 LF (\n) 替换为 CRLF (\r\n)
//
// 参数:
//
//	s - 原始字符串
//
// 返回值:
//
//	string - 替换后的字符串
//
// 注意:
//   - 目前实现直接使用 strings.ReplaceAll 更稳妥
func replaceLFtoCRLF(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}
