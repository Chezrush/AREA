# shellcheck shell=bash disable=SC2034
# Sourced by the scripts of this directory: "options" and "target" are the arguments of ssh.

# ServerAlive: pulling the images can leave the connection silent for a while.
options=(-o BatchMode=yes -o ConnectTimeout=15 -o ServerAliveInterval=15)
if [[ -n ${DEPLOY_SSH_KEY_FILE:-} ]]; then
  options+=(-i "$DEPLOY_SSH_KEY_FILE" -o IdentitiesOnly=yes)
fi
if [[ -n ${DEPLOY_KNOWN_HOSTS_FILE:-} ]]; then
  options+=(-o "UserKnownHostsFile=$DEPLOY_KNOWN_HOSTS_FILE" -o StrictHostKeyChecking=yes)
fi
target=${DEPLOY_USER:-deploy}@$DEPLOY_HOST
