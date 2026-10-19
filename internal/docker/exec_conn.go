package docker

import (
	"context"

	"github.com/docker/docker/api/types"
	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// ExecConn 把 docker exec 的 Hijacked 连接适配成 MyGo terminal 插件的
// Options.Conn（io.ReadWriteCloser + 可选 Resize(cols, rows int) error）。
//
// 前提：ExecAttach 时 Tty=true，此时流是原始 PTY 字节流，无多路复用帧头，
// 可直接透传给终端模拟器；终端侧按键写入 Conn，容器输出从 Conn 读出。
// terminal 插件在 view 尺寸变化时通过 Resize 通知对端，这里转调
// ContainerExecResize（N0-2 实测：Docker 的 Width/Height 就是字符列数/行数，
// 不是像素）。
type ExecConn struct {
	// HijackedResponse 内含 net.Conn（Conn 字段），是真实的字节流通道
	types.HijackedResponse
	Client *client.Client
	ExecID string
	Ctx    context.Context
}

func (c *ExecConn) Read(p []byte) (int, error)  { return c.Conn.Read(p) }
func (c *ExecConn) Write(p []byte) (int, error) { return c.Conn.Write(p) }
func (c *ExecConn) Close() error                { return c.Conn.Close() }

// Resize 由 terminal 插件在 view 尺寸变化时回调。
func (c *ExecConn) Resize(cols, rows int) error {
	return c.Client.ContainerExecResize(c.Ctx, c.ExecID, containerTypes.ResizeOptions{
		Width:  uint(cols),
		Height: uint(rows),
	})
}

// NewExecConn 创建 exec（Tty=true）并返回已 attach 的 PTY 连接。
// caller 负责 Close 连接（ExecConn.Close）。resize 传播是异步链
// （view→terminal→Conn→docker→pty），调用方不应假设它同步完成。
func NewExecConn(ctx context.Context, cli *client.Client, containerID string, cmd, env []string) (*ExecConn, string, error) {
	resp, err := cli.ContainerExecCreate(ctx, containerID, containerTypes.ExecOptions{
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          true,
		Cmd:          cmd,
		Env:          env,
	})
	if err != nil {
		return nil, "", err
	}
	attach, err := cli.ContainerExecAttach(ctx, resp.ID, containerTypes.ExecAttachOptions{Tty: true})
	if err != nil {
		return nil, "", err
	}
	return &ExecConn{HijackedResponse: attach, Client: cli, ExecID: resp.ID, Ctx: ctx}, resp.ID, nil
}
