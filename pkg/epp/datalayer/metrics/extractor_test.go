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
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	dto "github.com/prometheus/client_model/go"
	"google.golang.org/protobuf/proto"
	"k8s.io/utils/ptr"

	fwkdl "sigs.k8s.io/gateway-api-inference-extension/pkg/epp/framework/interface/datalayer"
	eppmetrics "sigs.k8s.io/gateway-api-inference-extension/pkg/epp/metrics"
)

const (
	// use hardcoded values - importing causes cycle
	defaultTotalQueuedRequestsMetric    = "vllm:num_requests_waiting"
	defaultTotalRunningRequestsMetric   = "vllm:num_requests_running"
	defaultKvCacheUsagePercentageMetric = "vllm:kv_cache_usage_perc"
	defaultLoraInfoMetric               = "vllm:lora_requests_info"
	defaultCacheInfoMetric              = "vllm:cache_config_info"
	defaultPreemptionCountMetric        = "vllm:num_preemptions_total"
)

func TestExtractorExtract(t *testing.T) {
	ctx := context.Background()

	if _, err := NewModelServerExtractor("vllm: dummy", "", "", "", "", ""); err == nil {
		t.Error("expected to fail to create extractor with invalid specification")
	}

	extractor, err := NewModelServerExtractor(defaultTotalQueuedRequestsMetric, defaultTotalRunningRequestsMetric,
		defaultKvCacheUsagePercentageMetric, defaultLoraInfoMetric, defaultCacheInfoMetric, defaultPreemptionCountMetric)
	if err != nil {
		t.Fatalf("failed to create extractor: %v", err)
	}

	if exType := extractor.TypedName().Type; exType == "" {
		t.Error("empty extractor type")
	}

	if exName := extractor.TypedName().Name; exName == "" {
		t.Error("empty extractor name")
	}

	if inputType := extractor.ExpectedInputType(); inputType != PrometheusMetricType {
		t.Errorf("incorrect expected input type: %v", inputType)
	}

	ep := fwkdl.NewEndpoint(nil, nil)
	if ep == nil {
		t.Fatal("expected non-nil endpoint")
	}

	tests := []struct {
		name    string
		data    any
		wantErr bool
		updated bool // whether metrics are expected to change
	}{
		{
			name:    "nil data",
			data:    nil,
			wantErr: true,
			updated: false,
		},
		{
			name:    "empty PrometheusMetricMap",
			data:    PrometheusMetricMap{},
			wantErr: true,  // errors when metrics are missing
			updated: false, // and also not updated...
		},
		{
			name: "single valid metric",
			data: PrometheusMetricMap{
				defaultTotalQueuedRequestsMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Gauge: &dto.Gauge{Value: ptr.To(5.0)},
						},
					},
				},
			},
			wantErr: true, // missing metrics can return an error
			updated: true, // but should still update
		},
		{
			name: "multiple valid metrics",
			data: PrometheusMetricMap{
				defaultTotalQueuedRequestsMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Gauge: &dto.Gauge{Value: ptr.To(5.0)},
						},
					},
				},
				defaultTotalRunningRequestsMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Gauge: &dto.Gauge{Value: ptr.To(1.0)},
						},
					},
				},
				defaultKvCacheUsagePercentageMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Gauge: &dto.Gauge{Value: ptr.To(0.5)},
						},
					},
				},
				defaultLoraInfoMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Label: []*dto.LabelPair{
								{
									Name:  proto.String(LoraInfoRunningAdaptersMetricName),
									Value: proto.String("lora1"),
								},
								{
									Name:  proto.String(LoraInfoWaitingAdaptersMetricName),
									Value: proto.String("lora2"),
								},
								{
									Name:  proto.String(LoraInfoMaxAdaptersMetricName),
									Value: proto.String("1"),
								},
							},
						},
					},
				},
				defaultCacheInfoMetric: &dto.MetricFamily{
					Type: dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{
						{
							Label: []*dto.LabelPair{
								{
									Name:  proto.String(CacheConfigBlockSizeInfoMetricName),
									Value: proto.String("16"),
								},
								{
									Name:  proto.String(CacheConfigNumGPUBlocksMetricName),
									Value: proto.String("1024"),
								},
							},
							Gauge: &dto.Gauge{Value: ptr.To(1.0)},
						},
					},
				},
				defaultPreemptionCountMetric: &dto.MetricFamily{
					Type: dto.MetricType_COUNTER.Enum(),
					Metric: []*dto.Metric{
						{
							Counter: &dto.Counter{Value: ptr.To(7.0)},
						},
					},
				},
			},
			wantErr: false,
			updated: true,
		},
		{
			name: "preemption counter metric",
			data: PrometheusMetricMap{
				defaultPreemptionCountMetric: &dto.MetricFamily{
					Type: dto.MetricType_COUNTER.Enum(),
					Metric: []*dto.Metric{
						{
							Counter: &dto.Counter{Value: ptr.To(7.0)},
						},
					},
				},
			},
			wantErr: true, // missing other metrics
			updated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Extract panicked: %v", r)
				}
			}()

			before := ep.GetMetrics().Clone()
			err := extractor.Extract(ctx, tt.data, ep)
			after := ep.GetMetrics()

			if tt.wantErr && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if tt.updated {
				if diff := cmp.Diff(before, after); diff == "" {
					t.Errorf("expected metrics to be updated, but no change detected")
				}
			} else {
				if diff := cmp.Diff(before, after); diff != "" {
					t.Errorf("expected no metrics update, but got changes:\n%s", diff)
				}
			}
		})
	}
}

func TestExtractorExtractPreemptionOnlyConfigured(t *testing.T) {
	ctx := context.Background()

	extractor, err := NewModelServerExtractor("", "", "", "", "", defaultPreemptionCountMetric)
	if err != nil {
		t.Fatalf("failed to create extractor: %v", err)
	}

	ep := fwkdl.NewEndpoint(nil, nil)
	if ep == nil {
		t.Fatal("expected non-nil endpoint")
	}

	err = extractor.Extract(ctx, PrometheusMetricMap{
		defaultPreemptionCountMetric: &dto.MetricFamily{
			Type: dto.MetricType_COUNTER.Enum(),
			Metric: []*dto.Metric{
				{
					Counter: &dto.Counter{Value: ptr.To(7.0)},
				},
			},
		},
	}, ep)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	got := ep.GetMetrics()
	if got.PreemptionCount != 7 {
		t.Fatalf("unexpected preemption count: got=%d want=%d", got.PreemptionCount, 7)
	}
	if got.UpdateTime.IsZero() {
		t.Fatal("expected UpdateTime to be set after preemption update")
	}
}

func TestProducesIncludesPreemptionCount(t *testing.T) {
	produced := Produces()
	value, ok := produced[eppmetrics.PreemptionCountKey]
	if !ok {
		t.Fatalf("expected %q in produced map", eppmetrics.PreemptionCountKey)
	}
	if _, ok := value.(int); !ok {
		t.Fatalf("expected %q to have int type, got %T", eppmetrics.PreemptionCountKey, value)
	}
}

func TestExtractorExtractPreemptionValidation(t *testing.T) {
	ctx := context.Background()

	extractor, err := NewModelServerExtractor("", "", "", "", "", defaultPreemptionCountMetric)
	if err != nil {
		t.Fatalf("failed to create extractor: %v", err)
	}

	tests := []struct {
		name    string
		metric  *dto.Metric
		mtype   dto.MetricType
		wantErr string
	}{
		{
			name:    "fractional preemption value",
			metric:  &dto.Metric{Counter: &dto.Counter{Value: ptr.To(7.5)}},
			mtype:   dto.MetricType_COUNTER,
			wantErr: "must be an integer",
		},
		{
			name:    "negative preemption value",
			metric:  &dto.Metric{Counter: &dto.Counter{Value: ptr.To(-1.0)}},
			mtype:   dto.MetricType_COUNTER,
			wantErr: "must be non-negative",
		},
		{
			name:    "unsupported preemption metric type",
			metric:  &dto.Metric{Untyped: &dto.Untyped{Value: ptr.To(2.0)}},
			mtype:   dto.MetricType_UNTYPED,
			wantErr: "must be gauge or counter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ep := fwkdl.NewEndpoint(nil, nil)
			if ep == nil {
				t.Fatal("expected non-nil endpoint")
			}

			err := extractor.Extract(ctx, PrometheusMetricMap{
				defaultPreemptionCountMetric: {
					Type: tt.mtype.Enum(),
					Metric: []*dto.Metric{
						tt.metric,
					},
				},
			}, ep)

			if err == nil {
				t.Fatal("expected extraction error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error to contain %q, got %v", tt.wantErr, err)
			}

			got := ep.GetMetrics()
			if got.PreemptionCount != 0 {
				t.Fatalf("preemption count should not be updated on invalid input: got=%d", got.PreemptionCount)
			}
			if !got.UpdateTime.IsZero() {
				t.Fatal("update time should stay zero when extraction fails for all configured metrics")
			}
		})
	}
}

func TestExtractorExtractLoRAResetsMaxWhenLabelMissing(t *testing.T) {
	ctx := context.Background()

	extractor, err := NewModelServerExtractor("", "", "", defaultLoraInfoMetric, "", "")
	if err != nil {
		t.Fatalf("failed to create extractor: %v", err)
	}

	ep := fwkdl.NewEndpoint(nil, nil)
	if ep == nil {
		t.Fatal("expected non-nil endpoint")
	}

	err = extractor.Extract(ctx, PrometheusMetricMap{
		defaultLoraInfoMetric: {
			Type: dto.MetricType_GAUGE.Enum(),
			Metric: []*dto.Metric{
				{
					Label: []*dto.LabelPair{
						{Name: proto.String(LoraInfoRunningAdaptersMetricName), Value: proto.String("lora-a")},
						{Name: proto.String(LoraInfoMaxAdaptersMetricName), Value: proto.String("3")},
					},
				},
			},
		},
	}, ep)
	if err != nil {
		t.Fatalf("unexpected error on first extract: %v", err)
	}

	err = extractor.Extract(ctx, PrometheusMetricMap{
		defaultLoraInfoMetric: {
			Type: dto.MetricType_GAUGE.Enum(),
			Metric: []*dto.Metric{
				{
					Label: []*dto.LabelPair{
						{Name: proto.String(LoraInfoRunningAdaptersMetricName), Value: proto.String("lora-b")},
					},
				},
			},
		},
	}, ep)
	if err != nil {
		t.Fatalf("unexpected error on second extract: %v", err)
	}

	got := ep.GetMetrics()
	if got.MaxActiveModels != 0 {
		t.Fatalf("expected max active models to reset to 0 when label is missing, got %d", got.MaxActiveModels)
	}
	if diff := cmp.Diff(map[string]int{"lora-b": 0}, got.ActiveModels); diff != "" {
		t.Fatalf("unexpected active models (-want +got):\n%s", diff)
	}
}

func TestExtractorExtractCacheInfoResetsNumGPUBlocksWhenLabelMissing(t *testing.T) {
	ctx := context.Background()

	extractor, err := NewModelServerExtractor("", "", "", "", defaultCacheInfoMetric, "")
	if err != nil {
		t.Fatalf("failed to create extractor: %v", err)
	}

	ep := fwkdl.NewEndpoint(nil, nil)
	if ep == nil {
		t.Fatal("expected non-nil endpoint")
	}

	err = extractor.Extract(ctx, PrometheusMetricMap{
		defaultCacheInfoMetric: {
			Type: dto.MetricType_GAUGE.Enum(),
			Metric: []*dto.Metric{
				{
					Label: []*dto.LabelPair{
						{Name: proto.String(CacheConfigBlockSizeInfoMetricName), Value: proto.String("16")},
						{Name: proto.String(CacheConfigNumGPUBlocksMetricName), Value: proto.String("1024")},
					},
					Gauge: &dto.Gauge{Value: ptr.To(1.0)},
				},
			},
		},
	}, ep)
	if err != nil {
		t.Fatalf("unexpected error on first extract: %v", err)
	}

	err = extractor.Extract(ctx, PrometheusMetricMap{
		defaultCacheInfoMetric: {
			Type: dto.MetricType_GAUGE.Enum(),
			Metric: []*dto.Metric{
				{
					Label: []*dto.LabelPair{
						{Name: proto.String(CacheConfigBlockSizeInfoMetricName), Value: proto.String("32")},
					},
					Gauge: &dto.Gauge{Value: ptr.To(1.0)},
				},
			},
		},
	}, ep)
	if err != nil {
		t.Fatalf("unexpected error on second extract: %v", err)
	}

	got := ep.GetMetrics()
	if got.CacheBlockSize != 32 {
		t.Fatalf("unexpected cache block size: got=%d want=%d", got.CacheBlockSize, 32)
	}
	if got.CacheNumGPUBlocks != 0 {
		t.Fatalf("expected cache num GPU blocks to reset to 0 when label is missing, got %d", got.CacheNumGPUBlocks)
	}
}
