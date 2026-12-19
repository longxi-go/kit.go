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
	"strings"
	"sync"
	"testing"
	"time"
)

func TestUninitializedFormatterParse(t *testing.T) {
	var zero DateTimeFormatter
	for _, formatter := range []*DateTimeFormatter{nil, &zero} {
		if _, err := formatter.Parse("2026"); !errors.Is(err, ErrNilFormatter) {
			t.Errorf("Parse error = %v, want ErrNilFormatter", err)
		}
		if _, err := formatter.ParseInLocation("2026", time.UTC); !errors.Is(err, ErrNilFormatter) {
			t.Errorf("ParseInLocation error = %v, want ErrNilFormatter", err)
		}
	}
}

func TestDateTimeFormatterRejectsAmbiguousNumericRuns(t *testing.T) {
	for _, pattern := range []string{"MddH", "M'1'd", "MXH", "ySSM"} {
		t.Run(pattern, func(t *testing.T) {
			if _, err := New(pattern); !errors.Is(err, ErrInvalidPattern) {
				t.Fatalf("New(%q) error = %v, want ErrInvalidPattern", pattern, err)
			}
		})
	}
}

func TestDateTimeFormatterFieldBoundaries(t *testing.T) {
	value := time.Date(2026, time.January, 11, 12, 7, 5, 123000000, time.UTC)
	literal := strings.Repeat("点", 128) + " at Monday"
	tests := []struct {
		pattern string
		text    string
	}{
		{
			pattern: "yyyyMMddHHmmssSSS",
			text:    "20260111120705123",
		},
		{
			pattern: "yyyyMMMMEEEddHHmmssSSS",
			text:    "2026JanuarySun11120705123",
		},
		{
			pattern: "yyyyMMdd'" + literal + "'HHmmssSSS",
			text:    "20260111" + literal + "120705123",
		},
	}
	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			formatter, err := New(test.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if formatted := formatter.Format(value); formatted != test.text {
				t.Fatalf("Format() = %q, want %q", formatted, test.text)
			}
			parsed, err := formatter.Parse(test.text)
			if err != nil {
				t.Fatal(err)
			}
			if !parsed.Equal(value) {
				t.Fatalf("Parse() = %v, want %v", parsed, value)
			}
		})
	}
}

func TestDateTimeFormatterRejectsYearOfEraZero(t *testing.T) {
	if _, err := Date().Parse("0000-01-01"); !errors.Is(err, ErrParse) {
		t.Fatalf("Parse() error = %v, want ErrParse", err)
	}
}

func TestDateTimeFormatterCalendarBoundaries(t *testing.T) {
	for _, test := range []struct {
		text  string
		valid bool
	}{
		{
			text: "1900-02-29",
		},
		{
			text:  "2000-02-29",
			valid: true,
		},
		{
			text: "2100-02-29",
		},
	} {
		t.Run(test.text, func(t *testing.T) {
			parsed, err := Date().Parse(test.text)
			if !test.valid {
				if !errors.Is(err, ErrParse) {
					t.Fatalf("Parse() error = %v, want ErrParse", err)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}
			if got := Date().Format(parsed); got != test.text {
				t.Fatalf("Format(Parse()) = %q, want %q", got, test.text)
			}
		})
	}
}

func TestDateTimeFormatterExpandedYearAndOffsetPrecision(t *testing.T) {
	value := time.Date(10000, time.January, 11, 12, 0, 0, 0, time.FixedZone("west of UTC", -59))

	tests := []struct {
		pattern string
		text    string
	}{
		{
			pattern: "yyyy-MM-dd HH:mm:ss X",
			text:    "+10000-01-11 12:00:00 Z",
		},
		{
			pattern: "yyyy-MM-dd HH:mm:ss XX",
			text:    "+10000-01-11 12:00:00 Z",
		},
		{
			pattern: "yyyy-MM-dd HH:mm:ss XXX",
			text:    "+10000-01-11 12:00:00 Z",
		},
		{
			pattern: "yyyy-MM-dd HH:mm:ss Z",
			text:    "+10000-01-11 12:00:00 +0000",
		},
	}
	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			formatter, err := New(test.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if got := formatter.Format(value); got != test.text {
				t.Fatalf("Format() = %q, want %q", got, test.text)
			}
			parsed, err := formatter.Parse(test.text)
			if err != nil {
				t.Fatal(err)
			}
			want := time.Date(10000, time.January, 11, 12, 0, 0, 0, time.UTC)
			if !parsed.Equal(want) {
				t.Fatalf("Parse() = %v, want %v", parsed, want)
			}
		})
	}
}

func TestDateTimeFormatterFormat(t *testing.T) {
	location := time.FixedZone("UTC+08:30", 8*60*60+30*60)
	value := time.Date(2026, time.December, 19, 15, 7, 5, 123456789, location)

	tests := []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "date and padded time",
			pattern: "yyyy-MM-dd HH:mm:ss",
			want:    "2026-12-19 15:07:05",
		},
		{
			name:    "unpadded fields",
			pattern: "y-M-d H:m:s",
			want:    "2026-12-19 15:7:5",
		},
		{
			name:    "reduced year",
			pattern: "yy",
			want:    "26",
		},
		{
			name:    "fractional second",
			pattern: "ss.SSSSSSSSS",
			want:    "05.123456789",
		},
		{
			name:    "offset with minutes",
			pattern: "X XX XXX Z",
			want:    "+0830 +0830 +08:30 +0830",
		},
		{
			name:    "quoted Go layout words",
			pattern: "yyyy 'Monday at' EEEE",
			want:    "2026 Monday at Saturday",
		},
		{
			name:    "quoted apostrophe",
			pattern: "yyyy''MM",
			want:    "2026'12",
		},
		{
			name:    "English text fields",
			pattern: "MMMM MMM EEEE E hh a",
			want:    "December Dec Saturday Sat 03 PM",
		},
		{
			name:    "Chinese literals",
			pattern: DateTimeCNPattern,
			want:    "2026年12月19日 15时07分05秒",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			formatter, err := New(test.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if got := formatter.Format(value); got != test.want {
				t.Fatalf("Format() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDateTimeFormatterParse(t *testing.T) {
	t.Run("two digit year uses 2000 base", func(t *testing.T) {
		formatter, err := New("yy-MM-dd")
		if err != nil {
			t.Fatal(err)
		}
		got, err := formatter.Parse("26-12-19")
		if err != nil {
			t.Fatal(err)
		}
		if got.Year() != 2026 {
			t.Fatalf("year = %d, want 2026", got.Year())
		}
	})

	t.Run("quoted text and offset", func(t *testing.T) {
		formatter, err := New("yyyy-MM-dd 'at Monday' HH:mm:ss XXX")
		if err != nil {
			t.Fatal(err)
		}
		got, err := formatter.Parse("2026-12-19 at Monday 15:07:05 +08:30")
		if err != nil {
			t.Fatal(err)
		}
		_, offset := got.Zone()
		if offset != 8*60*60+30*60 {
			t.Fatalf("zone offset = %d, want %d", offset, 8*60*60+30*60)
		}
		if got.Hour() != 15 || got.Minute() != 7 || got.Second() != 5 {
			t.Fatalf("parsed clock = %s, want 15:07:05", got.Format("15:04:05"))
		}
	})

	t.Run("offset patterns follow Java widths", func(t *testing.T) {
		for pattern, input := range map[string]string{
			"X":   "+08",
			"XX":  "+0800",
			"XXX": "+08:00",
		} {
			formatter, err := New(pattern)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := formatter.Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q) with %q: %v", input, pattern, err)
			}
			_, offset := parsed.Zone()
			if offset != 8*60*60 {
				t.Errorf("offset for %q = %d, want %d", pattern, offset, 8*60*60)
			}
		}
	})

	t.Run("fractional second", func(t *testing.T) {
		formatter, err := New("yyyy-MM-dd HH:mm:ss.SSSSSSSSS")
		if err != nil {
			t.Fatal(err)
		}
		got, err := formatter.Parse("2026-12-19 15:07:05.123456789")
		if err != nil {
			t.Fatal(err)
		}
		if got.Nanosecond() != 123456789 {
			t.Fatalf("nanosecond = %d, want 123456789", got.Nanosecond())
		}
	})

	t.Run("missing zone defaults to UTC", func(t *testing.T) {
		formatter, err := New("yyyy-MM-dd HH:mm:ss")
		if err != nil {
			t.Fatal(err)
		}
		got, err := formatter.Parse("2026-12-19 15:07:05")
		if err != nil {
			t.Fatal(err)
		}
		if got.Location() != time.UTC {
			t.Fatalf("location = %v, want UTC", got.Location())
		}
	})

	t.Run("missing zone uses requested location", func(t *testing.T) {
		formatter, err := New("yyyy-MM-dd HH:mm:ss")
		if err != nil {
			t.Fatal(err)
		}
		location := time.FixedZone("UTC+08", 8*60*60)
		got, err := formatter.ParseInLocation("2026-12-19 15:07:05", location)
		if err != nil {
			t.Fatal(err)
		}
		if got.Location() != location {
			t.Fatalf("location = %v, want supplied location", got.Location())
		}
	})
}

func TestDateTimeFormatterRejectsInvalidPatternsAndValues(t *testing.T) {
	for _, pattern := range []string{"", "yyyy-MM-dd G", "yyyy-SSSSSSSSSS", "yyyy 'unterminated"} {
		t.Run(pattern, func(t *testing.T) {
			if _, err := New(pattern); !errors.Is(err, ErrInvalidPattern) {
				t.Fatalf("New(%q) error = %v, want ErrInvalidPattern", pattern, err)
			}
		})
	}

	formatter, err := New("yyyy-MM-dd")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := formatter.Parse("2026-02-30"); !errors.Is(err, ErrParse) {
		t.Fatalf("Parse() error = %v, want ErrParse", err)
	}
	if _, err := formatter.ParseInLocation("2026-12-19", nil); !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("ParseInLocation() error = %v, want ErrInvalidLocation", err)
	}
}

func TestDateTimeFormatterOffsetGrammar(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		offset  time.Duration
		invalid bool
	}{
		{
			pattern: "X",
			input:   "Z",
		},
		{
			pattern: "X",
			input:   "-0530",
			offset:  -5*time.Hour - 30*time.Minute,
		},
		{
			pattern: "XX",
			input:   "+1800",
			offset:  18 * time.Hour,
		},
		{
			pattern: "XXX",
			input:   "-18:00",
			offset:  -18 * time.Hour,
		},
		{
			pattern: "Z",
			input:   "+0000",
		},
		{
			pattern: "Z",
			input:   "Z",
			invalid: true,
		},
		{
			pattern: "X",
			input:   "+05:30",
			invalid: true,
		},
		{
			pattern: "XX",
			input:   "+053045",
			invalid: true,
		},
		{
			pattern: "XXX",
			input:   "+05:30:45",
			invalid: true,
		},
		{
			pattern: "XXX",
			input:   "+18:01",
			invalid: true,
		},
		{
			pattern: "XXX",
			input:   "+05:60",
			invalid: true,
		},
		{
			pattern: "XXX",
			input:   "+19:00",
			invalid: true,
		},
	}

	for _, test := range tests {
		t.Run(test.pattern+"/"+test.input, func(t *testing.T) {
			formatter, err := New(test.pattern)
			if err != nil {
				t.Fatal(err)
			}

			value, err := formatter.Parse(test.input)
			if test.invalid {
				if !errors.Is(err, ErrParse) {
					t.Fatalf("Parse(%q) error = %v, want ErrParse", test.input, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}

			_, offset := value.Zone()
			if actual := time.Duration(offset) * time.Second; actual != test.offset {
				t.Fatalf("offset = %s, want %s", actual, test.offset)
			}
			if formatted := formatter.Format(value); formatted != test.input {
				t.Fatalf("Format() = %q, want %q", formatted, test.input)
			}
		})
	}
}

func TestDateTimeFormatterCanBeSharedConcurrently(t *testing.T) {
	formatter, err := New("yyyy-MM-dd HH:mm:ss.SSS XXX")
	if err != nil {
		t.Fatal(err)
	}
	value := time.Date(2026, time.December, 19, 15, 7, 5, 123000000, time.FixedZone("UTC+08", 8*60*60))
	want := "2026-12-19 15:07:05.123 +08:00"

	var waitGroup sync.WaitGroup
	for range 12 {
		waitGroup.Go(func() {
			for range 100 {
				if got := formatter.Format(value); got != want {
					t.Errorf("Format() = %q, want %q", got, want)
					return
				}
				parsed, err := formatter.Parse(want)
				if err != nil || !parsed.Equal(value) {
					t.Errorf("Parse() = (%v, %v), want (%v, nil)", parsed, err, value)
					return
				}
			}
		})
	}
	waitGroup.Wait()
}
