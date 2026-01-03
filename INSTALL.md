# 安装和编译指南

## 安装Go

### macOS

#### 方式1: 使用Homebrew（推荐）
```bash
brew install go
```

#### 方式2: 下载官方安装包
1. 访问 https://golang.org/dl/
2. 下载macOS版本的安装包
3. 双击安装

### 验证安装
```bash
go version
```

应该看到类似输出：`go version go1.21.x darwin/amd64`

## 编译项目

安装Go后，在项目目录下运行：

### 编译当前平台
```bash
go mod download  # 下载依赖
go build -o parallelping main.go
```

### 编译所有平台
```bash
# Linux/macOS
./build.sh

# 或使用Makefile
make build-all

# Windows
build.bat
```

编译后的可执行文件会生成在：
- 单平台编译：当前目录的 `parallelping`（或 `parallelping.exe`）
- 多平台编译：`build/` 目录中

## 运行

```bash
# macOS/Linux（可能需要sudo）
sudo ./parallelping -i 1s -t 10s 8.8.8.8

# Windows（可能需要管理员权限）
parallelping.exe -i 1s -t 10s 8.8.8.8
```

