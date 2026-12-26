#!/bin/bash
set -euo pipefail

die() {
    echo "❌ $*" >&2
    exit 1
}

# ===== Paths =====
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# ===== Local prerequisites =====
for cmd in ssh rsync; do
    command -v "$cmd" >/dev/null 2>&1 || die "'$cmd' is required but was not found."
done

# ===== Load deploy config =====
if [ ! -f "$SCRIPT_DIR/deploy.env" ]; then
    die "deploy.env not found! Copy deploy.env.example to deploy.env and fill it in."
fi

if [ ! -f "$PROJECT_ROOT/.env" ]; then
    die ".env not found! Copy .env.example to .env and fill it in before deploying."
fi

set -a
source "$SCRIPT_DIR/deploy.env"
set +a

: "${VPS_USER:?VPS_USER is required}"
: "${VPS_HOST:?VPS_HOST is required}"
: "${VPS_PATH:?VPS_PATH is required}"

case "$VPS_PATH" in
    /*) ;;
    *) die "VPS_PATH must be an absolute path (got: $VPS_PATH)" ;;
esac

SSH_TARGET="$VPS_USER@$VPS_HOST"
echo "🚀 Deploying to $SSH_TARGET:$VPS_PATH..."

# ===== VPS checks =====
if ! ssh "$SSH_TARGET" true; then
    die "Cannot SSH to $SSH_TARGET."
fi

if ! ssh "$SSH_TARGET" "docker compose version >/dev/null 2>&1"; then
    die "Docker Compose is not available for $VPS_USER on $VPS_HOST.
   Install Docker and make sure $VPS_USER is in the docker group."
fi

# Create the target directory before the first rsync.
if ! ssh "$SSH_TARGET" "mkdir -p $(printf '%q' "$VPS_PATH")"; then
    die "Cannot create or write $VPS_PATH as $VPS_USER.
   Run once on the VPS as root:
   install -d -o $VPS_USER -g $VPS_USER $(printf '%q' "$VPS_PATH")"
fi

# ===== Sync files =====
# Excluded files are also protected from --delete.
rsync -avz --delete \
  --exclude '.git' \
  --exclude '.github/' \
  --exclude '.idea/' \
  --exclude '.vscode/' \
  --exclude '.editorconfig' \
  --exclude '.gitignore' \
  --exclude 'bin/' \
  --exclude '*.md' \
  --exclude 'deploy/deploy.env' \
  --exclude 'deploy' \
  --exclude 'Makefile' \
  "$PROJECT_ROOT/" "$SSH_TARGET:$VPS_PATH/"

echo "📦 Files synced."

# ===== Remote setup + run =====
ssh "$SSH_TARGET" "VPS_PATH=$(printf '%q' "$VPS_PATH") bash -s" <<'EOF'
set -euo pipefail

fail() {
  echo "❌ $*" >&2
  exit 1
}

cd "$VPS_PATH"

COMPOSE_FILE="docker-compose.yaml"

[ -f "$COMPOSE_FILE" ] || fail "Compose file not found on server: $VPS_PATH/$COMPOSE_FILE"
[ -f .env.example ] || fail ".env.example not found on server: $VPS_PATH/.env.example"

# Check the server runtime env file before building.
[ -f .env ] || fail "Server .env not found: $VPS_PATH/.env"
echo "✓ Using server .env: $VPS_PATH/.env"

echo "🐳 Building & starting containers..."
docker compose -f "$COMPOSE_FILE" down || true
docker compose -f "$COMPOSE_FILE" build --no-cache
docker compose -f "$COMPOSE_FILE" up -d --remove-orphans

echo "✅ VPS deployment finished!"
EOF

echo "🎉 Deploy completed successfully!"
