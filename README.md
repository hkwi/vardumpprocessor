OpenTelemetry collector processor to dump client metadata, etc.

OpenTelemetry pipeline has metadata, which may be accessed from
modules, for example attributeprocessor.
This vardumpprocessor logs dump of metadata, auth, client.address
to know what is in the pipeline.

# Build
Use opentelemetry collector builder to use this module.

# Configuration
Use vardumpprocessor in pipeline, with DEBUG level logging.

```
receivers:
  otlp:
    protocols:
      http:
        include_metadata: true
      grpc:
        include_metadata: true

processors:
  vardumpprocessor:

exporters:
  debug:

service:
  pipelines:
    logs:
      receivers: [otlp]
      processors: [vardumpprocessor]
      exporters: [debug]
  telemetry:
    logs:
      level: DEBUG
    metrics:
      level: none
```

