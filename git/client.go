package gitea

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

// doRequest 发起 HTTP 请求，返回响应内容、状态码和错误信息
//
// 参数:
//
//	method - HTTP 方法，如 "GET", "POST", "DELETE"
//	url    - 请求 URL
//	token  - Gitea 访问令牌
//	body   - 请求体，JSON 字节数组
//
// 返回值:
//
//	[]byte - 响应内容
//	int    - HTTP 状态码
//	error  - 错误信息（如网络失败）
func doRequest(method, url, token string, body []byte) ([]byte, int, error) {
	// 构建 HTTP 请求
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, 0, fmt.Errorf("构建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "token "+token)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应内容
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("读取响应失败: %v", err)
	}

	return data, resp.StatusCode, nil
}
