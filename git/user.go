package gitea

import (
	"encoding/json"
	"fmt"

	"gitcli/config"
)

// getUser 获取当前 Forgejo 登录用户。
func getUser(cfg *config.Config) string {
	url := cfg.ForgejoURL + "/api/v1/user"

	body, status, err := doRequest("GET", url, cfg.Token, nil)
	if err != nil {
		printInfo("错误", fmt.Sprintf("获取用户失败: %v", err))
		return ""
	}
	if status >= 300 {
		printInfo("错误", fmt.Sprintf("获取用户失败 (%d)，请检查 token", status))
		return ""
	}

	var u struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(body, &u); err != nil {
		printInfo("错误", "解析用户信息失败")
		return ""
	}

	return u.Login
}

// CheckAuth 校验 Forgejo token 是否有效。
func CheckAuth(cfg *config.Config) error {
	url := cfg.ForgejoURL + "/api/v1/user"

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
