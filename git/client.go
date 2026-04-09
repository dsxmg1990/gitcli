package gitea

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

// doRequest 保持原有 Forgejo/Gitea 的请求头风格不变。
func doRequest(method, url, token string, body []byte) ([]byte, int, error) {
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "token " + token,
	}
	return doRequestWithHeaders(method, url, headers, body)
}

func doRequestWithHeaders(method, url string, headers map[string]string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, 0, fmt.Errorf("构建请求失败: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("读取响应失败: %v", err)
	}

	return data, resp.StatusCode, nil
}
