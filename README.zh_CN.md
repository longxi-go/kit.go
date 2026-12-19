# kit.go

[English](README.md) | [简体中文](README.zh_CN.md)

`kit.go` 是一个 Go 工具库。

安装所需的包：

```sh
go get github.com/longxi-go/kit.go/pkg/stopwatch
```

## 包

| 包 | 用途 |
| --- | --- |
| `pkg/stopwatch` | 统计顺序任务及累计耗时。 |
| `pkg/stringz` | 提供单协程和并发安全的字符串构建器。 |

## 示例

依次测量任务，读取累计耗时与已保留的任务数。

```go
package main

import (
	"fmt"
	"log"

	"github.com/longxi-go/kit.go/pkg/stopwatch"
)

func main() {
	watch := stopwatch.New("startup")
	if err := watch.Start("load configuration"); err != nil {
		log.Fatal(err)
	}
	if err := watch.Stop(); err != nil {
		log.Fatal(err)
	}
	if err := watch.Start("prepare routes"); err != nil {
		log.Fatal(err)
	}
	if err := watch.Stop(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(watch.Total())
	fmt.Println(watch.TaskCount())
}
```

通过链式追加构建字符串：

```go
package main

import (
	"fmt"

	"github.com/longxi-go/kit.go/pkg/stringz"
)

func main() {
	builder := stringz.NewStringBuilder()
	builder.Append("order=42", "status=ready")
	fmt.Println(builder.String())
	fmt.Println(builder.String(", "))
}
```

`StringBuilder` 不支持并发调用。`StringBuffer` 会为各方法加锁，并通过 `Update` 提供一个操作内的批量写入。
不传分隔符时，`String()` 直接拼接追加的片段。传入分隔符后，`String()` 使用第一个分隔符连接非空片段；额外的分隔符参数会被忽略。
`Implode` 使用相同规则连接 `[]string`。

## 开发

仓库使用共享 [golayout](https://github.com/longxi-go/golayout) 格式化工具和 golangci-lint。

```sh
make setup
make check
```
