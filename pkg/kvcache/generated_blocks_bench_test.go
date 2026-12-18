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

package kvcache

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/go-logr/logr"
	"github.com/llm-d/llm-d-inference-sim/pkg/api"
	"github.com/llm-d/llm-d-inference-sim/pkg/common"
)

// BenchmarkOnTokenGenerated feeds back every output token of one request, as
// the simulator does while it streams the response. Each request generates
// new blocks, and the cache evicts once it is full.
func BenchmarkOnTokenGenerated(b *testing.B) {
	const blockSize = 16
	const outputLen = 1024
	for _, promptLen := range []int{1024, 8192, 32768} {
		b.Run(fmt.Sprintf("prompt_%d", promptLen), func(b *testing.B) {
			helper, err := NewKVCacheHelper(b.Context(), &common.Configuration{
				IP: localhost, Model: common.TestModelName,
				KVCache: common.KVCacheConfig{
					KVCacheSize:    2 * (promptLen + outputLen) / blockSize,
					TokenBlockSize: blockSize,
					EventBatchSize: 1,
				},
			}, logr.Discard(), nil, nil, nil)
			if err != nil {
				b.Fatal(err)
			}
			go helper.Run(b.Context())
			prompt := make([]uint32, promptLen)
			for i := range prompt {
				prompt[i] = uint32(i)
			}
			output := make([]uint32, outputLen)
			b.ReportAllocs()
			for n := 0; b.Loop(); n++ {
				b.StopTimer()
				// distinct output tokens, so that the generated blocks are new
				for i := range output {
					output[i] = uint32(promptLen + n*outputLen + i)
				}
				var req api.ChatCompletionsRequest
				req.SetDisplayedModel(common.TestModelName)
				req.SetRequestID(strconv.Itoa(n))
				req.SetTokenizedPrompt(&api.Tokenized{Tokens: prompt})
				if _, _, err := helper.OnRequestStart(&req, 0); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				for emitted := range output {
					if err := helper.OnTokenGenerated(&req, output[:emitted]); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				if err := helper.OnRequestEnd(req.GetRequestID()); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
			}
		})
	}
}
