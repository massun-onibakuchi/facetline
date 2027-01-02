#!/bin/bash
# Brings this host to one commit: deploy/, the images, the schema and the processes. It runs as root from a
# checkout of that commit, which the session document of deploy/aws/access.yaml makes:
#   update.sh <environment>
# Running it again changes nothing. An older commit goes back to that commit's programs, and never undoes a
# migration: the schema has to serve the commit before it too.
set -euo pipefail

environment=$1
source=$(cd "$(dirname "$0")/../.." && pwd)
commit=$(git -C "$source" rev-parse HEAD)
images=ghcr.io/massun-onibakuchi/facetline

systemctl start docker
mkdir -p /srv/facetline
cd /srv/facetline

# Secrets come from the parameter, and what runs from the commit. The CLI is a snap, which may not write here
# itself. The last of several assignments counts.
secrets=$(/snap/bin/aws ssm get-parameter --region ap-northeast-1 --name "/facetline/$environment/env" \
  --with-decryption --query Parameter.Value --output text)
install -m 600 /dev/null .env.new
cat > .env.new <<EOF
$secrets
FACETLINE_IMAGE=$images
FACETLINE_VERSION=$commit
POSTGRES_IMAGE=$images-postgres
POSTGRES_VERSION=19-$(git -C "$source" rev-parse HEAD:deploy/postgres)
EOF

# Everything that can fail without touching the running arena comes first.
docker compose --env-file .env.new --file "$source/deploy/compose.yaml" --profile '*' config --quiet
docker compose --env-file .env.new --file "$source/deploy/compose.yaml" pull --quiet --policy missing

cp -a "$source/deploy/." .
mv .env.new .env
docker compose up --detach --wait postgres
docker compose run --rm --no-TTY admin migrate < /dev/null
docker compose run --rm --no-TTY admin init < /dev/null
docker compose up --detach --remove-orphans

# Compose does not notice that a mounted file changed.
docker compose exec --no-TTY edge caddy reload --config /etc/caddy/Caddyfile < /dev/null
if [ -n "$(docker compose ps --quiet --status running monitor 2> /dev/null)" ]; then
  # From inside, because Docker takes a signal it sends itself for a stop by hand and would not start the monitor
  # again with the host. A monitor that is only just starting ignores it, and has read the new file anyway.
  docker compose exec --no-TTY monitor sh -c 'kill -HUP 1' < /dev/null
fi

sleep 10
broken=$(docker compose ps --all --status restarting --status exited --status dead --services)
if [ -n "$broken" ]; then
  echo "not running: $broken"
  exit 1
fi
docker image prune --all --force --filter until=168h > /dev/null
echo "deployed $commit"
