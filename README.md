# `kit.go`

[English](README.md) | [简体中文](README.zh_CN.md)

`kit.go` is a Go utility library.

Install a package from the module:

```sh
go get github.com/longxi-go/kit.go/pkg/stringz
```

## Packages

| Package | Purpose |
| --- | --- |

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
