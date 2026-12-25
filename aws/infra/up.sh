#!/usr/bin/env bash
# Creates (or completes) the portfolio's part of the pantheon host: ECR
# repository, log group, secrets, SES sending identity, task role, task
# definition and service. The host itself (instance, data
# volume, Caddy, snapshots) is in the pantheon repo: run its host/up.sh first.
# Safe to re-run.
#
#   [ADMIN_PASSWORD_HASH=… SESSION_KEY=…] aws/infra/up.sh [image]
#
# ADMIN_PASSWORD_HASH (`echo 'pw' | make hashpw`) and SESSION_KEY (≥ 32
# chars, `head -c 32 /dev/urandom | base64`) are only read when /portfolio/*
# doesn't hold them yet; not the dev ones from .env. With an image the task definition
# is registered with it; without one the existing task definition is kept (the
# first run needs an image, CI then pushes the next ones). DESIRED=0 creates
# the service stopped.
set -euo pipefail

cd "$(dirname "$0")"

IMAGE="${1:-}"
REGION="${AWS_REGION:-eu-central-1}"
DESIRED="${DESIRED:-1}"
CLUSTER=pantheon
SERVICE=portfolio-service
FAMILY=portfolio-task
DOMAIN=omareloui.com
MAIL_FROM_DOMAIN=mail.$DOMAIN
SENDER=noreply@$DOMAIN
TASK_ROLE=portfolio-task-role

export AWS_REGION="$REGION" AWS_PAGER=""
ACCOUNT=$(aws sts get-caller-identity --query Account --output text)

log() { printf '\033[1m==> %s\033[0m\n' "$*"; }

aws ecs describe-clusters --clusters "$CLUSTER" --query 'clusters[?status==`ACTIVE`].clusterName' --output text | grep -q . || {
  echo "no ECS cluster $CLUSTER: run host/up.sh of the pantheon repo first" >&2
  exit 1
}

if ! aws ecr describe-repositories --repository-names portfolio >/dev/null 2>&1; then
  log "Creating the ECR repository"
  aws ecr create-repository --repository-name portfolio --image-scanning-configuration scanOnPush=true >/dev/null
fi
aws ecr put-lifecycle-policy --repository-name portfolio --lifecycle-policy-text file://ecr-lifecycle.json >/dev/null
aws logs create-log-group --log-group-name /ecs/portfolio 2>/dev/null || true
aws logs put-retention-policy --log-group-name /ecs/portfolio --retention-in-days 14

# --- Secrets (SSM), kept once there --------------------------------------
for name in ADMIN_PASSWORD_HASH SESSION_KEY; do
  aws ssm get-parameter --name "/portfolio/$name" >/dev/null 2>&1 && continue
  value="${!name:-}"
  if [ -z "$value" ]; then
    echo "no /portfolio/$name: set $name (see the top of this script) and re-run," >&2
    echo "or put it with: aws ssm put-parameter --type SecureString --name /portfolio/$name --value ..." >&2
    exit 1
  fi
  log "Storing /portfolio/$name"
  aws ssm put-parameter --name "/portfolio/$name" --type SecureString --value "$value" >/dev/null
  unset value
done

# --- IAM: the task execution role reads the secrets -------------------------
aws iam put-role-policy --role-name ecsTaskExecutionRole --policy-name portfolio-ssm-secrets \
  --policy-document "{
    \"Version\": \"2012-10-17\",
    \"Statement\": [{
      \"Effect\": \"Allow\",
      \"Action\": \"ssm:GetParameters\",
      \"Resource\": \"arn:aws:ssm:$REGION:$ACCOUNT:parameter/portfolio/*\"
    }]
  }"

# --- SES: the domain identity the site sends from ---------------------------
# DNS lives at the registrar (Namecheap), not Route 53: the records to add are
# printed below. While the account is in the SES sandbox, mail can only go to
# verified identities, i.e. @omareloui.com addresses, which is all the site needs.
if ! aws sesv2 get-email-identity --email-identity "$DOMAIN" >/dev/null 2>&1; then
  log "Creating the SES identity $DOMAIN"
  aws sesv2 create-email-identity --email-identity "$DOMAIN" \
    --dkim-signing-attributes NextSigningKeyLength=RSA_2048_BIT >/dev/null
fi
aws sesv2 put-email-identity-mail-from-attributes --email-identity "$DOMAIN" \
  --mail-from-domain "$MAIL_FROM_DOMAIN" --behavior-on-mx-failure USE_DEFAULT_VALUE

read -r VERIFIED DKIM_STATUS MAIL_FROM_STATUS < <(aws sesv2 get-email-identity --email-identity "$DOMAIN" \
  --query '[VerifiedForSendingStatus, DkimAttributes.Status, MailFromAttributes.MailFromDomainStatus]' --output text)
if [ "$VERIFIED" != "True" ] || [ "$DKIM_STATUS" != "SUCCESS" ] || [ "$MAIL_FROM_STATUS" != "SUCCESS" ]; then
  log "SES $DOMAIN not verified yet (DKIM $DKIM_STATUS, MAIL FROM $MAIL_FROM_STATUS); DNS records at the registrar:"
  for tok in $(aws sesv2 get-email-identity --email-identity "$DOMAIN" --query 'DkimAttributes.Tokens' --output text); do
    printf '  CNAME  %-46s %s\n' "$tok._domainkey" "$tok.dkim.amazonses.com"
  done
  printf '  MX     %-46s %s\n' "${MAIL_FROM_DOMAIN%."$DOMAIN"}" "10 feedback-smtp.$REGION.amazonses.com"
  printf '  TXT    %-46s %s\n' "${MAIL_FROM_DOMAIN%."$DOMAIN"}" "v=spf1 include:amazonses.com -all"
  printf '  TXT    %-46s %s\n' "_dmarc" "v=DMARC1; p=none; rua=mailto:contact@$DOMAIN"
fi

# --- IAM: the task role sends mail as $SENDER only ---------------------------
if ! aws iam get-role --role-name "$TASK_ROLE" >/dev/null 2>&1; then
  log "Creating the task role $TASK_ROLE"
  aws iam create-role --role-name "$TASK_ROLE" --description "portfolio-task at runtime" \
    --assume-role-policy-document '{
      "Version": "2012-10-17",
      "Statement": [{
        "Effect": "Allow",
        "Principal": { "Service": "ecs-tasks.amazonaws.com" },
        "Action": "sts:AssumeRole"
      }]
    }' >/dev/null
fi
aws iam put-role-policy --role-name "$TASK_ROLE" --policy-name portfolio-ses-send \
  --policy-document "{
    \"Version\": \"2012-10-17\",
    \"Statement\": [{
      \"Effect\": \"Allow\",
      \"Action\": \"ses:SendEmail\",
      \"Resource\": \"arn:aws:ses:$REGION:$ACCOUNT:identity/$DOMAIN\",
      \"Condition\": { \"StringEquals\": { \"ses:FromAddress\": \"$SENDER\" } }
    }]
  }"

# --- Task definition and service --------------------------------------------
if [ -z "$IMAGE" ] && ! aws ecs describe-task-definition --task-definition "$FAMILY" >/dev/null 2>&1; then
  echo "no $FAMILY yet, pass an image: aws/infra/up.sh $ACCOUNT.dkr.ecr.$REGION.amazonaws.com/portfolio:<tag>" >&2
  exit 1
fi
if [ -n "$IMAGE" ]; then
  log "Registering $FAMILY with $IMAGE"
  TASK_DEF_FILE=$(mktemp)
  sed -e "s|__IMAGE__|$IMAGE|" -e "s|__ACCOUNT__|$ACCOUNT|g" -e "s|__REGION__|$REGION|g" \
    task-definition.json >"$TASK_DEF_FILE"
  aws ecs register-task-definition --cli-input-json "file://$TASK_DEF_FILE" >/dev/null
  rm -f "$TASK_DEF_FILE"
fi
TASK_DEF=$(aws ecs describe-task-definition --task-definition "$FAMILY" --query taskDefinition.taskDefinitionArn --output text)

SERVICE_STATUS=$(aws ecs describe-services --cluster "$CLUSTER" --services "$SERVICE" --query 'services[0].status' --output text 2>/dev/null || true)
if [ "$SERVICE_STATUS" != "ACTIVE" ]; then
  log "Creating $SERVICE (desired $DESIRED)"
  aws ecs create-service --cluster "$CLUSTER" --service-name "$SERVICE" --task-definition "$TASK_DEF" \
    --desired-count "$DESIRED" --launch-type EC2 \
    --deployment-configuration 'minimumHealthyPercent=0,maximumPercent=100,deploymentCircuitBreaker={enable=true,rollback=true}' \
    >/dev/null
elif [ -n "$IMAGE" ]; then
  aws ecs update-service --cluster "$CLUSTER" --service "$SERVICE" --task-definition "$TASK_DEF" --desired-count "$DESIRED" >/dev/null
fi

log "Done"
echo "service: $SERVICE on $CLUSTER, https://omareloui.com (www. redirects)"
