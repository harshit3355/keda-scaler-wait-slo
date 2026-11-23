#!/usr/bin/env bash
# End-to-end test on a throwaway kind cluster with the real KEDA 2.21.0.
# A producer pushes Poisson arrivals onto a Redis list, workers take one
# message at a time, Prometheus scrapes the queue's metrics, and KEDA scales
# the workers through this scaler (ScaledObject trigger type "external"),
# targeting at most 1% of messages waiting longer than 2 s.
#   1. Messages start arriving: KEDA scales the workers up from zero.
#   2. Phase A, 4 messages/s with 0.5 s mean service: the pool settles at the
#      scaler's answer.
#   3. Phase B, service slows to 2 s: the pool grows to the new answer.
#   4. The producer stops: the pool goes back to zero.
# Each phase records replicas, backlog and the share of late messages.
# Needs docker, kind, kubectl, helm and go. KEEP_CLUSTER=1 keeps the cluster.
set -euo pipefail
cd "$(dirname "$0")/.."

CLUSTER=${CLUSTER:-wait-slo-e2e}
OUT=${OUT:-reports/e2e}
KEDA=2.21.0
REDIS=public.ecr.aws/docker/library/redis:8.2.10-alpine
PROM=quay.io/prometheus/prometheus:v3.15.1
work=$(mktemp -d)
mkdir -p "$OUT"
: >"$OUT/log.txt"
log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$OUT/log.txt"; }
fail() { log "FAIL: $*"; exit 1; }
cleanup() {
    local rc=$?
    if ((rc != 0)) && kubectl cluster-info >/dev/null 2>&1; then
        log "diagnostics (exit $rc)"
        kubectl -n e2e get pods -o wide || true
        kubectl -n e2e get scaledobject worker -o jsonpath='{.status}' || true
        echo
        kubectl -n e2e get hpa -o wide || true
        kubectl -n e2e describe hpa | tail -20 || true
        kubectl -n keda logs deploy/keda-operator --tail 30 || true
        kubectl -n keda logs deploy/keda-scaler-wait-slo --tail 30 || true
        kubectl -n e2e get events --field-selector type=Warning | tail -15 || true
    fi
    [[ ${KEEP_CLUSTER:-0} == 1 ]] || kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true
    rm -rf "$work"
}
trap cleanup EXIT

log "building the scaler and the workload app"
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o dist/keda-scaler-wait-slo-linux-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o dist/app-linux-amd64 ./e2e/app
docker build -q --platform linux/amd64 -t keda-scaler-wait-slo:e2e . >/dev/null
docker build -q --platform linux/amd64 --build-arg BIN=app -t e2e-app:e2e . >/dev/null
helm repo add kedacore https://kedacore.github.io/charts --force-update >/dev/null
helm template keda kedacore/keda --version "$KEDA" -n keda >"$work/keda.yaml"

log "creating kind cluster $CLUSTER"
kind create cluster --name "$CLUSTER" --wait 180s
kind load docker-image --name "$CLUSTER" keda-scaler-wait-slo:e2e e2e-app:e2e
# Preload images from the host, single-platform archives (multi-platform
# images don't load with plain kind load on Docker's containerd store).
# pull <image>: retries, then Docker Hub for ECR Public's mirror of official
# images (public.ecr.aws rate-limits anonymous pulls from CI runners).
pull() {
    local img=$1 alt i
    for i in 1 2 3; do
        docker pull -q --platform linux/amd64 "$img" >/dev/null 2>&1 && return 0
        sleep $((i * 10))
    done
    alt=${img#public.ecr.aws/docker/library/}
    [[ $alt != "$img" ]] && docker pull -q --platform linux/amd64 "docker.io/library/$alt" >/dev/null 2>&1 &&
        docker tag "docker.io/library/$alt" "$img"
}
for img in $REDIS $PROM $(grep -oE 'image: "?[^" ]+' "$work/keda.yaml" | sed -E 's/image: "?//' | sort -u); do
    if pull "$img" &&
        docker save --platform linux/amd64 -o "$work/image.tar" "$img" &&
        kind load image-archive --name "$CLUSTER" "$work/image.tar" >/dev/null 2>&1; then
        log "preloaded $img"
    else
        log "could not preload $img; the node will pull it"
    fi
done

log "installing KEDA $KEDA, the scaler and the workload"
helm install keda kedacore/keda --version "$KEDA" -n keda --create-namespace --wait --timeout 10m >/dev/null
sed 's#ghcr.io/harshit3355/keda-scaler-wait-slo:v0.1.0#keda-scaler-wait-slo:e2e#' deploy/scaler.yaml | kubectl apply -f - >/dev/null
sed -e "s#REDIS_IMAGE#$REDIS#" -e "s#PROMETHEUS_IMAGE#$PROM#" e2e/manifests/workload.yaml | kubectl apply -f - >/dev/null
kubectl -n keda rollout status deploy/keda-scaler-wait-slo --timeout 300s
for d in redis prometheus producer; do kubectl -n e2e rollout status "deploy/$d" --timeout 300s; done
kubectl apply -f e2e/manifests/scaledobject.yaml >/dev/null

redis() { kubectl -n e2e exec deploy/redis -- redis-cli "$@"; }
replicas() { kubectl -n e2e get deploy worker -o jsonpath='{.spec.replicas}'; }
# answers <since>: lowest and highest replica count the scaler asked for.
answers() {
    kubectl -n keda logs deploy/keda-scaler-wait-slo --since="$1" | grep -oE -- '-> [0-9]+ replicas' | grep -oE '[0-9]+' |
        sort -n | sed -n '1p;$p' | tr '\n' ' ' || true
}
# range: the HPA scales up to an answer at once and down only to the highest
# answer of its 300 s window, so the Deployment should sit between the lowest
# answer of the last minute and the highest of the last 330 s.
range() {
    local lo hi x
    read -r lo x <<<"$(answers 60s)"
    read -r x hi <<<"$(answers 330s)"
    echo "${lo:-} ${hi:-}"
}
# within <replicas> <lo> <hi>: replicas within one of that range.
within() { [[ -n $2 ]] && (($1 >= $2 - 1 && $1 <= $3 + 1)); }
t0=$SECONDS
phase=-
echo "t,phase,replicas,ready,backlog,enqueued,done,late" >"$OUT/samples.csv"
sample() {
    local c
    c=$(redis MGET e2e:enqueued e2e:done e2e:late | tr '\n' ',')
    echo "$((SECONDS - t0)),$phase,$(replicas),$(kubectl -n e2e get deploy worker -o jsonpath='{.status.readyReplicas}'),$(redis LLEN e2e:jobs),${c%,}" >>"$OUT/samples.csv"
}
# wait_until <seconds> <description> <command...>, sampling every 5 s.
wait_until() {
    local deadline=$((SECONDS + $1)) what=$2
    shift 2
    while ((SECONDS < deadline)); do
        if "$@"; then log "ok: $what"; return 0; fi
        sample
        sleep 5
    done
    fail "timed out: $what"
}
# hold <seconds>: sample every 5 s.
hold() {
    local end=$((SECONDS + $1))
    while ((SECONDS < end)); do sample; sleep 5; done
}
counters() { redis MGET e2e:done e2e:late | tr '\n' ' '; }
# late_since "<done late>": share of messages finished since then that were late.
late_since() {
    local d0 l0 d1 l1
    read -r d0 l0 <<<"$1"
    read -r d1 l1 <<<"$(counters)"
    awk -v d=$((d1 - d0)) -v l=$((l1 - l0)) 'BEGIN { printf "%d of %d (%.1f%%)", l, d, d ? 100 * l / d : 0 }'
}
ge() { (($(replicas) >= $1)); }
eq() { (($(replicas) == $1)); }
ready_so() { [[ $(kubectl -n e2e get scaledobject worker -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}') == True ]]; }
wait_until 120 "the ScaledObject is Ready" ready_so

{
    echo "# e2e: KEDA $KEDA on kind, wait target 2 s, at most 1% late"
    echo
    echo "| phase | arrivals | mean service | replicas (end) | scaler's answers (lowest, last 60 s - highest, last 330 s) | late, last 120 s |"
    echo "|---|---:|---:|---:|---:|---:|"
} >"$OUT/summary.md"

phase=A
log "phase A: 4 messages/s, 0.5 s mean service"
redis SET e2e:service 0.5 >/dev/null
redis SET e2e:rate 4 >/dev/null
wait_until 180 "KEDA scaled the workers up from zero" ge 1
hold 60
mark=$(counters)
hold 120
a=$(replicas) al=$(late_since "$mark")
read -r alo ahi <<<"$(range)"
log "phase A: $a replicas, scaler asked for ${alo:-none}-${ahi:-none}, late $al"
echo "| A | 4/s | 0.5 s | $a | ${alo:-none}-${ahi:-none} | $al |" >>"$OUT/summary.md"
# The scaler's settled answer (its lowest in the last minute) is what queueing
# theory gives for 2 busy workers: about 3. The Deployment may still hold a
# higher answer from the scale-up for the HPA's 300 s window.
((${alo:-0} >= 2 && ${alo:-0} <= 6)) || fail "phase A: the scaler settled at ${alo:-none}, expected 2-6"
within "$a" "$alo" "$ahi" || fail "phase A: $a replicas, outside the scaler's answers ${alo:-none}-${ahi:-none}"

phase=B
log "phase B: service slows to 2 s"
redis SET e2e:service 2 >/dev/null
wait_until 300 "the pool grew for the slower service" ge 8
# The service-time query averages over 2 minutes: let it settle first.
hold 150
mark=$(counters)
hold 120
b=$(replicas) bl=$(late_since "$mark")
read -r blo bhi <<<"$(range)"
log "phase B: $b replicas, scaler asked for ${blo:-none}-${bhi:-none}, late $bl"
echo "| B | 4/s | 2 s | $b | ${blo:-none}-${bhi:-none} | $bl |" >>"$OUT/summary.md"
# 8 busy workers on average: the settled answer is about 11.
((${blo:-0} >= 8 && ${blo:-0} <= 18 && ${blo:-0} >= ${alo:-0} + 4)) || fail "phase B: the scaler settled at ${blo:-none}, expected 8-18"
within "$b" "$blo" "$bhi" || fail "phase B: $b replicas, outside the scaler's answers ${blo:-none}-${bhi:-none}"

phase=C
log "phase C: producer stops"
redis SET e2e:rate 0 >/dev/null
wait_until 360 "the pool went back to zero" eq 0
echo "| C | 0 | - | 0 | - | - |" >>"$OUT/summary.md"
{
    echo
    echo "Scaler log, last lines:"
    echo
    echo '```'
    kubectl -n keda logs deploy/keda-scaler-wait-slo --since=10m | grep -E 'replicas|no service' | tail -8 || true
    echo '```'
} >>"$OUT/summary.md"
log "PASS"
