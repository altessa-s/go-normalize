// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package modifiers_test

import (
	"testing"

	"github.com/altessa-s/go-normalize/modifiers"
)

func BenchmarkSlugify(b *testing.B) {
	const input = "  Привет, Київ! Қазақ тілі, café Straße ＣＩ 🚀 2026"

	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		modifiers.Slugify(input, "", -1)
	}
}
