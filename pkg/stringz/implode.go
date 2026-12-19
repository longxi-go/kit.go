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

type fragmentSource interface {
	fragmentCount() int
	fragmentAt(index int) string
}

type stringSliceFragments []string

func (fragments stringSliceFragments) fragmentCount() int {
	return len(fragments)
}

func (fragments stringSliceFragments) fragmentAt(index int) string {
	return fragments[index]
}

type builderFragments struct {
	value            string
	separatorOffsets []int
	count            int
}

func (fragments builderFragments) fragmentCount() int {
	return fragments.count
}

func (fragments builderFragments) fragmentAt(index int) string {
	start := 0
	if index > 0 {
		start = fragments.separatorOffsets[index-1]
	}

	end := len(fragments.value)
	if index < len(fragments.separatorOffsets) {
		end = fragments.separatorOffsets[index]
	}
	return fragments.value[start:end]
}

// Implode joins non-empty fragments with separator and preallocates the exact
// result size. Empty fragments do not produce adjacent separators.
func Implode(haystack []string, separator string) string {
	return implode(stringSliceFragments(haystack), separator)
}

func implode(fragments fragmentSource, separator string) string {
	count := 0
	size := 0
	for index := 0; index < fragments.fragmentCount(); index++ {
		fragment := fragments.fragmentAt(index)
		if fragment == "" {
			continue
		}
		count++
		size += len(fragment)
	}
	if count == 0 {
		return ""
	}
	size += len(separator) * (count - 1)

	var builder strings.Builder
	builder.Grow(size)
	first := true
	for index := 0; index < fragments.fragmentCount(); index++ {
		fragment := fragments.fragmentAt(index)
		if fragment == "" {
			continue
		}
		if !first {
			_, _ = builder.WriteString(separator)
		}
		_, _ = builder.WriteString(fragment)
		first = false
	}
	return builder.String()
}
