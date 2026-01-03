# ParallelPing

一个跨平台的并行ping工具，可以同时对多个IP地址或域名进行ping操作，并整合显示结果和统计信息。

## 功能特性

- ✅ 支持Windows、Linux、macOS三个平台
- ✅ 同时ping多个IP地址或域名（最多6个）
- ✅ 同步发送ping报文
- ✅ 实时显示每次ping的结果（包含时间戳、序号、响应时间）
- ✅ 并行显示多个地址的ping结果（同一序列号的结果在同一行显示）
- ✅ 自动结束后显示统计信息（发送/接收/丢失包数、最小/最大/平均RTT）
- ✅ 支持自定义ping间隔、数据包大小、持续时间等参数
- ✅ 支持Ctrl+C中断，并显示统计信息
- ✅ 支持阈值设置，超过阈值的RTT会高亮显示
- ✅ 支持颜色高亮显示（timeout显示为红色，超过阈值显示为橘黄色）

## 安装

### 从源代码编译

1. **安装Go**: 确保已安装Go 1.21或更高版本
   - macOS: `brew install go` 或从 https://golang.org/dl/ 下载
   - Linux: 使用包管理器安装或从官网下载
   - Windows: 从 https://golang.org/dl/ 下载安装包
   - 验证: `go version`

2. 克隆或下载此项目

3. 安装依赖并整理模块：
   ```bash
   go mod tidy
   ```
   （这会自动下载依赖并生成 `go.sum` 文件）

4. 编译：
   ```bash
   # 方式1: 使用Makefile（推荐，Linux/macOS）
   make build-all    # 编译所有平台
   make build        # 只编译当前平台
   
   # 方式2: 使用构建脚本
   ./build.sh        # Linux/macOS
   build.bat         # Windows
   
   # 方式3: 直接使用go命令
   go build -o parallelping main.go  # 当前平台
   ```

> 注意：运行构建脚本后，会自动创建 `build/` 目录，编译后的可执行文件将位于该目录中。

### 可执行文件说明

编译后的可执行文件位于 `build/` 目录中，各文件适用的平台如下：

| 文件名 | 适用平台 | 架构 |
|--------|---------|------|
| `parallelping-linux-amd64` | Linux | x86_64 (64位) |
| `parallelping-linux-arm64` | Linux | ARM64 |
| `parallelping-darwin-amd64` | macOS | Intel (x86_64) |
| `parallelping-darwin-arm64` | macOS | Apple Silicon (M1/M2/M3等) |
| `parallelping-windows-amd64.exe` | Windows | x86_64 (64位) |
| `parallelping-windows-arm64.exe` | Windows | ARM64 |

**使用说明**：
- Linux/macOS: 使用 `chmod +x` 添加执行权限，然后直接运行
- Windows: 直接双击运行，或在命令行中运行（需要管理员权限）

### 权限要求

- **Linux**: 需要root权限运行（因为使用原始ICMP socket）
- **Windows**: 通常需要管理员权限
- **macOS**: 通常需要管理员权限

## 使用方法

### 基本用法

```bash
# Ping单个地址
./parallelping 8.8.8.8

# Ping多个地址
./parallelping 8.8.8.8 1.1.1.1 google.com

# 使用参数
./parallelping -i 1s -s 64 -t 30s 8.8.8.8 1.1.1.1
```

### 参数说明

- `-i <duration>`: Ping报文间隔（默认: 1s，范围: 0.1s-10s）
- `-s <size>`: Ping报文大小，单位：字节（默认: 56）
- `-t <duration>`: Ping持续时间（默认: 10s）
- `--threshold <values>`: 阈值设置（可选），单位为毫秒，逗号分隔，对应每个target的阈值。例如：`--threshold 0,0,10,0,5` 表示第3个target的阈值是10ms，第5个target的阈值是5ms。当RTT超过阈值时会以橘黄色显示
- `target1 [target2] ... [target6]`: 要ping的目标地址（IP或域名），最多6个

注意：
- timeout时间与ping间隔相同，以实现多个地址结果的同步显示
- 在Windows PowerShell中使用`--threshold`参数时，请使用引号包裹参数值，例如：`--threshold "72,114,0,0,10"` 或使用等号语法：`--threshold=72,114,0,0,10`

### 示例

```bash
# Ping两个地址，间隔1秒，数据包64字节，持续30秒
./parallelping -i 1s -s 64 -t 30s 8.8.8.8 1.1.1.1

# Ping三个域名，间隔0.5秒，持续60秒
./parallelping -i 0.5s -t 60s google.com baidu.com github.com

# 快速ping，间隔0.1秒
./parallelping -i 0.1s -t 10s 192.168.1.1

# 使用阈值参数（Linux/macOS）
./parallelping --threshold 0,0,10,0,5 -i 1s -t 10s 8.8.8.8 1.1.1.1 114.114.114.114 192.168.1.1 192.168.1.220

# 使用阈值参数（Windows PowerShell）
.\parallelping-windows-amd64.exe --threshold "72,114,0,0,10" -i 0.2s -t 10s 8.8.8.8 1.1.1.1 114.114.114.114 192.168.1.1 192.168.1.220
```

### 输出示例

```
Parallel Ping Tool
Targets: [8.8.8.8 1.1.1.1]
Interval: 1s, Timeout: 1s, Size: 56 bytes, Duration: 10s

[15:04:05.123] seq=0 8.8.8.8 time=25.34ms 1.1.1.1 time=30.12ms
[15:04:06.124] seq=1 8.8.8.8 time=26.78ms 1.1.1.1 timeout
[15:04:07.125] seq=2 8.8.8.8 time=24.12ms 1.1.1.1 time=29.45ms
...

--- Ping Statistics ---

8.8.8.8:
  Packets: Sent = 10, Received = 10, Lost = 0 (0.0% loss)
  Round-trip times:
    Min = 24.12ms, Max = 28.90ms, Avg = 26.45ms

1.1.1.1:
  Packets: Sent = 10, Received = 9, Lost = 1 (10.0% loss)
  Round-trip times:
    Min = 28.34ms, Max = 32.56ms, Avg = 30.23ms
```

**颜色说明**（在支持ANSI颜色的终端中）：
- **红色粗体**：表示timeout（超时）
- **橘黄色粗体**：表示RTT超过设定的阈值

## Windows平台特别说明

### ⚠️ 颜色显示限制

**传统Windows CMD不支持ANSI颜色显示**，在CMD中运行本程序时：
- 不会显示颜色高亮（timeout和超过阈值的结果不会有颜色标记）
- 程序会自动禁用颜色输出，避免显示乱码的ANSI转义字符

**推荐使用以下终端以获得最佳体验**：
- ✅ **PowerShell** (推荐) - 支持ANSI颜色，功能完整
- ✅ **Windows Terminal** - 现代终端，完全支持ANSI颜色
- ✅ **ConEmu** - 第三方终端，支持ANSI颜色
- ❌ **传统CMD** - 不推荐，不支持颜色显示

### PowerShell使用注意事项

在PowerShell中使用`--threshold`参数时，由于PowerShell的参数解析特性，请使用以下方式之一：

```powershell
# 方式1：使用引号包裹参数值
.\parallelping-windows-amd64.exe --threshold "72,114,0,0,10" -i 0.2s -t 10s 8.8.8.8 1.1.1.1

# 方式2：使用等号语法
.\parallelping-windows-amd64.exe --threshold=72,114,0,0,10 -i 0.2s -t 10s 8.8.8.8 1.1.1.1
```

## 技术实现

- **语言**: Go 1.21+
- **依赖**: [github.com/go-ping/ping](https://github.com/go-ping/ping)
- **并发模型**: 使用goroutine实现并行ping多个目标
- **结果同步**: 使用channel和mutex确保结果输出的线程安全
- **颜色支持**: 使用ANSI转义码实现跨平台颜色显示（Windows CMD除外）

## 限制

- 最多支持同时ping 6个目标地址
- Ping间隔必须在0.1秒到10秒之间
- 在Linux系统上需要root权限运行
- Windows传统CMD不支持颜色显示（建议使用PowerShell或Windows Terminal）

## 故障排除

### 权限错误

如果在Linux上遇到权限错误，请使用sudo运行：
```bash
sudo ./parallelping 8.8.8.8
```

### 目标无法解析

如果目标地址无法解析，请检查：
- 网络连接是否正常
- 目标地址或域名是否正确
- DNS是否正常工作

### 编译错误

如果编译时出现错误：
1. 确保Go版本 >= 1.21
2. 运行 `go mod download` 下载依赖
3. 运行 `go mod tidy` 整理依赖

### Windows颜色显示问题

如果在Windows上看不到颜色：
- 确保使用的是PowerShell、Windows Terminal或ConEmu，而不是传统CMD
- 如果使用传统CMD，颜色显示会被自动禁用（这是正常行为）
- 在PowerShell中可以运行 `$PSStyle.OutputRendering = 'Ansi'` 来确保ANSI输出被启用

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！
