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

package datetime

import (
	"fmt"
	"math"
	"math/big"
	"testing"
	"time"
)

func TestTimeUnitConversionsAgainstExactArithmetic(t *testing.T) {
	scales := map[TimeUnit]time.Duration{
		Nanoseconds:  time.Nanosecond,
		Microseconds: time.Microsecond,
		Milliseconds: time.Millisecond,
		Seconds:      time.Second,
		Minutes:      time.Minute,
		Hours:        time.Hour,
		Days:         24 * time.Hour,
	}
	for source, sourceScale := range scales {
		for target, targetScale := range scales {
			values := []int64{math.MinInt64, math.MaxInt64, -1, 0, 1}
			ratio := int64(max(sourceScale, targetScale) / min(sourceScale, targetScale))
			if ratio > 1 {
				values = append(values, math.MinInt64/ratio-1, math.MinInt64/ratio,
					math.MaxInt64/ratio, math.MaxInt64/ratio+1, ratio-1, -(ratio - 1))
			}
			for _, value := range values {
				want := exactUnitConversion(value, sourceScale, targetScale)
				if got := target.ConvertValue(value, source); got != want {
					t.Errorf("%d %s in %s = %d, want %d", value, source, target, got, want)
				}
				if target == Nanoseconds && int64(source.Duration(value)) != want {
					t.Errorf("Duration(%d %s) = %s, want %d ns", value, source, source.Duration(value), want)
				}
				if source == Nanoseconds && target.Convert(time.Duration(value)) != want {
					t.Errorf("Convert(%d ns) to %s = %d, want %d", value, target, target.Convert(time.Duration(value)), want)
				}
			}
		}
	}
}

func exactUnitConversion(value int64, source, target time.Duration) int64 {
	product := new(big.Int).Mul(big.NewInt(value), big.NewInt(int64(source)))
	result := product.Quo(product, big.NewInt(int64(target)))
	if result.Cmp(big.NewInt(math.MinInt64)) < 0 {
		return math.MinInt64
	}
	if result.Cmp(big.NewInt(math.MaxInt64)) > 0 {
		return math.MaxInt64
	}

	return result.Int64()
}

func TestTimeUnitDuration(t *testing.T) {
	tests := []struct {
		name  string
		unit  TimeUnit
		value int64
		want  time.Duration
	}{
		{
			name:  "nanoseconds",
			unit:  Nanoseconds,
			value: 17,
			want:  17,
		},
		{
			name:  "microseconds",
			unit:  Microseconds,
			value: 17,
			want:  17 * time.Microsecond,
		},
		{
			name:  "milliseconds",
			unit:  Milliseconds,
			value: -17,
			want:  -17 * time.Millisecond,
		},
		{
			name:  "seconds",
			unit:  Seconds,
			value: 3,
			want:  3 * time.Second,
		},
		{
			name:  "minutes",
			unit:  Minutes,
			value: 2,
			want:  2 * time.Minute,
		},
		{
			name:  "hours",
			unit:  Hours,
			value: 2,
			want:  2 * time.Hour,
		},
		{
			name:  "fixed days",
			unit:  Days,
			value: 2,
			want:  48 * time.Hour,
		},
		{
			name:  "positive overflow saturates",
			unit:  Days,
			value: math.MaxInt64,
			want:  time.Duration(math.MaxInt64),
		},
		{
			name:  "negative overflow saturates",
			unit:  Days,
			value: math.MinInt64,
			want:  time.Duration(math.MinInt64),
		},
		{
			name:  "invalid unit is zero",
			unit:  TimeUnit(math.MaxUint8),
			value: 1,
			want:  0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.unit.Duration(test.value); got != test.want {
				t.Fatalf("Duration(%d) = %s, want %s", test.value, got, test.want)
			}
		})
	}
}

func TestTimeUnitConvert(t *testing.T) {
	tests := []struct {
		name string
		unit TimeUnit
		in   time.Duration
		want int64
	}{
		{
			name: "truncates positive fraction",
			unit: Seconds,
			in:   1900 * time.Millisecond,
			want: 1,
		},
		{
			name: "truncates negative fraction toward zero",
			unit: Seconds,
			in:   -1900 * time.Millisecond,
			want: -1,
		},
		{
			name: "subunit truncates to zero",
			unit: Minutes,
			in:   59 * time.Second,
			want: 0,
		},
		{
			name: "invalid unit is zero",
			unit: TimeUnit(math.MaxUint8),
			in:   time.Hour,
			want: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.unit.Convert(test.in); got != test.want {
				t.Fatalf("Convert(%s) = %d, want %d", test.in, got, test.want)
			}
		})
	}
}

func TestTimeUnitConvertValue(t *testing.T) {
	tests := []struct {
		name   string
		target TimeUnit
		value  int64
		source TimeUnit
		want   int64
	}{
		{
			name:   "minutes to seconds",
			target: Seconds,
			value:  2,
			source: Minutes,
			want:   120,
		},
		{
			name:   "fraction truncates",
			target: Seconds,
			value:  -1999,
			source: Milliseconds,
			want:   -1,
		},
		{
			name:   "large conversion saturates",
			target: Nanoseconds,
			value:  math.MaxInt64,
			source: Days,
			want:   math.MaxInt64,
		},
		{
			name:   "small conversion truncates",
			target: Days,
			value:  math.MaxInt64,
			source: Nanoseconds,
			want:   math.MaxInt64 / int64(24*time.Hour),
		},
		{
			name:   "invalid target is zero",
			target: TimeUnit(math.MaxUint8),
			value:  1,
			source: Seconds,
			want:   0,
		},
		{
			name:   "invalid source is zero",
			target: Seconds,
			value:  1,
			source: TimeUnit(math.MaxUint8),
			want:   0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.target.ConvertValue(test.value, test.source); got != test.want {
				t.Fatalf("ConvertValue(%d, %s) = %d, want %d", test.value, test.source, got, test.want)
			}
		})
	}
}

func TestTimeUnitNamesAndValidity(t *testing.T) {
	if !Days.Valid() {
		t.Fatal("Days.Valid() = false, want true")
	}
	if got := Days.String(); got != "days" {
		t.Fatalf("Days.String() = %q, want %q", got, "days")
	}
	if TimeUnit(math.MaxUint8).Valid() {
		t.Fatal("invalid TimeUnit.Valid() = true, want false")
	}
	if got := TimeUnit(math.MaxUint8).String(); got != "unknown" {
		t.Fatalf("invalid TimeUnit.String() = %q, want %q", got, "unknown")
	}
	if got := fmt.Sprintf("%#v", Days); got != "TimeUnit(days)" {
		t.Fatalf("Days GoString = %q, want %q", got, "TimeUnit(days)")
	}
}
