#!/usr/bin/env bash
# Checks who shares a Compose network with whom, in development (every profile) and in a deployment.
# Run it from the repository root. It needs the variables of compose.prod.yaml: AREA_ENVIRONMENT,
# AREA_SHA, AREA_HOST, RESEND_API_KEY and MAIL_FROM.
set -euo pipefail

# Exposed, or with no reason to call: no connection to gRPC or PostgreSQL.
inside='["identity", "connector", "workflow", "engine-api", "engine-scheduler", "engine-worker", "postgres"]'

# check <proxy service> <development|deployment> <compose arguments>
check() {
  local proxy=$1 mode=$2
  shift 2
  docker compose --env-file .env.example "$@" --profile '*' config --format json |
    jq -r --arg proxy "$proxy" --arg mode "$mode" --argjson inside "$inside" '
      . as $file |
      # The real networks: two keys may name the same one.
      (.services | with_entries(.value |= (.networks // {} | keys | map($file.networks[.].name // .)))) as $of |
      [$proxy, "web", "redis"] as $outside |
      def shared($a; $b): ($of[$a] // []) as $x | $x - ($x - ($of[$b] // [])) | length > 0;
      (($outside + $inside + ["gateway"])[] | select($of[.] == null) | "\(.) is not a service any more"),
      ($outside[] as $a | $inside[] as $b | select(shared($a; $b)) | "\($a) reaches \($b)"),
      ($inside[] | select(. != "postgres" and (shared("gateway"; .) | not)) | "gateway does not reach \(.)"),
      ($inside[] | select(. != "postgres" and (shared(.; "postgres") | not)) | "\(.) does not reach postgres"),
      (("gateway", "web") | select(shared($proxy; .) | not) | "\($proxy) does not reach \(.)"),
      (if shared("gateway"; "redis") then empty else "gateway does not reach redis" end),
      (.services | to_entries[] | select(.value.network_mode) | "\(.key) sets network_mode"),
      ($of | to_entries[] | select(.key != "edge" and (.value | index("proxy"))) | "\(.key) joins the proxy network"),
      # A published port goes around the networks. A deployment starts no service of a profile and
      # publishes no port; development publishes on 127.0.0.1, except the proxy.
      (.services | to_entries[] | .key as $name | .value.ports // [] | .[] |
        if $mode == "deployment" then select($file.services[$name].profiles == null)
        else select(.host_ip != "127.0.0.1" and ($name != "traefik" or .target != 80)) end |
        "\($name) publishes port \(.target)")
    '
}

# One assignment per call: a failure of docker or jq stops the script.
development=$(check traefik development -f compose.yaml)
deployment=$(check edge deployment -f compose.yaml -f compose.prod.yaml)
if [[ -n $development$deployment ]]; then
  printf '%s\n' "$development" "$deployment" >&2
  exit 1
fi
echo "compose networks: ok"
