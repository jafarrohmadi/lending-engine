#!/usr/bin/env bash
# Deploys the committed and pushed HEAD to the crediq.id server and rebuilds the given services.
#
#   DEPLOY_KEY=~/path/crediq.pem ./scripts/deploy.sh ui          # UI only (console, nginx)
#   DEPLOY_KEY=~/path/crediq.pem ./scripts/deploy.sh core ui     # backend too (DB backup first)
#
# Only files tracked in git are shipped (git archive), and these are never overwritten on the
# server: prod.env (secrets) and Caddyfile (the server's copy also proxies other sites). Nothing on
# the server is deleted. apps/ is a bind mount, so the demo apps update without a rebuild.
set -euo pipefail

HOST="${DEPLOY_HOST:-ubuntu@54.169.101.248}"
DIR="${DEPLOY_DIR:-/home/ubuntu/lending-engine}"
SSH_OPTS=(-o BatchMode=yes -o ConnectTimeout=20)
[[ -n "${DEPLOY_KEY:-}" ]] && SSH_OPTS+=(-i "$DEPLOY_KEY")

SERVICES=("$@")
[[ ${#SERVICES[@]} -gt 0 ]] || { echo "usage: $0 <service...>   (core, ui, postgres, rabbitmq)"; exit 2; }

cd "$(git rev-parse --show-toplevel)"
if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "refusing to deploy: uncommitted changes"; exit 1
fi
git fetch -q origin
if [[ "$(git rev-parse HEAD)" != "$(git rev-parse '@{u}')" ]]; then
  echo "refusing to deploy: HEAD is not pushed (push first, so GitHub and the server match)"; exit 1
fi
REV="$(git rev-parse --short HEAD)"
echo "deploying $REV to $HOST:$DIR -> ${SERVICES[*]}"

remote() { ssh "${SSH_OPTS[@]}" "$HOST" "$@"; }

if [[ " ${SERVICES[*]} " == *" core "* || " ${SERVICES[*]} " == *" postgres "* ]]; then
  echo "backing up the database first"
  remote "cd '$DIR' && ./scripts/backup-postgres.sh" | tail -2
fi

git archive --format=tar HEAD \
  | remote "cd '$DIR' && tar -x --exclude='prod.env' --exclude='Caddyfile' -f - && echo '$REV' > DEPLOYED_REVISION"

remote "cd '$DIR' && docker compose --env-file prod.env -f docker-compose.yml -f docker-compose.prod.yml up -d --build --no-deps ${SERVICES[*]}" 2>&1 | tail -4

echo "waiting for health"
for _ in $(seq 1 30); do
  if curl -fsS --max-time 5 "https://crediq.id/health?deploy=$REV" >/dev/null 2>&1; then
    echo "ok: crediq.id healthy, revision $REV"; exit 0
  fi
  sleep 3
done
echo "health check failed after deploy of $REV"; exit 1
