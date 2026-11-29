// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package modifiers_test

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/altessa-s/go-normalize/modifiers"
)

func TestSlugify(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		sep   string
		max   int
		want  string
	}{
		{name: "Russian", input: "Съешь ещё этих щук", max: -1, want: "sieesh-eshche-etikh-shchuk"},
		{name: "Ukrainian", input: "Ґанок, Євген, Київ", max: -1, want: "ganok-ievgen-kiiv"},
		{name: "Belarusian", input: "У Еўропе, ў Беларусі", max: -1, want: "u-europe-u-belarusi"},
		{name: "Kazakh", input: "Ә Ғ Қ Ң Ө Ұ Ү Һ І", max: -1, want: "a-g-k-n-o-u-u-h-i"},
		{name: "mixed", input: "  Привет, Café! Straße Æ Ø Ł 42", max: -1, want: "privet-cafe-strasse-ae-o-l-42"},
		{name: "decomposed", input: "Е\u0308 и\u0306 і\u0308 у\u0306 Cafe\u0301", max: -1, want: "e-i-i-u-cafe"},
		{name: "compatibility", input: "ＦＯＯ ① ½ A⑵B oﬃce ᵃ", max: -1, want: "foo-1-1-2-a-2-b-office-a"},
		{name: "emoji", input: "🚀 go👩‍💻now 👍", max: -1, want: "go-now"},
		{name: "empty", max: -1},
		{name: "symbols", input: "_.!? 💥", max: -1},
		{name: "ignored", input: "Ь\u0301", max: -1},
		{name: "other scripts", input: "go Ελληνικά 中文 now", max: -1, want: "go-now"},
		{name: "invalid UTF-8", input: "one\xfftwo", max: -1, want: "one-two"},
		{name: "custom separator", input: "Foo...Bar Baz", sep: "_", max: -1, want: "foo_bar_baz"},
		{name: "exact limit", input: "one two", max: 7, want: "one-two"},
		{name: "separator at limit", input: "one two", max: 4, want: "one"},
		{name: "partial second word", input: "one twenty", max: 7, want: "one"},
		{name: "partial first word", input: "long short", max: 3},
		{name: "expansion at limit", input: "a Щ", max: 5, want: "a"},
		{name: "limit inside decomposition", input: "a½", max: 3, want: "a1"},
		{name: "zero limit", input: "one", max: 0},
		{name: "multibyte separator fits", input: "a b c", sep: "·", max: 4, want: "a·b"},
		{name: "multibyte separator exceeds limit", input: "a b", sep: "·", max: 3, want: "a"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := modifiers.Slugify(tc.input, tc.sep, tc.max); got != tc.want {
				t.Errorf("Slugify(%q, %q, %d) = %q, want %q", tc.input, tc.sep, tc.max, got, tc.want)
			}
		})
	}
}

func TestSlugInvalidMax(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "bad", "-1", "999999999999999999999"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()

			result := modifiers.Slug(reflect.ValueOf("Example"), map[string]string{"max": raw})
			if !errors.Is(result.Err, modifiers.ErrInvalidParameter) {
				t.Errorf("Slug with max %q returned %v, want ErrInvalidParameter", raw, result.Err)
			}
		})
	}
}

func FuzzSlugify(f *testing.F) {
	valid := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	f.Add("Привет, Café! 🚀 42", uint8(14))
	f.Add("Ә Ғ Қ Ң Ө Ұ Ү Һ І", uint8(0))
	f.Add("Ї ї ґ Ў ў Щ", uint8(10))
	f.Add("ＦＯＯ ① ½ A⑵B", uint8(8))
	f.Add("a\xffb", uint8(3))
	f.Add("", uint8(0))
	f.Add("💥?!", uint8(2))

	f.Fuzz(func(t *testing.T, input string, maxBytes uint8) {
		full := modifiers.Slugify(input, "", -1)
		if full != "" && !valid.MatchString(full) {
			t.Fatalf("Slugify(%q) = %q, want an ASCII slug", input, full)
		}

		if got := modifiers.Slugify(full, "", -1); got != full {
			t.Fatalf("Slugify(%q) = %q, want an unchanged slug", full, got)
		}

		want := full
		limit := int(maxBytes)

		if len(full) > limit {
			// A separator at index limit marks a word that fits exactly.
			end := strings.LastIndexByte(full[:limit+1], '-')
			want = full[:max(end, 0)]
		}

		if got := modifiers.Slugify(input, "", limit); got != want {
			t.Fatalf("Slugify(%q, empty sep, %d) = %q, want %q", input, limit, got, want)
		}
	})
}
