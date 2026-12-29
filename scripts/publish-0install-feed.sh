#!/usr/bin/env bash
set -euo pipefail

# Generates the 0install feed for a release version and publishes it to the
# gh-pages branch.
#
# Usage: scripts/publish-0install-feed.sh <version>
# The version is the release version without the leading v, for example 1.2.0.
#
# Requires: 0template, gpg, python3, git. Expects the context variables
# GITHUB_TOKEN and GPG_KEY (base64 encoded armored private key without a
# passphrase; CircleCI context variables cannot hold multi-line values,
# so the armored key text is decoded with base64 first).
# The run must start after the release archives are uploaded, because
# 0template downloads them to compute the manifest digests.
# The merge and signature come from scripts/merge-feed.py, because the
# Python 0publish cannot sign with current Python versions (0publish issue 5).

cd "$(dirname "$0")/.."

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <version>"
  echo "The version is the release version without the leading v, for example 1.2.0."
  exit 1
fi

version="$1"
released="$(date -u +%F)"
gh_owner=timo-reymann
gh_repo=deterministic-zip
feed_url="https://timo-reymann.github.io/deterministic-zip/deterministic-zip.xml"
repo_url="https://x-access-token:${GITHUB_TOKEN}@github.com/${gh_owner}/${gh_repo}.git"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# Import the release key. The key must have no passphrase for unattended use.
if [[ $GPG_KEY == -----BEGIN* ]]; then
  printf '%s\n' "$GPG_KEY" | gpg --batch --import
else
  printf '%s' "$GPG_KEY" | base64 --decode | gpg --batch --import
fi
key_id="$(gpg --list-secret-keys --with-colons | awk -F: '/^sec/ { print $5; exit }')"
if [[ -z "$key_id" ]]; then
  echo "error: no signing key found after GPG import" >&2
  exit 1
fi
echo "Signing feeds with key $key_id"

# Generate the feed for the new version. 0template downloads the five release
# archives from the GitHub release and fills in sizes, digests and IDs.
feed_dir="$work/feed"
mkdir "$feed_dir"
cp packaging/0install/deterministic-zip.xml.template "$feed_dir/"
(cd "$feed_dir" && 0template deterministic-zip.xml.template version="$version" released="$released")
generated="$feed_dir/deterministic-zip-$version.xml"

# Check out the feed branch. The first run starts a new branch.
if git clone --branch gh-pages "$repo_url" "$work/pages" 2>/dev/null; then
  master="$work/pages/deterministic-zip.xml"
else
  echo "No gh-pages branch found. Creating a new one."
  rm -rf "$work/pages"
  mkdir "$work/pages"
  git -C "$work/pages" init -q
  git -C "$work/pages" symbolic-ref HEAD refs/heads/gh-pages
  git -C "$work/pages" remote add origin "$repo_url"
  master=""
fi

if [[ -f "$master" ]]; then
  # Merge the new version into the master feed and re-sign it. --canonical
  # re-points the feed-for element of an existing master feed to the current
  # feed URL, so a feed URL migration survives the next merge.
  python3 scripts/merge-feed.py --canonical "$feed_url" "$master" "$generated" "$key_id"
else
  # The generated feed becomes the first version of the master feed.
  # merge-feed.py signs it and the public key is exported next to it below,
  # so 0install clients can fetch the key from the same directory.
  python3 scripts/merge-feed.py --init "$feed_url" --canonical "$feed_url" "$work/pages/deterministic-zip.xml" "$generated" "$key_id"
fi

# Publish the logo next to the feed, so the feed icon URL stays valid.
cp .github/images/logo.png "$work/pages/deterministic-zip.png"

# Store the public key next to the feed, so 0install clients can fetch the
# key from the same directory when they import the feed.
gpg --export "$key_id" > "$work/pages/$key_id.gpg"

git -C "$work/pages" config user.name "CircleCI"
git -C "$work/pages" config user.email "no-reply@circleci.com"
git -C "$work/pages" add -A
git -C "$work/pages" commit -q -m "chore: Publish feed for ${version} [skip ci]"
git -C "$work/pages" push -q origin gh-pages

echo "Published feed: ${feed_url}"
