//go:build ignore


package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/websocket"
	"github.com/gin-gonic/gin"
	gswebsocket "github.com/gorilla/websocket"
)

// Greeter 保留模板的绑定服务，验证 mygo generate 仍正常。
type Greeter struct{}

// Greet returns a greeting for name.
func (Greeter) Greet(name string) string {
	if name == "" {
		name = "stranger"
	}
	return "Hello, " + name + "! This message comes from Go."
}

// SystemInfo describes the machine the app runs on.
type SystemInfo struct {
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	GoVersion string `json:"goVersion"`
}

// Info returns information about the system.
func (Greeter) Info() SystemInfo {
	return SystemInfo{OS: runtime.GOOS, Arch: runtime.GOARCH, GoVersion: runtime.Version()}
}

// corsMiddleware 允许任意来源：dev 模式页面 origin 是 Vite(http://localhost:5173)，
// 访问 api:// 自定义 scheme 属跨源请求，WebKit 会校验响应的 CORS 头。
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// newGinEngine 构造最小 Gin engine，模拟 Rubick 后端 API。
func newGinEngine(wsURL string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), corsMiddleware())

	// 预检请求
	r.OPTIONS("/*path", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	r.GET("/api/v1/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{"pong": time.Now().Format(time.RFC3339Nano)},
		})
	})

	r.GET("/api/v1/containers", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []gin.H{
				{"id": "abc123", "name": "rubick-web", "image": "nginx:latest", "state": "running"},
				{"id": "def456", "name": "redis", "image": "redis:7", "state": "exited"},
			},
		})
	})

	// POST 端点：验证带 body 的写请求在自定义 scheme 下正常
	r.POST("/api/v1/echo", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": body})
	})

	// 前端回传验证结果，从 Go 日志读取；同时写文件（open 启动时 stdout 不可见）
	r.POST("/api/v1/report", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": err.Error()})
			return
		}
		line := fmt.Sprintf("[REPORT] origin=%s %s=%v detail=%s\n", body["origin"], body["kind"], body["ok"], body["detail"])
		log.Print(line)
		f, err := os.OpenFile("/tmp/rubick-mygo-spike/report.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = f.WriteString(line)
			_ = f.Close()
		}
		c.JSON(http.StatusOK, gin.H{"code": 0})
	})

	// 把 WS echo 地址告诉前端（端口运行时才确定）
	r.GET("/api/v1/ws-info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"wsUrl": wsURL}})
	})

	return r
}

// startWSEcho 启动本地 loopback HTTP 服务，/ws 为 echo 端点。
// 返回给前端的绝对 ws:// URL。
func startWSEcho() string {
	up := gswebsocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true }, // 插件发起的握手 Origin 可能为空，放行
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws upgrade failed: %v", err)
			return
		}
		defer conn.Close()
		log.Printf("ws connected from %s", r.RemoteAddr)
		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if err := conn.WriteMessage(mt, append([]byte("echo: "), msg...)); err != nil {
				return
			}
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	go func() {
		if err := http.Serve(ln, mux); err != nil {
			log.Printf("ws server: %v", err)
		}
	}()
	return fmt.Sprintf("ws://%s/ws", ln.Addr())
}

func main() {
	// WebSocket 插件：页面可用带自定义 header 的 WebSocket
	mygo.Use(websocket.Plugin)

	// 本地 WS echo 服务（loopback，随机端口）
	wsURL := startWSEcho()

	// Protocol.Handle 必须在创建使用该 scheme 的窗口之前注册
	if err := mygo.Protocol.Handle("api", newGinEngine(wsURL)); err != nil {
		log.Fatalf("register api protocol: %v", err)
	}
	log.Printf("api scheme registered, ws echo at %s", wsURL)

	mygo.Bind(Greeter{})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "RubickSpike",
			Width:           960,
			Height:          640,
			MinWidth:        480,
			MinHeight:       360,
			BackgroundColor: "light-dark(#f6f7f9, #0f1115)",
			StateKey:        "main",
			URL:             "/",
		})
		_ = win
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
