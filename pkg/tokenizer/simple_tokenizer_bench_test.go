/*
Copyright 2026 The llm-d-inference-sim Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tokenizer

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkSimpleTokenizerRenderText(b *testing.B) {
	// 18 tokens
	const sentence = "The simulator splits text into pseudo-tokens, then hashes each one; caf\u00e9 na\u00efve 42.\n"
	for _, tokens := range []int{1008, 32760} {
		text := strings.Repeat(sentence, tokens/18)
		b.Run(fmt.Sprintf("tokens_%d", tokens), func(b *testing.B) {
			st := NewSimpleTokenizer()
			b.SetBytes(int64(len(text)))
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := st.RenderText(text); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
