#!/usr/bin/env bash
# Writes the .env of one environment, with new random secrets, in the current directory. Run it once
# on the host, in /opt/area/<environment>. It never overwrites an existing file and prints no secret.
#
#   init-env.sh <public host name> <sender address>
set -euo pipefail

host=${1:?usage: init-env.sh <public host name> <sender address>}
from=${2:?usage: init-env.sh <public host name> <sender address>}
[[ ! -e .env ]] || { echo "$PWD/.env already exists: remove it yourself to replace it" >&2; exit 1; }
umask 077

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
openssl genpkey -algorithm ed25519 -out "$work/key.pem"
signing=$(openssl pkey -in "$work/key.pem" -outform DER | tail -c 32 | base64)
public=$(openssl pkey -in "$work/key.pem" -pubout -outform DER | tail -c 32 | base64)

cat >.env <<VARS
AREA_HOST=$host
MAIL_FROM=$from
# API key of Resend, with the "sending access" permission only. To fill in.
RESEND_API_KEY=
POSTGRES_PASSWORD=$(openssl rand -hex 32)
IDENTITY_DB_PASSWORD=$(openssl rand -hex 32)
CONNECTOR_DB_PASSWORD=$(openssl rand -hex 32)
WORKFLOW_DB_PASSWORD=$(openssl rand -hex 32)
ENGINE_DB_PASSWORD=$(openssl rand -hex 32)
# Encrypts the third-party tokens: back it up apart from the database, they are lost without it.
CONNECTOR_TOKEN_KEY=$(openssl rand -base64 32)
# Encrypts the TOTP secrets: back it up apart from the database, they are lost without it.
IDENTITY_TOTP_KEY=$(openssl rand -base64 32)
GATEWAY_TOKEN_SIGNING_KEY=$signing
GATEWAY_TOKEN_PUBLIC_KEY=$public
VARS
mkdir -p env
echo "Written: $PWD/.env. Set RESEND_API_KEY in it, and the client ids of the providers in env/connector.env."
