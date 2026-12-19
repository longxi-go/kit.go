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

import "sync"

// UpdateFunc edits a StringBuffer while its lock is held. The callback must
// not retain the builder or call methods on the StringBuffer.
type UpdateFunc func(*StringBuilder)

// StringBuffer serializes access to a StringBuilder. String concatenates
// fragments without a separator or inserts one caller-selected separator.
// Its zero value is ready to use. A StringBuffer must not be copied after use.
type StringBuffer struct {
	mu      sync.Mutex
	builder StringBuilder
}

// NewStringBuffer creates an empty StringBuffer.
func NewStringBuffer() *StringBuffer {
	return &StringBuffer{}
}

// Append adds values in order while holding the buffer lock.
func (sb *StringBuffer) Append(values ...string) *StringBuffer {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.builder.Append(values...)
	return sb
}

// WriteString appends value while holding the buffer lock.
func (sb *StringBuffer) WriteString(value string) (int, error) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.builder.WriteString(value)
}

// Len returns the number of bytes in the concatenated string.
func (sb *StringBuffer) Len() int {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.builder.Len()
}

// Cap returns the backing buffer's capacity in bytes.
func (sb *StringBuffer) Cap() int {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.builder.Cap()
}

// Grow ensures space for at least n additional bytes. It panics if n is
// negative, following strings.Builder.Grow.
func (sb *StringBuffer) Grow(n int) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.builder.Grow(n)
}

// Reset clears the accumulated text and releases the wrapped builder's storage.
func (sb *StringBuffer) Reset() {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.builder.Reset()
}

// String returns the fragments concatenated directly or with the first
// supplied separator inserted between non-empty fragments.
func (sb *StringBuffer) String(separator ...string) string {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.builder.String(separator...)
}

// Update executes fn while holding the lock, so other StringBuffer methods
// cannot observe intermediate writes. fn must be non-nil, use only the supplied
// builder and not retain it after returning. If fn panics, the panic propagates
// and writes completed before the panic remain in the buffer.
func (sb *StringBuffer) Update(fn UpdateFunc) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	fn(&sb.builder)
}
