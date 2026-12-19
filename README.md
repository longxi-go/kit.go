# `kit.go`

[English](README.md) | [简体中文](README.zh_CN.md)

`kit.go` is a Go utility library.

Install a package from the module:

```sh
go get github.com/longxi-go/kit.go/pkg/stopwatch
```

## Packages

| Package | Purpose |
| --- | --- |
| `pkg/stopwatch` | Measure sequential tasks and cumulative elapsed time. |
| `pkg/stringz` | Build strings with single-goroutine or synchronized access. |
| `pkg/datetime` | Convert fixed time units and format or parse a documented Java-style pattern subset. |

## Examples

Measure sequential tasks and read the cumulative duration and retained task
count:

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

Build a string with fluent appends:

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

`StringBuilder` is not safe for concurrent use. `StringBuffer` serializes its
methods and provides `Update` for writes that must be observed as one operation.
Without a separator, `String()` concatenates appended fragments directly. With
a separator, it joins non-empty fragments and uses only the first supplied
separator. `Implode` applies the same joining rule to a `[]string`.

## Development

The repository uses the shared [golayout](https://github.com/longxi-go/golayout)
formatter and golangci-lint.

```sh
make setup
make check
```

## Date and time

`pkg/datetime` keeps `time.Time` and `time.Duration` as the underlying Go
types. `TimeUnit` provides fixed-unit conversion, including a 24-hour `Days`
unit. `DateTimeFormatter` compiles the supported Java-style pattern subset at
construction time and is immutable after construction.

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

The formatter uses English month and weekday names. In a compact pattern, a
continuous run of digits can contain at most one variable-width field. For
example, `yyyyMMddHHmmss` is valid. Use a separator in patterns such as `Mdd-H`
to make the field boundaries explicit. `yyyy` uses a leading `+` for years of
era above 9999. The offset forms `X`, `XX`, `XXX`, and `Z` have minute precision.

`Unix` and `FromUnix` return `ErrUnixOutOfRange` for timestamps outside the
destination's range. For seconds, the UTC calendar fields must also survive a
round trip through `time.Date` on the current architecture.
