# API 接口文档

本文档详细介绍 Rubick 后端提供的所有 API 接口。

## 目录

- [接口概览](#接口概览)
- [通用规范](#通用规范)
- [基础接口](#基础接口)
- [主机管理](#主机管理)
- [容器管理](#容器管理)
- [镜像管理](#镜像管理)
- [卷管理](#卷管理)
- [网络管理](#网络管理)
- [Docker Compose](#docker-compose)
- [审计日志](#审计日志)
- [WebSocket 接口](#websocket-接口)
- [错误码](#错误码)

## 接口概览

### Base URL

```
http://localhost:8080/api/v1
```

### 认证方式

目前版本暂不需要认证，后续版本将添加 JWT Token 认证。

## 通用规范

### 请求格式

- **Content-Type**: `application/json`
- **字符编码**: UTF-8

### 响应格式

所有接口返回统一的 JSON 格式：

```json
{
  "code": 0,           // 业务状态码，0 表示成功
  "message": "success", // 状态描述
  "data": {}           // 业务数据
}
```

### 分页参数

列表接口支持分页：

| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码，从 1 开始 |
| page_size | int | 每页数量，默认 20 |

分页响应：

```json
{
  "code": 0,
  "data": {
    "list": [],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

## 基础接口

### 健康检查

```http
GET /health
```

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "healthy",
    "version": "v1.0.0",
    "build_time": "2026-03-22_10:00:00"
  }
}
```

## 主机管理

### 获取主机列表

```http
GET /hosts
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码 |
| page_size | int | 每页数量 |
| name | string | 按名称筛选 |

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "list": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "本地 Docker",
        "type": "local",
        "status": "connected",
        "created_at": "2026-03-22T08:00:00Z",
        "updated_at": "2026-03-22T08:00:00Z"
      }
    ],
    "total": 1
  }
}
```

### 创建主机

```http
POST /hosts
```

**请求体**:

```json
{
  "name": "生产服务器",
  "type": "tcp",
  "host": "192.168.1.100",
  "port": 2375,
  "tls_enabled": false
}
```

**字段说明**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 主机名称 |
| type | string | 是 | 连接类型: local/tcp/ssh |
| host | string | 条件 | TCP/SSH 主机地址 |
| port | int | 条件 | TCP/SSH 端口 |
| tls_enabled | bool | 否 | 是否启用 TLS |
| ssh_user | string | 条件 | SSH 用户名（type=ssh 时必填）|
| ssh_password | string | 条件 | SSH 密码（与 ssh_key 二选一）|
| ssh_key | string | 条件 | SSH 私钥（与 ssh_password 二选一）|

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "生产服务器",
    "type": "tcp",
    "status": "disconnected",
    "created_at": "2026-03-22T08:00:00Z"
  }
}
```

### 获取主机详情

```http
GET /hosts/:id
```

**路径参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| id | string | 主机 UUID |

### 更新主机

```http
PUT /hosts/:id
```

**请求体**: 同创建主机

### 删除主机

```http
DELETE /hosts/:id
```

### 测试主机连接

```http
POST /hosts/:id/test
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "success": true,
    "message": "连接成功",
    "docker_version": "24.0.7"
  }
}
```

## 容器管理

### 获取容器列表

```http
GET /containers?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| host_id | string | 是 | 主机 ID |
| all | bool | 否 | 是否显示已停止容器 |

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "id": "abc123def456",
      "names": ["/nginx"],
      "image": "nginx:latest",
      "image_id": "sha256:...",
      "command": "nginx -g 'daemon off;'",
      "created": 1711094400,
      "ports": [
        {
          "ip": "0.0.0.0",
          "private_port": 80,
          "public_port": 8080,
          "type": "tcp"
        }
      ],
      "labels": {
        "app": "web"
      },
      "state": "running",
      "status": "Up 2 hours",
      "host_id": "550e8400-e29b-41d4-a716-446655440000"
    }
  ]
}
```

### 创建容器

```http
POST /containers
```

**请求体**:

```json
{
  "host_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "my-nginx",
  "image": "nginx:latest",
  "cmd": ["nginx", "-g", "daemon off;"],
  "env": ["NGINX_HOST=localhost"],
  "ports": {
    "80/tcp": [{"HostPort": "8080"}]
  },
  "volumes": {
    "/data": {"bind": "/usr/share/nginx/html", "mode": "rw"}
  },
  "labels": {
    "app": "web"
  },
  "restart_policy": "always"
}
```

### 获取容器详情

```http
GET /containers/:id?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "id": "abc123def456",
    "name": "/nginx",
    "image": "nginx:latest",
    "state": {
      "status": "running",
      "running": true,
      "paused": false,
      "restarting": false,
      "oom_killed": false,
      "dead": false,
      "pid": 1234,
      "exit_code": 0,
      "error": "",
      "started_at": "2026-03-22T08:00:00Z",
      "finished_at": "0001-01-01T00:00:00Z"
    },
    "config": {
      "hostname": "abc123def456",
      "domainname": "",
      "user": "",
      "attach_stdin": false,
      "attach_stdout": true,
      "attach_stderr": true,
      "tty": false,
      "open_stdin": false,
      "stdin_once": false,
      "env": ["PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"],
      "cmd": ["nginx", "-g", "daemon off;"],
      "image": "nginx:latest",
      "volumes": null,
      "working_dir": "",
      "entrypoint": null,
      "on_build": null,
      "labels": {}
    },
    "network_settings": {
      "bridge": "",
      "sandbox_id": "...",
      "hairpin_mode": false,
      "link_local_ipv6_address": "",
      "link_local_ipv6_prefix_len": 0,
      "ports": {
        "80/tcp": [{"host_ip": "0.0.0.0", "host_port": "8080"}]
      },
      "sandbox_key": "...",
      "secondary_ip_addresses": null,
      "secondary_ipv6_addresses": null,
      "endpoint_id": "...",
      "gateway": "172.17.0.1",
      "global_ipv6_address": "",
      "global_ipv6_prefix_len": 0,
      "ip_address": "172.17.0.2",
      "ip_prefix_len": 16,
      "ipv6_gateway": "",
      "mac_address": "02:42:ac:11:00:02",
      "networks": {
        "bridge": {
          "ipam_config": null,
          "links": null,
          "aliases": null,
          "network_id": "...",
          "endpoint_id": "...",
          "gateway": "172.17.0.1",
          "ip_address": "172.17.0.2",
          "ip_prefix_len": 16,
          "ipv6_gateway": "",
          "global_ipv6_address": "",
          "global_ipv6_prefix_len": 0,
          "mac_address": "02:42:ac:11:00:02"
        }
      }
    }
  }
}
```

### 启动容器

```http
POST /containers/:id/start?host_id=:host_id
```

### 停止容器

```http
POST /containers/:id/stop?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| timeout | int | 停止前等待时间（秒），默认 10 |

### 重启容器

```http
POST /containers/:id/restart?host_id=:host_id
```

### 删除容器

```http
DELETE /containers/:id?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| force | bool | 强制删除运行中的容器 |
| volumes | bool | 同时删除关联的卷 |

### 获取容器日志

```http
GET /containers/:id/logs?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| tail | int | 返回最后 N 行，默认 100 |
| since | string | 从此时间开始（RFC3339）|
| until | string | 到此时结束（RFC3339）|
| timestamps | bool | 是否显示时间戳 |
| stdout | bool | 包含标准输出，默认 true |
| stderr | bool | 包含标准错误，默认 true |

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "logs": "2026-03-22T08:00:00Z Container started...\n2026-03-22T08:00:01Z Nginx ready..."
  }
}
```

### 获取容器统计

单次采样。CPU/内存为瞬时值；网络与块 IO 为容器启动以来的累计值，调用方可按时间差计算速率。内存已扣除缓存页（与 `docker stats` 口径一致）。

```http
GET /containers/:id/stats?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "cpu_percent": 1.25,
    "memory_usage": 10485760,
    "memory_limit": 104857600,
    "memory_percent": 10.0,
    "network_rx": 1024000,
    "network_tx": 2048000,
    "block_read": 423333888,
    "block_write": 5656576,
    "pids": 10,
    "online_cpus": 2
  }
}
```

### 执行命令

```http
POST /containers/:id/exec?host_id=:host_id
```

**请求体**:

```json
{
  "cmd": ["/bin/sh", "-c", "ls -la"],
  "tty": false,
  "stdin": false
}
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "exec_id": "exec_abc123",
    "output": "total 12\ndrwxr-xr-x 2 root root 4096 Mar 22 08:00 .\n..."
  }
}
```

## 镜像管理

### 获取镜像列表

```http
GET /images?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "id": "sha256:abc123...",
      "repo_tags": ["nginx:latest", "nginx:1.25"],
      "repo_digests": ["nginx@sha256:def456..."],
      "created": 1711094400,
      "size": 187654321,
      "virtual_size": 187654321,
      "shared_size": 0,
      "labels": {
        "maintainer": "NGINX Team"
      },
      "containers": 2
    }
  ]
}
```

### 拉取镜像

```http
POST /images/pull?host_id=:host_id
```

**请求体**:

```json
{
  "image": "nginx",
  "tag": "latest"
}
```

### 搜索镜像

```http
GET /images/search?term=nginx&host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "name": "nginx",
      "description": "Official build of Nginx.",
      "is_official": true,
      "is_automated": false,
      "star_count": 18000
    }
  ]
}
```

### 获取镜像详情

```http
GET /images/:id?host_id=:host_id
```

### 删除镜像

```http
DELETE /images/:id?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| force | bool | 强制删除 |
| noprune | bool | 不删除未标记的父镜像 |

### 标记镜像

```http
POST /images/:id/tag?host_id=:host_id
```

**请求体**:

```json
{
  "repo": "myregistry/nginx",
  "tag": "v1.0"
}
```

## 卷管理

### 获取卷列表

```http
GET /volumes?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "volumes": [
      {
        "name": "my-volume",
        "driver": "local",
        "mountpoint": "/var/lib/docker/volumes/my-volume/_data",
        "created_at": "2026-03-22T08:00:00Z",
        "labels": {},
        "scope": "local",
        "options": null,
        "usage_data": {
          "size": 1048576,
          "ref_count": 1
        }
      }
    ],
    "warnings": []
  }
}
```

### 创建卷

```http
POST /volumes?host_id=:host_id
```

**请求体**:

```json
{
  "name": "my-volume",
  "driver": "local",
  "driver_opts": {},
  "labels": {
    "app": "web"
  }
}
```

### 获取卷详情

```http
GET /volumes/:name?host_id=:host_id
```

### 删除卷

```http
DELETE /volumes/:name?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| force | bool | 强制删除 |

## 网络管理

### 获取网络列表

```http
GET /networks?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "name": "bridge",
      "id": "abc123...",
      "created": "2026-03-22T08:00:00Z",
      "scope": "local",
      "driver": "bridge",
      "enable_ipv6": false,
      "ipam": {
        "driver": "default",
        "config": [
          {
            "subnet": "172.17.0.0/16",
            "gateway": "172.17.0.1"
          }
        ]
      },
      "internal": false,
      "attachable": false,
      "ingress": false,
      "containers": {
        "container_id": {
          "name": "nginx",
          "endpoint_id": "...",
          "mac_address": "02:42:ac:11:00:02",
          "ipv4_address": "172.17.0.2/16",
          "ipv6_address": ""
        }
      },
      "options": {},
      "labels": {}
    }
  ]
}
```

### 创建网络

```http
POST /networks?host_id=:host_id
```

**请求体**:

```json
{
  "name": "my-network",
  "driver": "bridge",
  "ipam": {
    "config": [
      {
        "subnet": "172.20.0.0/16",
        "gateway": "172.20.0.1"
      }
    ]
  },
  "labels": {
    "app": "web"
  }
}
```

### 获取网络详情

```http
GET /networks/:id?host_id=:host_id
```

### 删除网络

```http
DELETE /networks/:id?host_id=:host_id
```

## Docker Compose

### 获取项目列表

```http
GET /compose/projects?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "my-project",
      "host_id": "550e8400-e29b-41d4-a716-446655440001",
      "source_type": "content",
      "status": "running",
      "created_at": "2026-03-22T08:00:00Z",
      "updated_at": "2026-03-22T08:00:00Z"
    }
  ]
}
```

### 创建项目

```http
POST /compose/projects
```

**Content 模式**:

```json
{
  "name": "my-project",
  "host_id": "550e8400-e29b-41d4-a716-446655440001",
  "source_type": "content",
  "content": "version: '3.8'\nservices:\n  web:\n    image: nginx:latest\n    ports:\n      - '8080:80'"
}
```

**Directory 模式**:

```json
{
  "name": "my-project",
  "host_id": "550e8400-e29b-41d4-a716-446655440001",
  "source_type": "directory",
  "directory": "/opt/docker-compose/my-project"
}
```

### 获取项目详情

```http
GET /compose/projects/:id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "my-project",
    "host_id": "550e8400-e29b-41d4-a716-446655440001",
    "source_type": "content",
    "content": "version: '3.8'\n...",
    "directory": "",
    "status": "running",
    "created_at": "2026-03-22T08:00:00Z",
    "updated_at": "2026-03-22T08:00:00Z"
  }
}
```

### 更新项目

```http
PUT /compose/projects/:id
```

**请求体**: 同创建项目

### 删除项目

```http
DELETE /compose/projects/:id
```

### 启动项目

```http
POST /compose/projects/:id/up
```

### 停止并删除项目

```http
POST /compose/projects/:id/down
```

**请求体**:

```json
{
  "remove_volumes": false,
  "remove_images": "",
  "remove_orphans": false
}
```

### 启动服务

```http
POST /compose/projects/:id/start
```

### 停止服务

```http
POST /compose/projects/:id/stop
```

### 重启服务

```http
POST /compose/projects/:id/restart
```

### 获取项目日志

```http
GET /compose/projects/:id/logs
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| tail | int | 返回最后 N 行 |
| timestamps | bool | 显示时间戳 |
| services | string | 指定服务名，逗号分隔 |

### 获取服务状态

```http
GET /compose/projects/:id/ps
```

**响应示例**:

```json
{
  "code": 0,
  "data": [
    {
      "name": "my-project-web-1",
      "service": "web",
      "state": "running",
      "health": "healthy",
      "ports": ["0.0.0.0:8080->80/tcp"]
    }
  ]
}
```

### 浏览目录

```http
GET /compose/browse?host_id=:host_id&path=/opt/docker
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "path": "/opt/docker",
    "items": [
      {
        "name": "my-project",
        "type": "directory",
        "size": 4096,
        "modified": "2026-03-22T08:00:00Z"
      },
      {
        "name": "docker-compose.yml",
        "type": "file",
        "size": 1024,
        "modified": "2026-03-22T08:00:00Z"
      }
    ]
  }
}
```

### 扫描 Compose 文件

```http
GET /compose/scan?host_id=:host_id&path=/opt/docker/my-project
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "found": true,
    "files": ["docker-compose.yml", "docker-compose.override.yml"],
    "services": ["web", "db", "cache"]
  }
}
```

### 上传目录

```http
POST /compose/upload?host_id=:host_id&path=/opt/docker/my-project
```

**Content-Type**: `multipart/form-data`

**表单字段**:

| 字段 | 类型 | 说明 |
|------|------|------|
| files | file[] | 要上传的文件 |

## 审计日志

### 获取审计日志

```http
GET /audit/logs
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码 |
| page_size | int | 每页数量 |
| action | string | 按操作类型筛选 |
| resource | string | 按资源类型筛选 |
| start_time | string | 开始时间（RFC3339）|
| end_time | string | 结束时间（RFC3339）|

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "list": [
      {
        "id": 1,
        "action": "container.start",
        "resource": "container",
        "resource_id": "abc123",
        "details": "{\"container_id\":\"abc123\",\"name\":\"nginx\"}",
        "ip": "192.168.1.100",
        "user_agent": "Mozilla/5.0...",
        "created_at": "2026-03-22T08:00:00Z"
      }
    ],
    "total": 100
  }
}
```

## WebSocket 接口

WebSocket 用于实时日志和交互式终端。

### 容器实时日志

```
ws://localhost:8080/api/v1/ws/containers/:id/logs?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| host_id | string | 主机 ID（必填）|
| tail | int | 起始行数 |
| timestamps | bool | 显示时间戳 |
| stdout | bool | 包含 stdout |
| stderr | bool | 包含 stderr |

**消息格式**:

服务器推送文本消息，每行日志一条消息：

```
2026-03-22T08:00:00Z Container started...
2026-03-22T08:00:01Z Nginx ready...
```

### 容器终端

```
ws://localhost:8080/api/v1/ws/containers/:id/exec?host_id=:host_id
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| host_id | string | 主机 ID（必填）|

**消息格式**:

- 客户端发送: 输入字符或控制序列
- 服务器推送: 终端输出

### Compose 实时日志

```
ws://localhost:8080/api/v1/ws/compose/:id/logs
```

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| tail | int | 起始行数 |
| timestamps | bool | 显示时间戳 |
| services | string | 指定服务名 |

### 容器资源统计流

约每秒推送一条统计（字段与 `GET /containers/:id/stats` 相同），用于监控图表。

```
ws://localhost:8080/api/v1/ws/containers/:id/stats?host_id=:host_id
```

**消息格式**:

```json
{ "type": "stats", "data": { "cpu_percent": 1.25, "memory_usage": 10485760, "...": "..." } }
{ "type": "ping" }
{ "type": "error", "content": "统计流已结束: ..." }
```

### Docker 事件流

推送容器/镜像/卷/网络的增删改事件，用于前端列表自动刷新。连接断开后客户端应退避重连。

```
ws://localhost:8080/api/v1/ws/events?host_id=:host_id
```

**消息格式**:

```json
{
  "type": "event",
  "event": {
    "type": "container",
    "action": "start",
    "actor_id": "9ff469727e1b...",
    "attributes": { "image": "nginx", "name": "web" },
    "time_nano": 1786721718478061600
  }
}
```

`type` 为 `container` / `image` / `volume` / `network`；心跳消息 `{ "type": "ping" }` 每 30 秒一条。

## 系统信息

### Docker 引擎信息

```http
GET /system/info?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "version": "29.4.0",
    "api_version": "1.54",
    "os": "OrbStack",
    "arch": "aarch64",
    "kernel_version": "7.0.14",
    "docker_root_dir": "/var/lib/docker",
    "driver": "overlay2",
    "ncpu": 10,
    "mem_total": 16820461568,
    "containers": 71,
    "containers_running": 3,
    "containers_paused": 0,
    "containers_stopped": 68,
    "images": 170
  }
}
```

### 磁盘用量

`docker system df` 聚合结果。明细列表已按占用从大到小排序。

```http
GET /system/df?host_id=:host_id
```

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "images": { "count": 140, "active": 46, "size": 57213106476, "reclaimable": 37942327030 },
    "containers": { "count": 71, "active": 3, "size": 12620598369, "reclaimable": 12620081988 },
    "volumes": { "count": 88, "active": 16, "size": 5489031415, "reclaimable": 4888922321 },
    "build_cache": { "count": 350, "active": 0, "size": 13894573388, "reclaimable": 13894573388 },
    "total_size": 89217309648,
    "image_items": [
      {
        "id": "sha256:...",
        "repo_tags": ["nginx:latest"],
        "created": 1755300000,
        "size": 1303798816,
        "shared_size": 4096,
        "in_use": true
      }
    ],
    "container_items": [
      { "id": "9ff469...", "name": "web", "image": "nginx:latest", "running": true, "size_rw": 1048576, "size_root_fs": 1303798816 }
    ],
    "volume_items": [
      { "name": "data", "driver": "local", "size": 2642598793, "in_use": false }
    ],
    "build_cache_items": [
      { "id": "abcd1234", "type": "regular", "description": "COPY . /app", "size": 1048576, "in_use": false, "last_used_at": 1755300000000 }
    ]
  }
}
```

字段说明：

| 字段 | 说明 |
|------|------|
| `*.count` | 对象总数 |
| `*.active` | 使用中数量（被引用的镜像 / 运行中的容器 / 被挂载的卷） |
| `*.size` | 占用字节数（镜像为总大小、容器为可写层、卷为数据大小） |
| `*.reclaimable` | 可回收字节数（未使用对象的占用合计） |
| `total_size` | 四类占用之和 |

## 错误码

### HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 无权限 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |
| 502 | 上游服务错误（Docker 连接失败）|

### 业务错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 资源不存在 |
| 1003 | 资源已存在 |
| 1004 | 操作不允许 |
| 2001 | Docker 连接失败 |
| 2002 | Docker 操作超时 |
| 2003 | 容器操作失败 |
| 2004 | 镜像操作失败 |
| 3001 | 数据库错误 |
| 3002 | 加密/解密失败 |
| 4001 | 内部服务器错误 |

### 错误响应示例

```json
{
  "code": 1002,
  "message": "container not found: abc123",
  "data": null
}
```

```json
{
  "code": 2001,
  "message": "failed to connect to docker: connection refused",
  "data": {
    "host_id": "550e8400-e29b-41d4-a716-446655440001"
  }
}
```
