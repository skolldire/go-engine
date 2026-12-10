module example.com/preset-full-composed

go 1.27.0

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/skolldire/go-engine/aws/core v0.1.3 // indirect
	github.com/skolldire/go-engine/aws/queue v0.2.3 // indirect
	github.com/skolldire/go-engine/client v0.1.0 // indirect
	github.com/skolldire/go-engine/concurrency v0.1.0 // indirect
	github.com/skolldire/go-engine/config v0.1.0 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/database/redis/native v0.1.2 // indirect
	github.com/skolldire/go-engine/engine v0.1.0 // indirect
	github.com/skolldire/go-engine/engine/providers/aws/queue v0.1.3 // indirect
	github.com/skolldire/go-engine/engine/providers/redis v0.1.2 // indirect
	github.com/skolldire/go-engine/engine/providers/telemetry v0.1.2 // indirect
	github.com/skolldire/go-engine/health v0.1.0 // indirect
	github.com/skolldire/go-engine/presets/aws v0.1.3 // indirect
	github.com/skolldire/go-engine/presets/httpapi v0.1.0 // indirect
	github.com/skolldire/go-engine/retry v0.2.0 // indirect
	github.com/skolldire/go-engine/router v0.1.0 // indirect
	github.com/skolldire/go-engine/router/operations v0.1.0 // indirect
	github.com/skolldire/go-engine/router/otel v0.1.2 // indirect
	github.com/skolldire/go-engine/telemetry/otel v0.1.2 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/skolldire/go-engine/aws/core => ../../../../../aws/core

replace github.com/skolldire/go-engine/aws/queue => ../../../../../aws/queue

replace github.com/skolldire/go-engine/concurrency => ../../../../../concurrency

replace github.com/skolldire/go-engine/config => ../../../../../config

replace github.com/skolldire/go-engine/database/atomic => ../../../../../database/atomic

replace github.com/skolldire/go-engine/database/redis/native => ../../../../../database/redis/native

replace github.com/skolldire/go-engine/engine => ../../../../../engine

replace github.com/skolldire/go-engine/engine/providers/aws/queue => ../../../../../engine/providers/aws/queue

replace github.com/skolldire/go-engine/engine/providers/redis => ../../../../../engine/providers/redis

replace github.com/skolldire/go-engine/engine/providers/telemetry => ../../../../../engine/providers/telemetry

replace github.com/skolldire/go-engine/health => ../../../../../health

replace github.com/skolldire/go-engine/presets/aws => ../../../../../presets/aws

replace github.com/skolldire/go-engine/presets/full => ../../../../../presets/full

replace github.com/skolldire/go-engine/presets/httpapi => ../../../../../presets/httpapi

replace github.com/skolldire/go-engine/router => ../../../../../router

replace github.com/skolldire/go-engine/router/operations => ../../../../../router/operations

replace github.com/skolldire/go-engine/router/otel => ../../../../../router/otel

replace github.com/skolldire/go-engine/telemetry/otel => ../../../../../telemetry/otel

replace github.com/skolldire/go-engine/client => ../../../../../client

require github.com/skolldire/go-engine/presets/full v0.1.3

replace github.com/skolldire/go-engine/retry => ../../../../../retry
