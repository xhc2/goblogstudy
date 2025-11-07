# Go Project

这是一个使用Go语言开发的Web服务项目，采用标准的Go项目结构。

## 项目结构

```
go_project/
├── cmd/server/          # 主程序入口
├── internal/            # 内部包
│   ├── handlers/        # HTTP处理器
│   ├── models/          # 数据模型
│   └── services/        # 业务逻辑服务
├── pkg/                 # 可导出的包
│   └── utils/           # 工具函数
├── go.mod              # Go模块文件
└── README.md           # 项目说明
```

## 功能特性

- 基本的HTTP服务器
- RESTful API设计
- 用户管理功能
- 健康检查端点
- 标准化的响应格式

## 快速开始

### 运行项目

```bash
# 运行服务器
go run cmd/server/main.go

# 或者构建后运行
go build -o bin/server cmd/server/main.go
./bin/server
```

### API端点

- `GET /` - 首页
- `GET /health` - 健康检查

## 开发环境配置

### VSCode 配置

项目已包含VSCode的配置文件：

- `.vscode/settings.json` - 编辑器设置
- `.vscode/launch.json` - 调试配置
- `.vscode/tasks.json` - 任务配置

### 推荐的VSCode扩展

- Go (golang.go)
- Go Test Explorer
- Go Outliner
- Go Doc

## 开发指南

1. 确保已安装Go 1.19+
2. 克隆项目到本地
3. 在VSCode中打开项目
4. 安装推荐的Go扩展
5. 开始开发！

## 测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./internal/handlers
```

## 构建

```bash
# 构建可执行文件
go build -o bin/server cmd/server/main.go

# 交叉编译（Linux）
GOOS=linux GOARCH=amd64 go build -o bin/server-linux cmd/server/main.go
``` 