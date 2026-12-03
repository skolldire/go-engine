# Preparación de publicación

El último tag coordinado heredado es v0.30.0. Ejecuta
`./scripts/release-plan.sh --legacy-ref a561bc526c80a955395d33d88fb0ed56906f2510` para obtener sus diez referencias. Antes de
publicarlos, comprueba el commit de la base heredada de cada tag y conserva
las guías versionadas en cada módulo nuevo.

Los lotes de abajo respetan las dependencias del catálogo. La versión de los
módulos nuevos es v0.1.0. Concurrency conserva v1.0.0 según la aprobación
registrada en D56.5 para ese módulo ya existente. Los manifests usan el
estado local unreleased y replaces relativos durante el desarrollo. Al publicar
cada lote, pon sus dependencias internas en los tags ya publicados y verifica
un consumidor con GOWORK=off fuera del checkout.

Los nombres de tag están listados para revisión. Las rutas definitivas de L14
son database/redis/native, database/memcached/native y database/mongodb/native.

## Lote de publicación 1

- `client/v0.1.0`
- `retry/v0.1.0`
- `config/v0.1.0`
- `httpclient/v0.1.0`
- `auth/jwt/v0.1.0`

## Lote de publicación 2

- `concurrency/v1.0.0`
- `circuitbreaker/v0.1.0`
- `ratelimit/v0.1.0`
- `resilience/v0.1.0`
- `config/viper/v0.1.0`
- `logging/v0.1.0`
- `client/logging/v0.1.0`
- `telemetry/otel/v0.1.0`
- `client/otel/v0.1.0`
- `utilities/v0.1.0`
- `health/v0.1.0`
- `router/errors/v0.1.0`
- `router/v0.1.0`
- `auth/jwt/http/v0.1.0`
- `httpclient/resty/v0.1.0`
- `validation/v0.1.0`
- `config/yaml/v0.1.0`
- `aws/parameterstore/v0.1.0`
- `tools/confmigrate/v0.1.0`
- `database/atomic/v0.1.0`
- `telemetry/otlpgrpc/v0.1.0`
- `telemetry/otlphttp/v0.1.0`
- `messaging/kafka/v0.1.0`
- `messaging/rabbitmq/v0.1.0`
- `database/redis/native/v0.1.0`
- `database/memcached/native/v0.1.0`
- `database/mongodb/native/v0.1.0`
- `rpc/grpc/v0.1.0`
- `aws/core/v0.1.0`
- `engine/v0.1.0`
- `database/gorm/postgres/v0.1.0`
- `database/gorm/mysql/v0.1.0`
- `database/gorm/sqlite/v0.1.0`
- `idempotency/v0.1.0`
- `inbox/v0.1.0`
- `outbox/v0.1.0`
- `testkit/database/redis/v0.1.0`

## Lote de publicación 3

- `router/chi/v0.1.0`
- `router/operations/v0.1.0`
- `validation/playground/v0.1.0`
- `database/postgres/v0.1.0`
- `database/mysql/v0.1.0`
- `database/sqlite/v0.1.0`
- `router/otel/v0.1.0`
- `aws/queue/v0.1.0`
- `database/gorm/v0.1.0`
- `engine/providers/kafka/v0.1.0`
- `engine/providers/rabbitmq/v0.1.0`
- `aws/storage/v0.1.0`
- `aws/secrets/v0.1.0`
- `aws/secretsmanager/v0.1.0`
- `aws/pubsub/v0.1.0`
- `aws/eventbridge/v0.1.0`
- `aws/scheduler/v0.1.0`
- `aws/stepfunctions/v0.1.0`
- `idempotency/postgres/v0.1.0`
- `idempotency/mysql/v0.1.0`
- `idempotency/sqlite/v0.1.0`
- `inbox/postgres/v0.1.0`
- `inbox/mysql/v0.1.0`
- `inbox/sqlite/v0.1.0`
- `outbox/postgres/v0.1.0`
- `outbox/mysql/v0.1.0`
- `outbox/sqlite/v0.1.0`
- `aws/function/v0.1.0`
- `aws/appconfig/v0.1.0`
- `aws/kinesis/v0.1.0`
- `aws/kms/v0.1.0`
- `aws/textract/v0.1.0`
- `aws/rekognition/v0.1.0`
- `aws/comprehend/v0.1.0`
- `aws/dynamodbstreams/v0.1.0`
- `aws/rds/v0.1.0`
- `aws/elasticache/v0.1.0`
- `aws/sagemaker/v0.1.0`
- `aws/firehose/v0.1.0`
- `aws/bedrock/v0.1.0`
- `aws/table/v0.1.0`
- `aws/mail/v0.1.0`
- `aws/auth/v0.1.0`
- `engine/providers/redis/v0.1.0`
- `engine/providers/memcached/v0.1.0`
- `engine/providers/mongodb/v0.1.0`
- `engine/providers/grpcclient/v0.1.0`
- `engine/providers/grpcserver/v0.1.0`
- `engine/providers/httpclient/v0.1.0`
- `engine/providers/telemetry/v0.1.0`
- `presets/aws/v0.1.0`

## Lote de publicación 4

- `presets/httpapi/v0.1.0`
- `engine/providers/aws/queue/v0.1.0`
- `engine/providers/aws/storage/v0.1.0`
- `engine/providers/aws/pubsub/v0.1.0`
- `engine/providers/aws/secrets/v0.1.0`
- `engine/providers/aws/mail/v0.1.0`
- `engine/providers/aws/auth/v0.1.0`
- `engine/providers/aws/table/v0.1.0`
- `engine/providers/aws/function/v0.1.0`
- `engine/providers/aws/appconfig/v0.1.0`
- `engine/providers/aws/kinesis/v0.1.0`
- `engine/providers/aws/kms/v0.1.0`
- `engine/providers/aws/textract/v0.1.0`
- `engine/providers/aws/rekognition/v0.1.0`
- `engine/providers/aws/comprehend/v0.1.0`
- `engine/providers/aws/dynamodbstreams/v0.1.0`
- `engine/providers/aws/rds/v0.1.0`
- `engine/providers/aws/elasticache/v0.1.0`
- `engine/providers/aws/sagemaker/v0.1.0`
- `engine/providers/aws/firehose/v0.1.0`
- `engine/providers/aws/bedrock/v0.1.0`
- `engine/providers/sqlite/v0.1.0`
- `engine/providers/mysql/v0.1.0`
- `engine/providers/postgres/v0.1.0`
- `engine/providers/gorm/v0.1.0`

## Lote de publicación 5

- `presets/full/v0.1.0`

## Creación manual de las referencias heredadas

En una copia que apunte al commit elegido para el último release heredado,
guarda la revisión en LEGACY_REF y revisa los nombres que imprime el plan.
El usuario ejecuta la creación y publicación.

```bash
: "${LEGACY_REF:?Set LEGACY_REF to the approved legacy commit}"
legacy_tags=$(./scripts/release-plan.sh --legacy-ref "$LEGACY_REF")
while IFS= read -r tag; do
  git tag -a "$tag" "$LEGACY_REF" -m "go-engine legacy release v0.30.0"
done <<< "$legacy_tags"
```
