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
	"reflect"
	"regexp"
	"testing"
)

// FuzzSplitWords checks splitWords against the regular expression that
// defines its tokens.
func FuzzSplitWords(f *testing.F) {
	re := regexp.MustCompile(`(?:[^\p{L}\p{M}\p{N}]|[\p{L}\p{M}\p{N}_]+)[\s\p{Z}\v\x{0085}]*`)
	for _, s := range []string{
		"I hear it's very cold.",
		"_foo foo_bar __",
		" \tleading spaces",
		"a\u00a0\u0085\u2003\u2028\u2029b",
		"cafe\u0301 e\u0301 \u0645\u0631\u062d\u0628\u0627 \u0663\u0664",
		"\U0001f469\u200d\U0001f4bb\uff01\n",
		"\xff\xfe a\x80b \xe2\x82",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if got, want := splitWords(s), re.FindAllString(s, -1); !reflect.DeepEqual(got, want) {
			t.Fatalf("splitWords(%q) = %q, want %q", s, got, want)
		}
	})
}
