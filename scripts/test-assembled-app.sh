#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
mode=${1:-example}
case "$mode" in
  quickstart) ;;
  example|aws)
    module_dirs=$("$repo/scripts/modules.sh" dirs --emulator "$mode")
    if [[ -z "$module_dirs" ]]; then
      echo "No modules registered for AWS Emulator suite $mode" >&2
      exit 1
    fi
    if [[ -n "${GO_ENGINE_AFFECTED_MODULES:-}" ]]; then
      if [[ ! -r "$GO_ENGINE_AFFECTED_MODULES" ]]; then
        echo 'Affected module list unavailable; running the full suite.' >&2
      elif ! grep -Fxq '*' "$GO_ENGINE_AFFECTED_MODULES"; then
        module_dirs=$(awk 'FILENAME == ARGV[1] { selected[$0] = 1; next } $0 in selected'           "$GO_ENGINE_AFFECTED_MODULES" - <<< "$module_dirs")
        if [[ -z "$module_dirs" ]]; then
          echo "No affected modules in AWS Emulator suite $mode."
          exit 0
        fi
      fi
    fi
    ;;
  *) exit 2 ;;
esac
network="go-engine-emulator-$$"
# Qualify new releases against the full suite before changing this pin.
# 1.0.1338 advertised an available Valkey group without a listening TLS endpoint.
emulator_version=1.0.961
image=${GO_ENGINE_AWS_EMULATOR_IMAGE:-go-engine-aws-emulator:$emulator_version}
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
trap 'exit 130' INT
trap 'exit 143' TERM
if ! docker image inspect "$image" >/dev/null 2>&1; then
  docker build --build-arg "EMULATOR_VERSION=$emulator_version" -t "$image" -f "$repo/scripts/aws-emulator.Dockerfile" "$scratch"
fi
if [[ "$mode" == example ]]; then
  redis=$(docker run -d --network "$network" --network-alias redis redis:7-alpine redis-server --requirepass "$redis_password")
fi
if [[ "$mode" == quickstart ]]; then
  port=${GO_ENGINE_QUICKSTART_PORT:-8080}
  emulator=$(docker run -d --network "$network" -p "127.0.0.1:$port:8080" "$image" --telemetry off)
else
  emulator=$(docker run -d --network "$network" "$image" --telemetry off)
fi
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
if [[ "$mode" == quickstart ]]; then
  command=(bash -ec 'go build -o /tmp/go-engine-quickstart ./examples/assembled-app/quickstart; cd /tmp; exec ./go-engine-quickstart -seed')
else
  command=(go test -race -count=1 -v)
  while IFS= read -r dir; do
    command+=("./$dir/...")
  done <<< "$module_dirs"
fi
runner=$(docker create --network "container:$emulator" \
  --mount "type=bind,src=$repo,dst=/src,readonly" -w /src \
  -e AWS_CA_BUNDLE=/tmp/emulator-ca.pem -e AWS_SHARED_CREDENTIALS_FILE=/tmp/emulator_credentials \
  -e AWS_EC2_METADATA_DISABLED=true -e GO_ENGINE_AWS_EMULATOR_ENDPOINT=https://127.0.0.1:9297 \
  -e GO_ENGINE_TEST_REDIS_ADDR=redis:6379 -e GO_ENGINE_TEST_REDIS_PASSWORD="$redis_password" golang:1.27.4 "${command[@]}")
for file in ca.pem emulator_credentials; do
  docker cp "$emulator:$emulator_dir/$file" "$scratch/$file"
done
docker cp "$scratch/ca.pem" "$runner:/tmp/emulator-ca.pem"
docker cp "$scratch/emulator_credentials" "$runner:/tmp/emulator_credentials"
if [[ "$mode" == quickstart ]]; then
  docker cp "$repo/examples/assembled-app/quickstart/quickstart.emulator.yaml" "$runner:/tmp/quickstart.yaml"
  printf 'Once the server is listening, try curl http://127.0.0.1:%s/objects/hello.txt\n' "$port"
  docker start "$runner" >/dev/null
  docker logs -f "$runner" &
  docker wait "$runner" > "$scratch/exit-code" &
  wait "$!"
  exit "$(cat "$scratch/exit-code")"
fi
docker start -a "$runner"
