# AWS deployment

The portfolio runs on the shared **pantheon** host (one `t4g.small` ECS host in `eu-central-1`, see the `pantheon` repo), next to Tyche, Takt and Links:

- **Task** `portfolio-task` (`networkMode: host`): `portfolio-container` on `127.0.0.1:8080`. Memory: 40 MiB reserved, 96 MiB hard limit; the hard limit also caps the page cache of the memory-mapped geo database (`/data/geo`), which the kernel reclaims under it. Caddy (pantheon's `edge-task`) serves `https://omareloui.com`, redirects `www.omareloui.com` to it, and proxies to the container.
- **Data**: `/srv/pantheon/portfolio/data` on the pantheon data volume → `/data` (`portfolio.db`). Pantheon's daily snapshot policy covers it.
- **Env**: `ADDR`, `DB_PATH`, `TRUST_PROXY=1`, `SECURE_COOKIES=1`, `GOMEMLIMIT=24MiB`. **Secrets** (SSM SecureString, read by `ecsTaskExecutionRole` through its `portfolio-ssm-secrets` policy): `/portfolio/ADMIN_PASSWORD_HASH`, `/portfolio/SESSION_KEY`.
- **Mail**: SES (`eu-central-1`) sends as `noreply@omareloui.com` (`MAIL_FROM`): contact form messages (Reply-To = visitor) and alerts (new guestbook notes, admin logins/lockouts/imports), to the admin's *Send emails to* setting, else the contact email. Credentials come from the task role `portfolio-task-role` (`ses:SendEmail` on the `omareloui.com` identity, `ses:FromAddress` pinned to the sender); the pantheon host sets `ECS_ENABLE_TASK_IAM_ROLE_NETWORK_HOST=true`. The account is in the SES sandbox (200/day), which is enough: every recipient is an `@omareloui.com` address, verified through the domain identity. The app caps alerts at 20/hour, 60/day and contact messages at 20/hour.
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

## Mail DNS

DNS is at Namecheap (Advanced DNS), not Route 53. `up.sh` creates the SES identity and prints the records until it verifies:

| Type  | Host                    | Value                                              |
| ----- | ----------------------- | -------------------------------------------------- |
| CNAME | `<token>._domainkey` ×3 | `<token>.dkim.amazonses.com`                       |
| MX    | `mail`                  | `10 feedback-smtp.eu-central-1.amazonses.com`      |
| TXT   | `mail`                  | `v=spf1 include:amazonses.com -all`                |
| TXT   | `_dmarc`                | `v=DMARC1; p=none; rua=mailto:contact@omareloui.com` |

The root SPF and MX stay Zoho's: SES passes DMARC through DKIM and the `mail.` MAIL FROM subdomain. Check with `aws sesv2 get-email-identity --email-identity omareloui.com`. Test: `aws sesv2 send-email --from-email-address noreply@omareloui.com --destination ToAddresses=contact@omareloui.com --content 'Simple={Subject={Data=test},Body={Text={Data=test}}}'`.

## Change the admin password

```bash
echo 'new password' | make hashpw
aws ssm put-parameter --overwrite --type SecureString --name /portfolio/ADMIN_PASSWORD_HASH --value '<hash>'
aws ecs update-service --cluster pantheon --service portfolio-service --force-new-deployment
```

Changing `/portfolio/SESSION_KEY` signs every admin session out.

## Restore

Restoring the whole data volume from a snapshot is in pantheon's README. For the portfolio alone, download the database from `/admin` (or copy `portfolio.db` out of a volume restored from a snapshot) and import it from `/admin`, or put it back at `/srv/pantheon/portfolio/data/portfolio.db` (`chown 1001:1001`, service at 0 meanwhile, remove stale `-wal`/`-shm` files).
