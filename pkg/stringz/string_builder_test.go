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

package stringz

import "testing"

func TestStringBuilderAppendsWithoutASeparatorAndJoinsWithOne(t *testing.T) {
	var builder StringBuilder
	builder.Append("longxi", "go")
	if got, want := builder.String(), "longxigo"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := builder.String("-"), "longxi-go"; got != want {
		t.Fatalf("String(separator) = %q, want %q", got, want)
	}
	if got, want := builder.Len(), len("longxigo"); got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
}

func TestStringBuilderUsesByteLength(t *testing.T) {
	var builder StringBuilder
	builder.Append("你", "好")
	if got, want := builder.Len(), len("你好"); got != want {
		t.Fatalf("Len() = %d, want byte length %d", got, want)
	}
}

func TestStringBuilderWriteStringAndReset(t *testing.T) {
	var builder StringBuilder
	if n, err := builder.WriteString("hello"); err != nil || n != len("hello") {
		t.Fatalf("WriteString() = (%d, %v), want (%d, nil)", n, err, len("hello"))
	}
	builder.Append("world")
	if got, want := builder.String(), "helloworld"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := builder.String(", "), "hello, world"; got != want {
		t.Fatalf("String(separator) = %q, want %q", got, want)
	}
	builder.Reset()
	if got := builder.String(); got != "" {
		t.Fatalf("String() after Reset() = %q, want empty", got)
	}
	if got := builder.Len(); got != 0 {
		t.Fatalf("Len() after Reset() = %d, want 0", got)
	}
}

func TestStringBuilderStringUsesFirstSeparator(t *testing.T) {
	var builder StringBuilder
	builder.Append("longxi", "go")
	if got, want := builder.String("-", ","), "longxi-go"; got != want {
		t.Fatalf("String(separators) = %q, want %q", got, want)
	}
}

func TestStringBuilderStringSkipsEmptyFragmentsWhenSeparated(t *testing.T) {
	var builder StringBuilder
	builder.Append("left", "", "right")
	if got, want := builder.String("-"), "left-right"; got != want {
		t.Fatalf("String(separator) = %q, want %q", got, want)
	}
	if got, want := builder.String(), "leftright"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestStringBuilderCapacity(t *testing.T) {
	var builder StringBuilder
	builder.Grow(64)
	if got := builder.Cap(); got < 64 {
		t.Fatalf("Cap() = %d, want at least 64", got)
	}
}

func TestStringBuilderSnapshotsSurviveAppendAndReset(t *testing.T) {
	var builder StringBuilder
	builder.Append("北", "", "京")
	plain := builder.String()
	joined := builder.String(" → ")

	builder.Append("站")
	if got, want := builder.String(" → "), "北 → 京 → 站"; got != want {
		t.Fatalf("String(separator) after Append = %q, want %q", got, want)
	}
	builder.Reset()
	builder.Append("new", "value")
	if got, want := builder.String(" / "), "new / value"; got != want {
		t.Fatalf("String(separator) after Reset = %q, want %q", got, want)
	}
	if plain != "北京" || joined != "北 → 京" {
		t.Fatalf("earlier snapshots = (%q, %q), want unchanged text", plain, joined)
	}
}
