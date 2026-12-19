# 维护脚本

[English](README.md) | [简体中文](README.zh_CN.md)

本目录脚本负责选择仓库维护的 Go 文件，并调用固定版本的
`github.com/longxi-go/golayout`。格式化、源码文件头更新及其夹具检查均由共享模块提供。

在仓库根目录使用 Makefile 目标：

| 目标 | 操作 |
| --- | --- |
| `make format` | 格式化仓库维护的 Go 文件。 |
| `make check-format` | 只检查格式，不写入文件。 |
| `make test-format` | 验证文件选择及格式器失败处理。 |
| `make license-headers` | 为仓库维护的 Go 文件应用 `codequality/HEADER`。 |
| `make check-license-headers` | 只检查源码文件头，不写入文件。 |
| `make test-license-headers` | 验证文件头选择和更新行为。 |

`tools/go.mod` 固定格式器版本。包装脚本不包含格式化或文件头转换规则。
