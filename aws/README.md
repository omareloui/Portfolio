# AWS deployment

The portfolio runs on the shared **pantheon** host (one `t4g.small` ECS host in `eu-central-1`, see the `pantheon` repo), next to Tyche, Takt and Links:

- **Task** `portfolio-task` (`networkMode: host`): `portfolio-container` on `127.0.0.1:8080`. Memory: 40 MiB reserved, 96 MiB hard limit; the hard limit also caps the page cache of the memory-mapped geo database (`/data/geo`), which the kernel reclaims under it. Caddy (pantheon's `edge-task`) serves `https://omareloui.com`, redirects `www.omareloui.com` to it, and proxies to the container.
- **Data**: `/srv/pantheon/portfolio/data` on the pantheon data volume → `/data` (`portfolio.db`). Pantheon's daily snapshot policy covers it.
- **Env**: `ADDR`, `DB_PATH`, `TRUST_PROXY=1`, `SECURE_COOKIES=1`, `GOMEMLIMIT=24MiB`. **Secrets** (SSM SecureString, read by `ecsTaskExecutionRole` through its `portfolio-ssm-secrets` policy): `/portfolio/ADMIN_PASSWORD_HASH`, `/portfolio/SESSION_KEY`.
- **Logs**: CloudWatch `/ecs/portfolio` (14 days), `slog` text lines; pantheon's status page shows them under `/logs?app=portfolio`.
- **Deploys**: pushing to `main` runs `.github/workflows/deploy.yml` (tests → arm64 runner → ECR `portfolio` → new `portfolio-task` revision) and waits until `/health` serves the new commit. The service runs a single task (`minimumHealthyPercent=0`): a few seconds of downtime.
- **Image**: `Dockerfile`, a static `CGO_ENABLED=0` binary in distroless, as uid 1001 (the owner of the data dir). `GIT_SHA` build arg → `/health`'s `commit`.

## Setup

Run pantheon's `host/up.sh` first (it creates the cluster and the data dirs; on a host that predates the portfolio, create the dir over SSM: `sudo mkdir -p /srv/pantheon/portfolio/data && sudo chown 1001:1001 /srv/pantheon/portfolio/data`), then:

```bash
# ECR repository, log group, secrets and policy; stops before the task definition
ADMIN_PASSWORD_HASH="$(echo 'a long password' | make hashpw)" \
SESSION_KEY="$(head -c 32 /dev/urandom | base64)" \
  aws/infra/up.sh

# first image, by hand (CI pushes the next ones)
aws ecr get-login-password | docker login --username AWS --password-stdin <account>.dkr.ecr.eu-central-1.amazonaws.com
docker buildx build --platform linux/arm64 --build-arg GIT_SHA=$(git rev-parse HEAD) \
  -t <account>.dkr.ecr.eu-central-1.amazonaws.com/portfolio:$(git rev-parse HEAD) --push .

aws/infra/up.sh <account>.dkr.ecr.eu-central-1.amazonaws.com/portfolio:<sha>   # DESIRED=0 to create it stopped
```

The database is created and seeded on first start; import an existing one from `/admin`.

GitHub `Production` environment: secrets `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`; vars `AWS_REGION=eu-central-1`, `ECR_REPOSITORY=portfolio`, `ECS_TASK_DEFINITION=portfolio-task`, `CONTAINER_NAME=portfolio-container`, `ECS_SERVICE=portfolio-service`, `ECS_CLUSTER=pantheon`.

## Change the admin password

```bash
echo 'new password' | make hashpw
aws ssm put-parameter --overwrite --type SecureString --name /portfolio/ADMIN_PASSWORD_HASH --value '<hash>'
aws ecs update-service --cluster pantheon --service portfolio-service --force-new-deployment
```

Changing `/portfolio/SESSION_KEY` signs every admin session out.

## Restore

Restoring the whole data volume from a snapshot is in pantheon's README. For the portfolio alone, download the database from `/admin` (or copy `portfolio.db` out of a volume restored from a snapshot) and import it from `/admin`, or put it back at `/srv/pantheon/portfolio/data/portfolio.db` (`chown 1001:1001`, service at 0 meanwhile, remove stale `-wal`/`-shm` files).
