package jwtprocessor

import (
	"context"
	"fmt"
	"strings"

	"go.opentelemetry.io/collector/client"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/collector/processor"
	"go.opentelemetry.io/collector/processor/processorhelper"
	"go.uber.org/zap"
)

type Config struct{}

func (c *Config) Validate() error {
	return nil
}

func NewFactory() processor.Factory {
	return processor.NewFactory(
		component.MustNewType("vardumpprocessor"),
		func() component.Config {
			return &Config{}
		},
		processor.WithLogs(createLog, component.StabilityLevelAlpha),
		processor.WithMetrics(createMetrics, component.StabilityLevelAlpha),
		processor.WithTraces(createTrace, component.StabilityLevelAlpha),
	)
}

func logClient(set processor.Settings, ctx context.Context) {
	info := client.FromContext(ctx)
	var fields []zap.Field
	for k := range info.Metadata.Keys() {
		fields = append(fields, zap.String(
			fmt.Sprintf("metadata.%s", k),
			strings.Join(info.Metadata.Get(k), ";"),
		))
	}
	if info.Auth != nil {
		for _, k := range info.Auth.GetAttributeNames() {
			fields = append(fields, zap.Any(
				fmt.Sprintf("auth.%s", k),
				info.Auth.GetAttribute(k),
			))
		}
	}
	fields = append(fields, zap.String("client.address", info.Addr.String()))
	set.Logger.Debug("vardumpprocessor", zap.Any("client", fields))
}

func createLog(ctx context.Context, set processor.Settings, cfg component.Config, next consumer.Logs) (processor.Logs, error) {
	return processorhelper.NewLogs(
		ctx,
		set,
		cfg,
		next,
		func(ctx context.Context, ld plog.Logs) (plog.Logs, error) {
			logClient(set, ctx)
			return ld, nil
		},
	)
}

func createMetrics(ctx context.Context, set processor.Settings, cfg component.Config, next consumer.Metrics) (processor.Metrics, error) {
	return processorhelper.NewMetrics(
		ctx,
		set,
		cfg,
		next,
		func(ctx context.Context, metrics pmetric.Metrics) (pmetric.Metrics, error) {
			logClient(set, ctx)
			return metrics, nil
		},
	)
}

func createTrace(ctx context.Context, set processor.Settings, cfg component.Config, next consumer.Traces) (processor.Traces, error) {
	return processorhelper.NewTraces(
		ctx,
		set,
		cfg,
		next,
		func(ctx context.Context, traces ptrace.Traces) (ptrace.Traces, error) {
			logClient(set, ctx)
			return traces, nil
		},
	)
}
