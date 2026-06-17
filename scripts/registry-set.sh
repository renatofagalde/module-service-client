#!/usr/bin/env bash
# Grava/atualiza um servico na service-registry, sem decorar comando.
# Uso: ./scripts/registry-set.sh <dev|prd> <service> <base_url>
set -euo pipefail

env="${1:-}"; service="${2:-}"; base_url="${3:-}"
[ -n "$env" ] && [ -n "$service" ] && [ -n "$base_url" ] || {
	echo "uso: $0 <dev|prd> <service> <base_url>"; exit 1; }

case "$env" in
	dev) profile="api-dev" ;;
	prd) profile="api-prd" ;;
	*) echo "env invalido: use dev ou prd"; exit 1 ;;
esac

aws dynamodb put-item \
	--table-name service-registry \
	--profile "$profile" \
	--region us-east-1 \
	--item "{\"service\":{\"S\":\"$service\"},\"base_url\":{\"S\":\"$base_url\"}}"

echo "[$env] $service -> $base_url"
