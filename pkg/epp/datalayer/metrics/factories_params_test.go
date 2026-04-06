/*
Copyright 2025 The Kubernetes Authors.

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

package metrics

import (
	"encoding/json"
	"testing"
)

func TestModelServerExtractorParamsUnmarshal(t *testing.T) {
	var cfg modelServerExtractorParams
	input := []byte(`{
		"queuedRequestsSpec": "custom:queue_total",
		"runningRequestsSpec": "custom:running_total",
		"kvUsageSpec": "custom:kv_usage",
		"loraSpec": "custom:lora_info",
		"cacheInfoSpec": "custom:cache_info",
		"preemptionCountSpec": "custom:preemptions_total"
	}`)

	if err := json.Unmarshal(input, &cfg); err != nil {
		t.Fatalf("failed to unmarshal extractor params: %v", err)
	}

	if cfg.QueueRequestsSpec != "custom:queue_total" {
		t.Fatalf("unexpected QueueRequestsSpec: got=%q", cfg.QueueRequestsSpec)
	}
	if cfg.RunningRequestsSpec != "custom:running_total" {
		t.Fatalf("unexpected RunningRequestsSpec: got=%q", cfg.RunningRequestsSpec)
	}
	if cfg.KVUsageSpec != "custom:kv_usage" {
		t.Fatalf("unexpected KVUsageSpec: got=%q", cfg.KVUsageSpec)
	}
	if cfg.LoRASpec != "custom:lora_info" {
		t.Fatalf("unexpected LoRASpec: got=%q", cfg.LoRASpec)
	}
	if cfg.CacheInfoSpec != "custom:cache_info" {
		t.Fatalf("unexpected CacheInfoSpec: got=%q", cfg.CacheInfoSpec)
	}
	if cfg.PreemptionCountSpec != "custom:preemptions_total" {
		t.Fatalf("unexpected PreemptionCountSpec: got=%q", cfg.PreemptionCountSpec)
	}
}

