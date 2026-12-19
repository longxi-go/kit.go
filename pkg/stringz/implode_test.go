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

func TestImplode(t *testing.T) {
	tests := []struct {
		name      string
		fragments []string
		separator string
		want      string
	}{
		{
			name: "no fragments",
		},
		{
			name:      "only empty fragments",
			fragments: []string{"", ""},
			separator: ",",
		},
		{
			name:      "ignores empty fragments",
			fragments: []string{"", "alpha", "", "beta", ""},
			separator: ", ",
			want:      "alpha, beta",
		},
		{
			name:      "empty separator",
			fragments: []string{"alpha", "beta"},
			want:      "alphabeta",
		},
		{
			name:      "unicode fragments and separator",
			fragments: []string{"你好", "世界"},
			separator: " · ",
			want:      "你好 · 世界",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Implode(test.fragments, test.separator); got != test.want {
				t.Fatalf("Implode() = %q, want %q", got, test.want)
			}
		})
	}
}
