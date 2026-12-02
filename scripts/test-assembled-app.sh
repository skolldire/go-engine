#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
mode=${1:-example}
case "$mode" in example|aws) ;; *) exit 2 ;; esac
network="go-engine-emulator-$$"
image=${GO_ENGINE_AWS_EMULATOR_IMAGE:-go-engine-aws-emulator}
redis=
redis_password='local-test-${literal}-password'
emulator=
runner=
scratch=$(mktemp -d)
cleanup() {
  if [[ -n "$runner" ]]; then docker rm -fv "$runner" >/dev/null || true; fi
  if [[ -n "$emulator" ]]; then docker rm -fv "$emulator" >/dev/null || true; fi
  if [[ -n "$redis" ]]; then docker rm -fv "$redis" >/dev/null || true; fi
  docker network rm "$network" >/dev/null || true
  rm -rf "$scratch"
}
docker network create "$network" >/dev/null
trap cleanup EXIT
if ! docker image inspect "$image" >/dev/null 2>&1; then
  docker build -t "$image" -f "$repo/scripts/aws-emulator.Dockerfile" "$scratch"
fi
if [[ "$mode" == example ]]; then
  redis=$(docker run -d --network "$network" --network-alias redis redis:7-alpine redis-server --requirepass "$redis_password")
fi
emulator=$(docker run -d --network "$network" "$image" --telemetry off)
emulator_dir=/home/emulator/.aws/emulator/9297
ready=false
for _ in {1..30}; do
  if docker exec "$emulator" test -s "$emulator_dir/emulator_credentials" &&
    docker exec "$emulator" curl -fsS --cacert "$emulator_dir/ca.pem" https://127.0.0.1:9297/__admin/health >/dev/null 2>&1 &&
    { [[ -z "$redis" ]] || docker exec -e REDISCLI_AUTH="$redis_password" "$redis" redis-cli ping | grep -qx PONG; }; then
    ready=true
    break
  fi
  sleep 1
done
if [[ "$ready" != true ]]; then
  docker logs "$emulator" >&2
  echo 'AWS Emulator or Redis did not become ready' >&2
  exit 1
fi
if [[ "$mode" == example ]]; then
  command=(go test -race -count=1 -v ./aws/appconfig/... ./aws/bedrock/... ./aws/comprehend/... ./aws/dynamodbstreams/... ./aws/sagemaker/... ./aws/firehose/... ./aws/kinesis/... ./aws/kms/... ./aws/textract/... ./aws/rekognition/... ./examples/assembled-app/... ./aws/rds/... ./aws/elasticache/... ./engine/providers/aws/rds/... ./engine/providers/aws/elasticache/... ./aws/sts/... ./engine/providers/aws/sts/... ./aws/opensearch/... ./engine/providers/aws/opensearch/... ./aws/verifiedpermissions/... ./engine/providers/aws/verifiedpermissions/... ./aws/s3vectors/... ./engine/providers/aws/s3vectors/... ./aws/appsync/events/... ./engine/providers/aws/appsync/events/... ./aws/transcribe/... ./engine/providers/aws/transcribe/... ./aws/location/places/... ./engine/providers/aws/location/places/... ./aws/location/routes/... ./engine/providers/aws/location/routes/...)
else
  command=(go test -race -count=1 -v ./aws/{appconfig,auth,bedrock,comprehend,dynamodbstreams,elasticache,eventbridge,firehose,function,kinesis,kms,mail,pubsub,queue,rds,rekognition,sagemaker,scheduler,secrets,secretsmanager,stepfunctions,storage,table,textract}/... ./engine/providers/aws/rds/... ./engine/providers/aws/elasticache/... ./aws/sts/... ./engine/providers/aws/sts/... ./aws/opensearch/... ./engine/providers/aws/opensearch/... ./aws/verifiedpermissions/... ./engine/providers/aws/verifiedpermissions/... ./aws/s3vectors/... ./engine/providers/aws/s3vectors/... ./aws/appsync/events/... ./engine/providers/aws/appsync/events/... ./aws/transcribe/... ./engine/providers/aws/transcribe/... ./aws/location/places/... ./engine/providers/aws/location/places/... ./aws/location/routes/... ./engine/providers/aws/location/routes/...)
fi
runner=$(docker create --network "container:$emulator" \
  --mount "type=bind,src=$repo,dst=/src,readonly" -w /src \
  -e AWS_CA_BUNDLE=/tmp/emulator-ca.pem -e AWS_SHARED_CREDENTIALS_FILE=/tmp/emulator_credentials \
  -e AWS_EC2_METADATA_DISABLED=true -e GO_ENGINE_AWS_EMULATOR_ENDPOINT=https://127.0.0.1:9297 \
  -e L14_REDIS_ADDR=redis:6379 -e GO_ENGINE_TEST_REDIS_PASSWORD="$redis_password" golang:1.27.4 "${command[@]}")
for file in ca.pem emulator_credentials; do
  docker cp "$emulator:$emulator_dir/$file" "$scratch/$file"
done
docker cp "$scratch/ca.pem" "$runner:/tmp/emulator-ca.pem"
docker cp "$scratch/emulator_credentials" "$runner:/tmp/emulator_credentials"
docker start -a "$runner"
