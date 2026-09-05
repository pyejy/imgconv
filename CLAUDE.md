# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

**imgconv** 是一个纯 Go 编写的 Windows 图像格式转换工具，支持 PNG、JPG、JPEG 三种格式互转。分为 GUI 版（`imgconv-gui.exe`，基于 `lxn/walk`）和 CLI 版（`imgconv.exe`，纯标准库）。

## 构建命令

构建前确保 Go 环境可用（Go 1.27+）：

```bash
export PATH=/e/own_app/Go/bin:$PATH:~/go/bin
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64

# 1. 生成应用图标
go run gen_icon.go && go run pack_ico.go

# 2. 嵌入资源（清单 + 图标）—— 需 rsrc 工具（`go install github.com/akavel/rsrc@latest`）
rsrc -manifest manifest.xml -ico app.ico -o rsrc.syso

# 3. 编译 GUI 版（无控制台窗口）
go build -ldflags "-s -w -H windowsgui" -o imgconv-gui.exe .

# 编译 CLI 版
go build -ldflags "-s -w" -o imgconv.exe <cli-main.go>
```

> `rsrc.syso` 与 `main.go` 同目录时 Go 链接器自动嵌入。图标未更新时清 Windows 图标缓存或改输出文件名。
> `manifest.xml` 的 `<assembly>` 内**不能有多余标签**，否则 exe 无法启动。

## 测试

```bash
go test -v ./...
# 单个测试函数
go test -v -run TestConvertJPEG .
```

## 核心转换逻辑（main.go）

`convertFile(input, dst, quality)` 的无损规则：

| 源→目标 | 行为 |
|---------|------|
| PNG → PNG | `png.Encode`，真无损 |
| JPG/JPEG → JPG/JPEG | 逐字节 `copyFile`，不重编码（同名则跳过） |
| PNG → JPG/JPEG | `jpeg.Encode`，质量由滑块控制（1~100，默认100） |

同文件检测用 `os.SameFile`（比较 inode/device，不比较路径字符串）。

## GUI 架构（main.go）

- 使用 `lxn/walk` + 声明式 API（`.declarative` 包）构建窗口
- 拖拽入窗、`FileDialog.ShowOpenMultiple` 两种方式添加文件
- `addFiles` 函数负责去重（大小写不敏感比较）和刷新 ListBox 模型
- RadioButton 切换时触发 `updateQuality`，控制质量滑块可用状态

## 图标生成（gen_icon.go / pack_ico.go）

- `gen_icon.go`：画布 256×256，圆角矩形蓝→青对角渐变背景 + 白色双向水平箭头，超采样抗锯齿
- `pack_ico.go`：将 icon.png 双线性插值缩放到 `{16,24,32,48,64,128,256}` 七种尺寸，打包为标准 .ico 格式（PNG 压缩条目）

## 依赖

唯一外部依赖：`github.com/lxn/walk`（Win32 原生控件库）。其他均为 Go 标准库。编译时 `CGO_ENABLED=0`，最终 exe 仅依赖 `kernel32.dll`。
