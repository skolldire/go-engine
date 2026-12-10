module github.com/skolldire/go-engine/examples/assembled-app

go 1.27.0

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

replace github.com/skolldire/go-engine/presets/full => ../../presets/full

replace github.com/skolldire/go-engine/presets/aws => ../../presets/aws

replace github.com/skolldire/go-engine/engine/providers/redis => ../../engine/providers/redis

replace github.com/skolldire/go-engine/engine/providers/telemetry => ../../engine/providers/telemetry

replace github.com/skolldire/go-engine/engine/providers/sqlite => ../../engine/providers/sqlite

replace github.com/skolldire/go-engine/client => ../../client

replace github.com/skolldire/go-engine/retry => ../../retry

replace github.com/skolldire/go-engine/validation => ../../validation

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

replace github.com/skolldire/go-engine/aws/kinesis => ../../aws/kinesis

replace github.com/skolldire/go-engine/engine/providers/aws/kinesis => ../../engine/providers/aws/kinesis

replace github.com/skolldire/go-engine/aws/kms => ../../aws/kms

replace github.com/skolldire/go-engine/engine/providers/aws/kms => ../../engine/providers/aws/kms

replace github.com/skolldire/go-engine/aws/storage => ../../aws/storage

replace github.com/skolldire/go-engine/aws/textract => ../../aws/textract

replace github.com/skolldire/go-engine/engine/providers/aws/textract => ../../engine/providers/aws/textract

replace github.com/skolldire/go-engine/aws/bedrock => ../../aws/bedrock

replace github.com/skolldire/go-engine/engine/providers/aws/bedrock => ../../engine/providers/aws/bedrock

replace github.com/skolldire/go-engine/aws/rekognition => ../../aws/rekognition

replace github.com/skolldire/go-engine/engine/providers/aws/rekognition => ../../engine/providers/aws/rekognition

replace github.com/skolldire/go-engine/aws/comprehend => ../../aws/comprehend

replace github.com/skolldire/go-engine/engine/providers/aws/comprehend => ../../engine/providers/aws/comprehend

replace github.com/skolldire/go-engine/aws/sagemaker => ../../aws/sagemaker

replace github.com/skolldire/go-engine/engine/providers/aws/sagemaker => ../../engine/providers/aws/sagemaker

replace github.com/skolldire/go-engine/aws/firehose => ../../aws/firehose

replace github.com/skolldire/go-engine/engine/providers/aws/firehose => ../../engine/providers/aws/firehose

replace github.com/skolldire/go-engine/aws/dynamodbstreams => ../../aws/dynamodbstreams

replace github.com/skolldire/go-engine/engine/providers/aws/dynamodbstreams => ../../engine/providers/aws/dynamodbstreams

replace github.com/skolldire/go-engine/aws/table => ../../aws/table

replace github.com/skolldire/go-engine/engine/providers/aws/elasticache => ../../engine/providers/aws/elasticache

replace github.com/skolldire/go-engine/aws/elasticache => ../../aws/elasticache

replace github.com/skolldire/go-engine/engine/providers/aws/sts => ../../engine/providers/aws/sts

replace github.com/skolldire/go-engine/aws/sts => ../../aws/sts

replace github.com/skolldire/go-engine/engine/providers/aws/opensearch => ../../engine/providers/aws/opensearch

replace github.com/skolldire/go-engine/aws/opensearch => ../../aws/opensearch

replace github.com/skolldire/go-engine/aws/verifiedpermissions => ../../aws/verifiedpermissions

replace github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions => ../../engine/providers/aws/verifiedpermissions

replace github.com/skolldire/go-engine/auth/jwt => ../../auth/jwt

replace github.com/skolldire/go-engine/auth/jwt/http => ../../auth/jwt/http

replace github.com/skolldire/go-engine/aws/s3vectors => ../../aws/s3vectors

replace github.com/skolldire/go-engine/engine/providers/aws/s3vectors => ../../engine/providers/aws/s3vectors

replace github.com/skolldire/go-engine/aws/appsync/events => ../../aws/appsync/events

replace github.com/skolldire/go-engine/engine/providers/aws/appsync/events => ../../engine/providers/aws/appsync/events

replace github.com/skolldire/go-engine/aws/transcribe => ../../aws/transcribe

replace github.com/skolldire/go-engine/engine/providers/aws/transcribe => ../../engine/providers/aws/transcribe

replace github.com/skolldire/go-engine/aws/location/places => ../../aws/location/places

replace github.com/skolldire/go-engine/engine/providers/aws/location/places => ../../engine/providers/aws/location/places

replace github.com/skolldire/go-engine/aws/location/routes => ../../aws/location/routes

replace github.com/skolldire/go-engine/engine/providers/aws/location/routes => ../../engine/providers/aws/location/routes

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1
	github.com/aws/aws-sdk-go-v2/service/appconfig v1.54.16
	github.com/aws/aws-sdk-go-v2/service/appsync v1.62.16
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.74.5
	github.com/aws/aws-sdk-go-v2/service/eventbridge v1.55.15
	github.com/aws/aws-sdk-go-v2/service/firehose v1.52.16
	github.com/aws/aws-sdk-go-v2/service/georoutes v1.21.10
	github.com/aws/aws-sdk-go-v2/service/iam v1.70.1
	github.com/aws/aws-sdk-go-v2/service/kinesis v1.58.4
	github.com/aws/aws-sdk-go-v2/service/kms v1.63.4
	github.com/aws/aws-sdk-go-v2/service/lambda v1.119.0
	github.com/aws/aws-sdk-go-v2/service/s3 v1.117.2
	github.com/aws/aws-sdk-go-v2/service/s3vectors v1.18.4
	github.com/aws/aws-sdk-go-v2/service/sagemaker v1.296.0
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.51.4
	github.com/aws/aws-sdk-go-v2/service/sfn v1.53.4
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.4
	github.com/aws/aws-sdk-go-v2/service/ssm v1.84.4
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1
	github.com/aws/aws-sdk-go-v2/service/transcribe v1.68.4
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.44.5
	github.com/aws/smithy-go v1.29.0
	github.com/coder/websocket v1.8.16
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/skolldire/go-engine/auth/jwt v0.1.1
	github.com/skolldire/go-engine/auth/jwt/http v0.1.1
	github.com/skolldire/go-engine/aws/appconfig v0.1.3
	github.com/skolldire/go-engine/aws/appsync/events v0.1.3
	github.com/skolldire/go-engine/aws/bedrock v0.2.3
	github.com/skolldire/go-engine/aws/comprehend v0.2.3
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/aws/dynamodbstreams v0.2.3
	github.com/skolldire/go-engine/aws/eventbridge v0.1.3
	github.com/skolldire/go-engine/aws/firehose v0.1.3
	github.com/skolldire/go-engine/aws/function v0.1.3
	github.com/skolldire/go-engine/aws/kinesis v0.2.3
	github.com/skolldire/go-engine/aws/kms v0.1.3
	github.com/skolldire/go-engine/aws/location/places v0.1.3
	github.com/skolldire/go-engine/aws/location/routes v0.1.3
	github.com/skolldire/go-engine/aws/opensearch v0.1.3
	github.com/skolldire/go-engine/aws/parameterstore v0.1.0
	github.com/skolldire/go-engine/aws/queue v0.2.3
	github.com/skolldire/go-engine/aws/rekognition v0.2.3
	github.com/skolldire/go-engine/aws/s3vectors v0.2.3
	github.com/skolldire/go-engine/aws/sagemaker v0.2.3
	github.com/skolldire/go-engine/aws/scheduler v0.1.3
	github.com/skolldire/go-engine/aws/secrets v0.1.3
	github.com/skolldire/go-engine/aws/secretsmanager v0.2.1
	github.com/skolldire/go-engine/aws/stepfunctions v0.1.3
	github.com/skolldire/go-engine/aws/storage v0.5.1
	github.com/skolldire/go-engine/aws/table v0.3.3
	github.com/skolldire/go-engine/aws/textract v0.2.3
	github.com/skolldire/go-engine/aws/transcribe v0.2.3
	github.com/skolldire/go-engine/aws/verifiedpermissions v0.1.3
	github.com/skolldire/go-engine/azure/core v0.1.2
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/config/viper v0.1.2
	github.com/skolldire/go-engine/database/atomic v0.1.0
	github.com/skolldire/go-engine/database/redis/native v0.1.2
	github.com/skolldire/go-engine/database/sqlite v0.1.3
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/aws/appconfig v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/appsync/events v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/bedrock v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/comprehend v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/dynamodbstreams v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/elasticache v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/firehose v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/function v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/kinesis v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/kms v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/location/places v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/location/routes v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/opensearch v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/queue v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/rekognition v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/s3vectors v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/sagemaker v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/sts v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/textract v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/transcribe v0.1.3
	github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions v0.1.3
	github.com/skolldire/go-engine/engine/providers/sqlite v0.1.3
	github.com/skolldire/go-engine/health v0.1.0
	github.com/skolldire/go-engine/idempotency v0.1.0
	github.com/skolldire/go-engine/idempotency/sqlite v0.1.0
	github.com/skolldire/go-engine/inbox v0.1.0
	github.com/skolldire/go-engine/inbox/sqlite v0.1.0
	github.com/skolldire/go-engine/llm v0.2.2
	github.com/skolldire/go-engine/llm/bedrock v0.2.3
	github.com/skolldire/go-engine/llm/openai v0.2.2
	github.com/skolldire/go-engine/outbox v0.1.0
	github.com/skolldire/go-engine/outbox/sqlite v0.1.0
	github.com/skolldire/go-engine/presets/aws v0.1.3
	github.com/skolldire/go-engine/presets/full v0.1.3
	github.com/skolldire/go-engine/presets/httpapi v0.1.0
	github.com/skolldire/go-engine/ratelimit/redis v0.1.2
	github.com/skolldire/go-engine/router v0.1.0
	github.com/skolldire/go-engine/telemetry/otel v0.1.2
	github.com/skolldire/go-engine/validation v0.1.0
	github.com/skolldire/go-engine/validation/playground v0.1.2
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/sdk v1.48.0
	go.opentelemetry.io/otel/trace v1.48.0
)

require (
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.24.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.1 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue v1.21.27 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/appconfigdata v1.32.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.64.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.50.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/dynamodbstreams v1.48.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticache v1.66.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/geoplaces v1.19.10 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/rekognition v1.62.10 // indirect
	github.com/aws/aws-sdk-go-v2/service/sagemakerruntime v1.50.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/scheduler v1.27.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/textract v1.51.4 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/chzyer/readline v1.5.1 // indirect
	github.com/dlclark/regexp2 v1.12.0 // indirect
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
	github.com/google/pprof v0.0.0-20261207092506-5fc685c84086 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/ianlancetaylor/demangle v0.0.0-20250417193237-f615e6bd150b // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.2.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/skolldire/go-engine/aws/elasticache v0.1.3 // indirect
	github.com/skolldire/go-engine/aws/sts v0.1.3 // indirect
	github.com/skolldire/go-engine/client v0.1.0 // indirect
	github.com/skolldire/go-engine/concurrency v0.1.0 // indirect
	github.com/skolldire/go-engine/engine/providers/redis v0.1.2 // indirect
	github.com/skolldire/go-engine/engine/providers/telemetry v0.1.2 // indirect
	github.com/skolldire/go-engine/retry v0.2.0 // indirect
	github.com/skolldire/go-engine/router/operations v0.1.0 // indirect
	github.com/skolldire/go-engine/router/otel v0.1.2 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261202151440-a64a06f94404 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	modernc.org/gc/v3 v3.2.1 // indirect
	modernc.org/libc v1.83.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	modernc.org/strutil v1.2.1 // indirect
	modernc.org/token v1.1.0 // indirect
)

replace github.com/skolldire/go-engine/ratelimit/redis => ../../ratelimit/redis

replace github.com/skolldire/go-engine/llm => ../../llm

replace github.com/skolldire/go-engine/llm/bedrock => ../../llm/bedrock

replace github.com/skolldire/go-engine/llm/openai => ../../llm/openai

replace github.com/skolldire/go-engine/azure/core => ../../azure/core
