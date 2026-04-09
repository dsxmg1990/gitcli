package gitea

import (
	"encoding/json"
	"fmt"

	"gitcli/config"
)

// getUser 获取当前 Gitea 登录用户
//
// 功能:
//
//	调用 Gitea API `/api/v1/user` 获取当前 Token 对应的用户信息
//
// 参数:
//
//	cfg - 配置对象（包含 GiteaURL 和 Token）
//
// 返回值:
//
//	string - 当前用户名（login）
//
// 注意:
//   - 如果请求失败或返回状态码 >= 300，会直接 panic 终止程序
//   - 该函数用于内部调用，不做错误返回处理（简化调用链）
func getUser(cfg *config.Config) string {
	url := cfg.GiteaURL + "/api/v1/user"

	body, status, err := doRequest("GET", url, cfg.Token, nil)

	// 网络错误
	if err != nil {
		printInfo("错误", fmt.Sprintf("获取用户失败: %v", err))
		return ""
	}

	// 状态码异常（token 失效等）
	if status >= 300 {
		printInfo("错误", fmt.Sprintf("获取用户失败 (%d)，请检查 token", status))
		return ""
	}

	// 解析 JSON
	var u struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(body, &u); err != nil {
		printInfo("错误", "解析用户信息失败")
		return ""
	}

	return u.Login
}

// CheckAuth 校验 Gitea Token 是否有效
//
// 功能：
//   - 调用 Gitea API `/api/v1/user` 来验证 Token 是否有效
//   - 不会直接 panic，返回错误由调用方处理
//
// 参数：
//
//	cfg - 配置对象，包含 GiteaURL 和 Token
//
// 返回值：
//
//	error - 如果 Token 无效或请求失败返回非 nil
func CheckAuth(cfg *config.Config) error {
	url := cfg.GiteaURL + "/api/v1/user"

	_, status, err := doRequest("GET", url, cfg.Token, nil)
	if err != nil {
		return fmt.Errorf("连接失败: %v", err)
	}

	if status == 200 {
		return nil
	}

	if status == 401 || status == 403 {
		return fmt.Errorf("token 无效或已过期")
	}

	return fmt.Errorf("认证失败 (http %d)", status)
}
