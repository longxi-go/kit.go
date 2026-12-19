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
	"errors"
	"math"
	"testing"
	"time"
)

func TestUnixRejectsOutOfRangeTimestamps(t *testing.T) {
	for _, unit := range []TimeUnit{Milliseconds, Microseconds, Nanoseconds} {
		t.Run(unit.String(), func(t *testing.T) {
			resolution := unit.Duration(1)
			minimum, err := FromUnix(math.MinInt64, unit)
			if err != nil {
				t.Fatal(err)
			}
			maximum, err := FromUnix(math.MaxInt64, unit)
			if err != nil {
				t.Fatal(err)
			}
			for _, test := range []struct {
				value time.Time
				want  int64
			}{
				{
					value: minimum,
					want:  math.MinInt64,
				},
				{
					value: maximum.Add(resolution - time.Nanosecond),
					want:  math.MaxInt64,
				},
				{
					value: time.Unix(-1, int64(time.Second-time.Nanosecond)),
					want:  -1,
				},
			} {
				if got, err := Unix(test.value, unit); err != nil || got != test.want {
					t.Errorf("Unix(%v, %v) = (%d, %v), want (%d, nil)", test.value, unit, got, err, test.want)
				}
			}
			for _, invalid := range []time.Time{minimum.Add(-time.Nanosecond), maximum.Add(resolution)} {
				if _, err := Unix(invalid, unit); !errors.Is(err, ErrUnixOutOfRange) {
					t.Errorf("Unix(%v, %v) error = %v, want ErrUnixOutOfRange", invalid, unit, err)
				}
			}
		})
	}

	for _, state := range []int64{math.MinInt64, math.MaxInt64} {
		if _, err := FromUnix(state, Seconds); !errors.Is(err, ErrUnixOutOfRange) {
			t.Errorf("FromUnix(%d, Seconds) error = %v, want ErrUnixOutOfRange", state, err)
		}
	}
}

func TestUnixConversions(t *testing.T) {
	value := time.Date(2026, time.December, 19, 15, 7, 5, 123456789, time.UTC)
	tests := []struct {
		name string
		unit TimeUnit
		want int64
	}{
		{
			name: "seconds",
			unit: Seconds,
			want: value.Unix(),
		},
		{
			name: "milliseconds",
			unit: Milliseconds,
			want: value.UnixMilli(),
		},
		{
			name: "microseconds",
			unit: Microseconds,
			want: value.UnixMicro(),
		},
		{
			name: "nanoseconds",
			unit: Nanoseconds,
			want: value.UnixNano(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Unix(value, test.unit)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("Unix() = %d, want %d", got, test.want)
			}

			parsed, err := FromUnix(got, test.unit)
			if err != nil {
				t.Fatal(err)
			}
			if test.unit == Nanoseconds && !parsed.Equal(value) {
				t.Fatalf("FromUnix() = %s, want %s", parsed, value)
			}
		})
	}

	if _, err := Unix(value, Days); !errors.Is(err, ErrUnsupportedUnixUnit) {
		t.Fatalf("Unix(Days) error = %v, want ErrUnsupportedUnixUnit", err)
	}
	if _, err := FromUnix(1, Days); !errors.Is(err, ErrUnsupportedUnixUnit) {
		t.Fatalf("FromUnix(Days) error = %v, want ErrUnsupportedUnixUnit", err)
	}
}

func TestIn(t *testing.T) {
	value := time.Date(2026, time.December, 19, 15, 7, 5, 0, time.UTC)
	location := time.FixedZone("UTC+08", 8*60*60)
	if got := In(value, location); got.Location() != location || got.Hour() != 23 {
		t.Fatalf("In() = %s, want 23:07 in supplied location", got)
	}
	if got := In(value, nil); !got.Equal(value) || got.Location() != time.UTC {
		t.Fatalf("In(nil) = %s, want original time", got)
	}
}
