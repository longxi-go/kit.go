// Copyright © 2026-present the longxi-go/kit.go authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package stringz_test

import (
	"fmt"

	"github.com/longxi-go/kit.go/pkg/stringz"
)

func ExampleStringBuilder() {
	builder := stringz.NewStringBuilder()
	builder.Append("order=42", "status=ready")
	fmt.Println(builder.String())
	fmt.Println(builder.String(", "))
	// Output:
	// order=42status=ready
	// order=42, status=ready
}

func ExampleStringBuilder_Reset() {
	builder := stringz.NewStringBuilder()
	builder.Append("discarded")
	builder.Reset()
	builder.Append("order=42", "status=ready")
	fmt.Println(builder.String(";", ","))
	// Output:
	// order=42;status=ready
}

func ExampleImplode() {
	fmt.Println(stringz.Implode([]string{"order=42", "", "status=ready"}, ", "))
	// Output:
	// order=42, status=ready
}

func ExampleStringBuffer_Update() {
	buffer := stringz.NewStringBuffer()
	buffer.Update(func(builder *stringz.StringBuilder) {
		builder.Append("order=", "42", ", status=", "ready")
	})
	fmt.Println(buffer.String())
	// Output:
	// order=42, status=ready
}

func ExampleStringBuffer_Append() {
	buffer := stringz.NewStringBuffer()
	buffer.Append("first", "", "second")
	fmt.Println(buffer.String())
	fmt.Println(buffer.String(" / "))
	// Output:
	// firstsecond
	// first / second
}
