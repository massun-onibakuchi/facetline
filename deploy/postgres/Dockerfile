# The official image plus pgBackRest, which archive_command in deploy/compose.yaml calls.
FROM postgres:19
RUN apt-get update \
 && apt-get install --yes --no-install-recommends ca-certificates pgbackrest \
 && rm -rf /var/lib/apt/lists/*
