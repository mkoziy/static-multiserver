#!/usr/bin/env sh
set -eu

CONFIG_ORIG=/app/config/projects.json.orig
CONFIG_NEW=/app/config/projects.json
SRV_DIR=/srv

mkdir -p "$SRV_DIR"

if [ ! -f "$CONFIG_ORIG" ]; then
  echo "config not found: $CONFIG_ORIG" >&2
  exit 1
fi

# Copy original config to new config (we'll update dist_path values in-place)
cp "$CONFIG_ORIG" "$CONFIG_NEW"

projects_count=$(jq '.projects | length' "$CONFIG_ORIG")

i=0
while [ "$i" -lt "$projects_count" ]; do
  name=$(jq -r --argjson idx "$i" '.projects[$idx].name' "$CONFIG_ORIG")
  source=$(jq -r --argjson idx "$i" '.projects[$idx].source' "$CONFIG_ORIG")
  branch=$(jq -r --argjson idx "$i" '.projects[$idx].branch // "main"' "$CONFIG_ORIG")
  dist_path=$(jq -r --argjson idx "$i" '.projects[$idx].dist_path // "dist"' "$CONFIG_ORIG")

  # sanitize name for directories
  safe_name=$(echo "$name" | tr ' /' '__')

  clone_dir="/tmp/clone_$safe_name"
  dst="$SRV_DIR/$safe_name"

  # Clean up any previous clone
  if [ -d "$clone_dir" ]; then
    rm -rf "$clone_dir"
  fi

  echo "Cloning $source (branch: $branch) into $clone_dir"
  if ! git clone --depth 1 --branch "$branch" "$source" "$clone_dir" >/dev/null 2>&1; then
    echo "warning: failed to clone $source" >&2
    # still ensure dst exists so server won't error
    rm -rf "$dst"
    mkdir -p "$dst"
  else
    src_dist="$clone_dir/$dist_path"
    rm -rf "$dst"
    if [ -d "$src_dist" ]; then
      echo "Copying $src_dist -> $dst"
      mkdir -p "$dst"
      cp -a "$src_dist/." "$dst/"
    else
      echo "Warning: dist path not found for $name: $src_dist" >&2
      mkdir -p "$dst"
    fi
  fi

  # Update the new config to point dist_path to the served directory
  tmp=$(mktemp)
  jq --argjson idx "$i" --arg newpath "$dst" '.projects[$idx].dist_path = $newpath' "$CONFIG_NEW" > "$tmp"
  mv "$tmp" "$CONFIG_NEW"

  i=$((i+1))
done

# Exec the server (will use /app/config/projects.json)
exec /app/server
