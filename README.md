# 高性能命令行编解码工具

一个功能强大的Go语言命令行编解码工具，支持30+种编码算法和CTF常见算法，具有高性能并发处理能力和智能算法识别功能。

## ✨ 特性

- 🚀 **高性能并发处理** - 基于Goroutines和Worker Pool的并发架构
- 🔧 **30+种算法支持** - 涵盖Base系列、密码学、编码转换等多个分类
- 🧠 **智能算法识别** - 自动尝试多种算法并按评分排序
- 🎨 **美观的输出界面** - 支持彩色表格展示和纯文本模式
- 📁 **文件处理支持** - 支持文件输入输出和批量处理
- 🔍 **CTF专用算法** - 集成栅栏密码、摩斯密码、培根密码等CTF常见算法
- 🌐 **跨平台兼容** - 支持Windows、Linux、macOS
- ⚡ **模块化设计** - 清晰的架构，易于扩展和维护

## 📦 安装

### 从源码编译

```bash
git clone https://github.com/your-repo/encode-tool.git
cd encode-tool
go build -o encode-tool cmd/main.go
```

### 直接运行

```bash
go run cmd/main.go [命令] [选项] [参数]
```

## 🚀 快速开始

### 基本用法

```bash
# 显示帮助信息
./encode-tool help

# 列出所有支持的算法
./encode-tool list

# 使用Base64编码
./encode-tool encode -a base64 "Hello World"

# 使用Base64解码
./encode-tool decode -a base64 "SGVsbG8gV29ybGQ="

# 自动模式（同时尝试编码和解码）
./encode-tool auto "Hello World"
```

### 文件处理

```bash
# 从文件读取内容进行编码
./encode-tool encode -a base64 -f input.txt

# 将结果保存到文件
./encode-tool encode -a base64 -f input.txt -o output.txt

# 自动模式处理文件
./encode-tool auto -f input.txt -o result.txt
```

## 📋 命令参考

### 主要命令

| 命令 | 别名 | 描述 |
|------|------|------|
| `encode` | `enc`, `e` | 编码操作 |
| `decode` | `dec`, `d` | 解码操作 |
| `auto` | `a` | 自动模式（同时尝试编码和解码） |
| `list` | `ls`, `l` | 列出可用算法 |
| `help` | `h` | 显示帮助信息 |
| `version` | `v` | 显示版本信息 |

### 命令选项

| 选项 | 长选项 | 描述 | 默认值 |
|------|--------|------|--------|
| `-a` | `--algorithm` | 指定算法名称 | - |
| `-c` | `--category` | 按分类过滤算法 | - |
| `-i` | `--input` | 输入内容 | - |
| `-f` | `--file` | 从文件读取输入 | - |
| `-o` | `--output` | 输出到文件 | - |
| `-t` | `--timeout` | 超时时间 | 5s |
| `-l` | `--limit` | 结果数量限制 | 10 |
| | `--no-color` | 禁用彩色输出 | false |
| `-v` | `--verbose` | 详细输出 | false |
| `-h` | `--help` | 显示帮助信息 | false |

## 🔧 支持的算法

### Base系列编码 (base)

| 算法 | 描述 | 可逆 |
|------|------|------|
| `base16` | Base16/Hex编码，使用0-9、A-F字符集 | ✓ |
| `base16lower` | 小写Base16/Hex编码，使用0-9、a-f字符集 | ✓ |
| `base32` | 标准Base32编码，使用A-Z、2-7字符集 | ✓ |
| `base32hex` | Base32Hex编码，使用0-9、A-V字符集 | ✓ |
| `base58` | Base58编码，常用于比特币地址编码 | ✓ |
| `base64` | 标准Base64编码，使用A-Z、a-z、0-9、+、/字符集 | ✓ |
| `base64url` | URL安全的Base64编码，使用A-Z、a-z、0-9、-、_字符集 | ✓ |
| `ascii85` | ASCII85编码，也称为Base85，使用85个ASCII字符 | ✓ |
| `z85` | ZeroMQ Base85编码，使用85个字符的特定字符集 | ✓ |
| `base91` | Base91编码，使用91个ASCII字符，效率比Base64更高 | ✓ |
| `base92` | Base92编码，使用92个可打印ASCII字符 | ✓ |

### 经典密码算法 (cipher)

| 算法 | 描述 | 可逆 |
|------|------|------|
| `morse` | 摩斯密码，使用点(.)和划(-)表示字符 | ✓ |
| `railfence3` | 3层栅栏密码，将明文按Z字形排列在3条栅栏上 | ✓ |
| `railfence4` | 4层栅栏密码，将明文按Z字形排列在4条栅栏上 | ✓ |
| `railfence5` | 5层栅栏密码，将明文按Z字形排列在5条栅栏上 | ✓ |
| `bacon` | 培根密码，使用A和B两个字符的5位组合表示26个字母 | ✓ |
| `bacon-binary` | 二进制培根密码，使用0和1的5位组合表示26个字母 | ✓ |

### 现代编码算法 (encoding)

| 算法 | 描述 | 可逆 |
|------|------|------|
| `quoted-printable` | Quoted-Printable编码，常用于电子邮件 | ✓ |
| `jsfuck` | JSFuck编码，使用仅6个字符编写JavaScript代码 | ✗ |
| `jjencode` | JJEncode编码，将JavaScript代码转换为难以阅读的形式 | ✗ |
| `brainfuck` | BrainFuck编码，使用8个符号组成的极简编程语言 | ✓ |

### 字符编码转换 (charset)

| 算法 | 描述 | 可逆 |
|------|------|------|
| `unicode-ascii` | Unicode和ASCII之间的转换 | ✓ |
| `bytes-hex` | 字节和十六进制之间的转换 | ✓ |
| `url-escape` | URL编码转义，将特殊字符转换为%XX格式 | ✓ |
| `html-escape` | HTML编码转义，将特殊字符转换为HTML实体 | ✓ |

## 📚 使用示例

### 1. 基本编解码

```bash
# Base64编码
$ ./encode-tool encode -a base64 "Hello World"
╔══════════════════════════════════════════════════════════════════════════════╗
║ 处理结果                                                                         ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 算法名称: base64        分类: base        ║
║ 状态: ✓ 成功 处理时间: 0s 输入: 11字节 输出: 16字节 ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 输入内容: Hello World                                                     ║
║──────────────────────────────────────────────────────────────────────────────║
║ 输出结果: SGVsbG8gV29ybGQ=                                                ║
╚══════════════════════════════════════════════════════════════════════════════╝

# Base64解码
$ ./encode-tool decode -a base64 "SGVsbG8gV29ybGQ="
╔══════════════════════════════════════════════════════════════════════════════╗
║ 处理结果                                                                         ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 算法名称: base64        分类: base        ║
║ 状态: ✓ 成功 处理时间: 0s 输入: 16字节 输出: 11字节 ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 输入内容: SGVsbG8gV29ybGQ=                                                ║
║──────────────────────────────────────────────────────────────────────────────║
║ 输出结果: Hello World                                                     ║
╚══════════════════════════════════════════════════════════════════════════════╝
```


### 2. 文件处理

```bash
# 从文件编码
$ echo "Hello World from file" > input.txt
$ ./encode-tool encode -a base64 -f input.txt
╔══════════════════════════════════════════════════════════════════════════════╗
║ 处理结果                                                                         ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 算法名称: base64        分类: base        ║
║ 状态: ✓ 成功 处理时间: 0s 输入: 22字节 输出: 32字节 ║
╠══════════════════════════════════════════════════════════════════════════════╣
║ 输入内容: Hello World from file                                           ║
║──────────────────────────────────────────────────────────────────────────────║
║ 输出结果: SGVsbG8gV29ybGQgZnJvbSBmaWxlCg==                                 ║
╚══════════════════════════════════════════════════════════════════════════════╝

# 保存到文件
$ ./encode-tool encode -a base64 -f input.txt -o output.txt
结果已保存到: output.txt

$ cat output.txt
SGVsbG8gV29ybGQgZnJvbSBmaWxlCg==
```

### 4. 算法列表

```bash
# 列出所有算法
$ ./encode-tool list

# 按分类列出算法
$ ./encode-tool list -c base
分类: base
────────────────────────────────────────────────────────────
 1. base32             ✓ 标准Base32编码算法，使用A-Z、2-7字符集
 2. base64             ✓ 标准Base64编码算法，使用A-Z、a-z、0-9、+、/字符集
 3. base58             ✓ Base58编码算法，常用于比特币地址编码
 4. base16             ✓ Base16/Hex编码算法，使用0-9、A-F字符集
 5. base91             ✓ Base91编码算法，使用91个ASCII字符，效率比Base64更高
 ...
```



## 🏗️ 架构设计

### 核心组件

```
encode-decode-tool/
├── cmd/                    # 命令行入口
│   └── main.go
├── internal/              # 内部包
│   ├── algorithms/        # 算法实现模块
│   │   ├── base/         # Base系列算法
│   │   ├── cipher/       # 密码学算法
│   │   ├── encoding/     # 编码算法
│   │   └── charset/      # 字符编码
│   ├── cli/              # 命令行界面
│   ├── concurrency/      # 并发处理
│   ├── factory/          # 算法工厂
│   └── registry/         # 算法注册表
├── docs/                  # 文档
└── examples/              # 示例
```

### 设计模式

- **接口抽象**: 统一的Algorithm接口，支持编码和解码操作
- **注册表模式**: 动态注册和管理算法实现
- **工厂模式**: 统一的算法创建和调用接口
- **Worker Pool**: 高性能并发处理架构
- **策略模式**: 可插拔的算法实现

## 🔧 开发指南

### 添加新算法

1. 实现Algorithm接口：

```go
type MyAlgorithm struct{}

func (m *MyAlgorithm) Name() string {
    return "my-algorithm"
}

func (m *MyAlgorithm) Description() string {
    return "我的自定义算法"
}

func (m *MyAlgorithm) Category() string {
    return "custom"
}

func (m *MyAlgorithm) IsReversible() bool {
    return true
}

func (m *MyAlgorithm) Encode(ctx context.Context, input []byte) ([]byte, error) {
    // 实现编码逻辑
    return encoded, nil
}

func (m *MyAlgorithm) Decode(ctx context.Context, input []byte) ([]byte, error) {
    // 实现解码逻辑
    return decoded, nil
}
```

2. 注册算法：

```go
func init() {
    registry.Register(&MyAlgorithm{})
}
```

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定模块测试
go test ./internal/algorithms/base/

# 运行并发测试
go test ./internal/concurrency/ -v
```

### 构建发布版本

```bash
# 构建当前平台
go build -ldflags "-s -w" -o encode-tool cmd/main.go

# 交叉编译
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o encode-tool-linux cmd/main.go
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o encode-tool.exe cmd/main.go
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o encode-tool-mac cmd/main.go
```

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- 感谢所有贡献者的支持
- 感谢开源社区提供的优秀工具和库
- 特别感谢CTF社区对编解码算法的整理和分享

## 📞 联系我们

- 项目主页: https://github.com/your-repo/encode-decode-tool
- 问题反馈: https://github.com/your-repo/encode-decode-tool/issues
- 邮箱: your-email@example.com

---

**⭐ 如果这个项目对您有帮助，请给我们一个星标！**