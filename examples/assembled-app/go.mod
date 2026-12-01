module github.com/skolldire/go-engine/examples/assembled-app

go 1.27.4

replace github.com/skolldire/go-engine/aws/core => ../../aws/core

replace github.com/skolldire/go-engine/aws/queue => ../../aws/queue

replace github.com/skolldire/go-engine/config => ../../config

replace github.com/skolldire/go-engine/database/atomic => ../../database/atomic

replace github.com/skolldire/go-engine/database/redis/native => ../../database/redis/native

replace github.com/skolldire/go-engine/database/sqlite => ../../database/sqlite

replace github.com/skolldire/go-engine/engine => ../../engine

replace github.com/skolldire/go-engine/engine/providers/aws/queue => ../../engine/providers/aws/queue

replace github.com/skolldire/go-engine/health => ../../health

replace github.com/skolldire/go-engine/presets/httpapi => ../../presets/httpapi

replace github.com/skolldire/go-engine/router => ../../router

replace github.com/skolldire/go-engine/router/otel => ../../router/otel

replace github.com/skolldire/go-engine/router/operations => ../../router/operations

replace github.com/skolldire/go-engine/telemetry/otel => ../../telemetry/otel

replace github.com/skolldire/go-engine/concurrency => ../../concurrency

require (
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.27 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.18 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.0 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.9 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/appconfigdata v1.32.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.25 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/scheduler v1.27.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.13.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.52.0 // indirect
	github.com/aws/smithy-go v1.28.9 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/go-playground/validator/v10 v10.30.6 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/redis/go-redis/v9 v9.23.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/skolldire/go-engine/client v0.0.0 // indirect
	github.com/skolldire/go-engine/concurrency v0.0.0 // indirect
	github.com/skolldire/go-engine/database/redis/native v0.0.0 // indirect
	github.com/skolldire/go-engine/engine/providers/redis v0.0.0 // indirect
	github.com/skolldire/go-engine/engine/providers/telemetry v0.0.0 // indirect
	github.com/skolldire/go-engine/health v0.0.0 // indirect
	github.com/skolldire/go-engine/retry v0.0.0 // indirect
	github.com/skolldire/go-engine/router/operations v0.0.0 // indirect
	github.com/skolldire/go-engine/router/otel v0.0.0 // indirect
	github.com/spf13/afero v1.15.0 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.63.0 // indirect
)

replace github.com/skolldire/go-engine/presets/full => ../../presets/full

replace github.com/skolldire/go-engine/presets/aws => ../../presets/aws

replace github.com/skolldire/go-engine/engine/providers/redis => ../../engine/providers/redis

replace github.com/skolldire/go-engine/engine/providers/telemetry => ../../engine/providers/telemetry

replace github.com/skolldire/go-engine/engine/providers/sqlite => ../../engine/providers/sqlite

replace github.com/skolldire/go-engine/client => ../../client

replace github.com/skolldire/go-engine/retry => ../../retry

replace github.com/skolldire/go-engine/validation => ../../validation

require (
	github.com/aws/aws-sdk-go-v2 v1.48.0
	github.com/aws/aws-sdk-go-v2/service/appconfig v1.54.0
	github.com/aws/aws-sdk-go-v2/service/eventbridge v1.55.11
	github.com/aws/aws-sdk-go-v2/service/iam v1.68.0
	github.com/aws/aws-sdk-go-v2/service/lambda v1.114.4
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.51.0
	github.com/aws/aws-sdk-go-v2/service/sfn v1.53.0
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.0
	github.com/aws/aws-sdk-go-v2/service/ssm v1.82.1
	github.com/skolldire/go-engine/aws/appconfig v0.0.0
	github.com/skolldire/go-engine/aws/core v0.0.0
	github.com/skolldire/go-engine/aws/eventbridge v0.0.0
	github.com/skolldire/go-engine/aws/function v0.0.0
	github.com/skolldire/go-engine/aws/parameterstore v0.0.0
	github.com/skolldire/go-engine/aws/queue v0.0.0
	github.com/skolldire/go-engine/aws/scheduler v0.0.0
	github.com/skolldire/go-engine/aws/secrets v0.0.0
	github.com/skolldire/go-engine/aws/secretsmanager v0.0.0
	github.com/skolldire/go-engine/aws/stepfunctions v0.0.0
	github.com/skolldire/go-engine/config v0.0.0
	github.com/skolldire/go-engine/config/viper v0.0.0
	github.com/skolldire/go-engine/database/atomic v0.0.0
	github.com/skolldire/go-engine/database/sqlite v0.0.0
	github.com/skolldire/go-engine/engine v0.0.0
	github.com/skolldire/go-engine/engine/providers/aws/appconfig v0.0.0
	github.com/skolldire/go-engine/engine/providers/aws/function v0.0.0
	github.com/skolldire/go-engine/engine/providers/aws/queue v0.0.0
	github.com/skolldire/go-engine/engine/providers/sqlite v0.0.0
	github.com/skolldire/go-engine/idempotency v0.0.0
	github.com/skolldire/go-engine/idempotency/sqlite v0.0.0
	github.com/skolldire/go-engine/inbox v0.0.0
	github.com/skolldire/go-engine/inbox/sqlite v0.0.0
	github.com/skolldire/go-engine/outbox v0.0.0
	github.com/skolldire/go-engine/outbox/sqlite v0.0.0
	github.com/skolldire/go-engine/presets/aws v0.0.0
	github.com/skolldire/go-engine/presets/full v0.0.0
	github.com/skolldire/go-engine/presets/httpapi v0.0.0
	github.com/skolldire/go-engine/router v0.0.0
	github.com/skolldire/go-engine/telemetry/otel v0.0.0
	github.com/skolldire/go-engine/validation v0.0.0
	github.com/skolldire/go-engine/validation/playground v0.0.0
	go.opentelemetry.io/otel/sdk v1.47.0
)

replace github.com/skolldire/go-engine/validation/playground => ../../validation/playground

replace github.com/skolldire/go-engine/aws/function => ../../aws/function

replace github.com/skolldire/go-engine/engine/providers/aws/function => ../../engine/providers/aws/function

replace github.com/skolldire/go-engine/aws/secrets => ../../aws/secrets

replace github.com/skolldire/go-engine/aws/parameterstore => ../../aws/parameterstore

replace github.com/skolldire/go-engine/config/viper => ../../config/viper

replace github.com/skolldire/go-engine/aws/secretsmanager => ../../aws/secretsmanager

replace github.com/skolldire/go-engine/aws/stepfunctions => ../../aws/stepfunctions

replace github.com/skolldire/go-engine/aws/eventbridge => ../../aws/eventbridge

replace github.com/skolldire/go-engine/aws/scheduler => ../../aws/scheduler

replace github.com/skolldire/go-engine/outbox => ../../outbox

replace github.com/skolldire/go-engine/outbox/sqlite => ../../outbox/sqlite

replace github.com/skolldire/go-engine/inbox => ../../inbox

replace github.com/skolldire/go-engine/inbox/sqlite => ../../inbox/sqlite

replace github.com/skolldire/go-engine/idempotency => ../../idempotency

replace github.com/skolldire/go-engine/idempotency/sqlite => ../../idempotency/sqlite

replace github.com/skolldire/go-engine/aws/appconfig => ../../aws/appconfig

replace github.com/skolldire/go-engine/engine/providers/aws/appconfig => ../../engine/providers/aws/appconfig
