package handler

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
)

// streamDockerOutput 将 Docker 操作的 JSON 流（build/pull/push）转换为 SSE 文本行输出
// 客户端通过 fetch + ReadableStream 读取
func streamDockerOutput(c *gin.Context, reader io.ReadCloser) {
	defer reader.Close()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		text := parseDockerStreamLine(line)
		if text == "" {
			continue
		}
		// 转义换行，保持单行 SSE 格式
		escaped := strings.ReplaceAll(text, "\n", "\\n")
		c.Writer.Write([]byte("data: " + escaped + "\n\n"))
		c.Writer.Flush()
	}

	if err := scanner.Err(); err != nil {
		c.Writer.Write([]byte("data: [error] 读取输出失败: " + err.Error() + "\n\n"))
		c.Writer.Flush()
	}
}

// parseDockerStreamLine 解析 Docker API 输出流的一行 JSON
func parseDockerStreamLine(line string) string {
	var msg struct {
		Stream   string `json:"stream"`
		Status   string `json:"status"`
		Progress string `json:"progress"`
		Error    string `json:"error"`
		ErrorDetail struct {
			Message string `json:"message"`
		} `json:"errorDetail"`
		Aux json.RawMessage `json:"aux"`
	}

	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		// 非 JSON 行直接输出
		return strings.TrimSpace(line)
	}

	if msg.Error != "" || msg.ErrorDetail.Message != "" {
		text := msg.Error
		if text == "" {
			text = msg.ErrorDetail.Message
		}
		return "ERROR: " + text
	}
	if msg.Stream != "" {
		return strings.TrimSuffix(msg.Stream, "\n")
	}
	if msg.Status != "" {
		if msg.Progress != "" {
			return msg.Status + " " + msg.Progress
		}
		return msg.Status
	}
	if len(msg.Aux) > 0 {
		// aux 消息（如镜像 ID）不显示
		return ""
	}
	return ""
}
