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
| `pkg/datetime` | 提供固定时间单位换算，以及受支持的 Java 风格格式串解析和格式化。 |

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

## 日期与时间

`pkg/datetime` 以 Go 的 `time.Time` 和 `time.Duration` 作为底层类型。
`TimeUnit` 提供固定时长单位换算，其中 `Days` 表示 24 小时。
`DateTimeFormatter` 在创建时编译受支持的 Java 风格格式串，创建后不可变，
可以在多个 goroutine 中复用。

```go
import (
	"time"

	"github.com/longxi-go/kit.go/pkg/datetime"
)

formatter, err := datetime.New("yyyy-MM-dd HH:mm:ss XXX")
if err != nil {
	panic(err)
}

text := formatter.Format(time.Now())
parsed, err := formatter.Parse(text)
if err != nil {
	panic(err)
}
_ = parsed
```

格式器使用英文月份和星期名称。紧凑格式中的一段连续数字最多允许一个变长字段。
例如，`yyyyMMddHHmmss` 可以直接使用。对 `Mdd-H` 这类格式，用分隔符明确字段边界。
`yyyy` 在纪元年份大于 9999 时带前导 `+`。`X`、`XX`、`XXX` 和 `Z` 的偏移精度为分钟。

`Unix` 和 `FromUnix` 在时间戳超出目标类型的表示范围时返回 `ErrUnixOutOfRange`。
以秒为单位时，UTC 日期和时间字段还必须能在当前架构上通过 `time.Date` 还原为同一时刻。
