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

import "strings"

// StringBuilder accumulates text with strings.Builder. String returns that text
// directly unless a separator is supplied, in which case it inserts the first
// separator between non-empty appended fragments. Its zero value is ready to
// use. A StringBuilder is not safe for concurrent use and must not be copied
// after its first write.
type StringBuilder struct {
	builder strings.Builder

	// separatorOffsets marks fragment boundaries in builder's byte stream.
	separatorOffsets []int
	// fragments distinguishes an empty first fragment from no fragments.
	fragments int
}

// NewStringBuilder creates an empty StringBuilder.
func NewStringBuilder() *StringBuilder {
	return &StringBuilder{}
}

// Append adds values in order and returns the receiver for chained calls.
func (sb *StringBuilder) Append(values ...string) *StringBuilder {
	for _, value := range values {
		_, _ = sb.WriteString(value)
	}
	return sb
}

// WriteString appends value and implements io.StringWriter.
func (sb *StringBuilder) WriteString(value string) (int, error) {
	if sb.fragments > 0 {
		sb.separatorOffsets = append(sb.separatorOffsets, sb.builder.Len())
	}
	_, _ = sb.builder.WriteString(value)
	sb.fragments++
	return len(value), nil
}

// Len returns the number of bytes in the concatenated string.
func (sb *StringBuilder) Len() int {
	return sb.builder.Len()
}

// Cap returns the backing buffer's capacity in bytes.
func (sb *StringBuilder) Cap() int {
	return sb.builder.Cap()
}

// Grow ensures space for at least n additional bytes. It panics if n is
// negative, following strings.Builder.Grow.
func (sb *StringBuilder) Grow(n int) {
	sb.builder.Grow(n)
}

// Reset clears the accumulated text and releases its backing storage.
func (sb *StringBuilder) Reset() {
	sb.builder.Reset()
	sb.separatorOffsets = nil
	sb.fragments = 0
}

// String concatenates appended fragments. If one or more separator arguments
// are provided, it inserts the first separator between non-empty fragments.
func (sb *StringBuilder) String(separator ...string) string {
	if len(separator) == 0 || separator[0] == "" || len(sb.separatorOffsets) == 0 {
		return sb.builder.String()
	}

	return implode(builderFragments{
		value:            sb.builder.String(),
		separatorOffsets: sb.separatorOffsets,
		count:            sb.fragments,
	}, separator[0])
}
