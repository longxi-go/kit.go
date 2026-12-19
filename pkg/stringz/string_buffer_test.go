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

import (
	"fmt"
	"sync"
	"testing"
)

func TestStringBufferJoinsUpdatesAtomically(t *testing.T) {
	var buffer StringBuffer
	buffer.Append("order=")
	buffer.Update(func(builder *StringBuilder) {
		builder.Append("created", ";status=", "ready")
	})
	if got, want := buffer.String(), "order=created;status=ready"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := buffer.Len(), len("order=created;status=ready"); got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
}

func TestStringBufferJoinsWithCustomSeparator(t *testing.T) {
	var buffer StringBuffer
	buffer.Append("order", "42")
	if got, want := buffer.String(), "order42"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := buffer.String("/", "-"), "order/42"; got != want {
		t.Fatalf("String(separator) = %q, want %q", got, want)
	}
}

func TestStringBufferStringSkipsEmptyFragments(t *testing.T) {
	var buffer StringBuffer
	buffer.Append("left", "", "right")
	if got, want := buffer.String("-"), "left-right"; got != want {
		t.Fatalf("String(separator) = %q, want %q", got, want)
	}
}

func TestStringBufferZeroValue(t *testing.T) {
	var buffer StringBuffer
	buffer.Append("ready")
	if got := buffer.String(); got != "ready" {
		t.Fatalf("String() = %q, want ready", got)
	}
}

func TestStringBufferWriteAndReset(t *testing.T) {
	buffer := NewStringBuffer()
	buffer.Grow(64)
	if got := buffer.Cap(); got < 64 {
		t.Fatalf("Cap() = %d, want at least 64", got)
	}
	if n, err := buffer.WriteString("value"); err != nil || n != len("value") {
		t.Fatalf("WriteString() = (%d, %v), want (%d, nil)", n, err, len("value"))
	}
	buffer.Append("-next")
	if got, want := buffer.String(), "value-next"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	buffer.Reset()
	if got := buffer.Len(); got != 0 {
		t.Fatalf("Len() after Reset() = %d, want 0", got)
	}
}

func TestStringBufferUpdatePropagatesPanicAndUnlocks(t *testing.T) {
	var buffer StringBuffer
	var recovered any

	func() {
		defer func() {
			recovered = recover()
		}()
		buffer.Update(func(builder *StringBuilder) {
			builder.Append("partial")
			panic("update failed")
		})
	}()

	if recovered != "update failed" {
		t.Fatalf("Update() panic = %v, want update failed", recovered)
	}

	buffer.Append("complete")
	if got, want := buffer.String(""), "partialcomplete"; got != want {
		t.Fatalf("String(separator) after callback panic = %q, want %q", got, want)
	}
}

func TestStringBufferConcurrentAppends(t *testing.T) {
	const (
		workers = 12
		writes  = 80
	)

	var buffer StringBuffer
	var wait sync.WaitGroup
	for worker := range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for write := range writes {
				buffer.Append(fmt.Sprintf("%02d:%02d", worker, write))
			}
		}()
	}
	wait.Wait()

	fragmentCount := workers * writes
	if got, want := buffer.Len(), fragmentCount*len("00:00"); got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	if got, want := len(buffer.String()), buffer.Len(); got != want {
		t.Fatalf("len(String()) = %d, want %d", got, want)
	}
	if got, want := len(buffer.String("|")), fragmentCount*len("00:00")+fragmentCount-1; got != want {
		t.Fatalf("len(String(separator)) = %d, want %d", got, want)
	}
}
