# Maintenance scripts

[English](README.md) | [简体中文](README.zh_CN.md)

The scripts in this directory select repository-owned Go files and call the
pinned `github.com/longxi-go/golayout` tool. Formatting, source-header rewriting
and their fixture checks are provided by that shared module.

Use the Makefile targets from the repository root:

| Target | Operation |
| --- | --- |
| `make format` | Format owned Go files. |
| `make check-format` | Check formatting without writing. |
| `make test-format` | Verify file selection and formatter failure handling. |
| `make license-headers` | Apply `codequality/HEADER` to owned Go files. |
| `make check-license-headers` | Check source headers without writing. |
| `make test-license-headers` | Verify header selection and update behavior. |

`tools/go.mod` pins the formatter version. The wrappers do not contain formatting
or header transformation rules.
