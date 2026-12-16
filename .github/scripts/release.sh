#!/usr/bin/env bash
# Publishes the GitHub Release for a push, so nobody has to run anything by hand.
# The Release workflow runs it on every push to main and to development.
#
# On main: the version in internal/version/VERSION is released. If its Release
# does not exist yet, the pushed commit is tagged vX.Y.Z and the Release is
# published with that version's section of CHANGELOG.md. A push that keeps the
# version finds the Release already published and does nothing.
#
# On development: back-fills BACKFILL_VERSION on BACKFILL_COMMIT, a commit of
# main that was released before this workflow existed (v0.1.0). It only checks
# that the Release exists once it has been published, so it runs once. If the tag
# already exists without a Release, the back-fill is taken as withdrawn and the
# script does nothing: deleting the Release and keeping the tag withdraws it.
#
# The tag is created on the commit through the API and the Release is published
# with --verify-tag, so it can only use that tag. The tag is read again once the
# Release exists: if it names another commit, the Release is deleted (the tag is
# kept) and the script fails.
#
# Inputs, all from the environment: REPO (owner/name), REF (the pushed ref),
# PUSHED_COMMIT, BACKFILL_VERSION, BACKFILL_COMMIT, and GH_TOKEN for gh.
# VERSION_FILE overrides internal/version/VERSION, for the tests.
# It fails instead of publishing when the version is not MAJOR.MINOR.PATCH, the
# commit is not a full SHA, a back-filled commit is not on main, the tag exists
# on another commit, a GitHub lookup fails, or CHANGELOG.md has no non-empty
# section for the version.
set -euo pipefail
# In the C locale [:space:] is exactly the six ASCII whitespace characters, the
# same ones releaseVersion trims, whatever locale the runner has.
export LC_ALL=C

case "$REF" in
  refs/heads/main)
    # Only the surrounding ASCII whitespace (space, \t, \n, \v, \f, \r) is
    # trimmed, as releaseVersion does, so a VERSION with spaces or lines inside,
    # or with a Unicode space such as U+00A0, is rejected below.
    version="$(< "${VERSION_FILE:-internal/version/VERSION}")"
    version="${version#"${version%%[![:space:]]*}"}"
    version="${version%"${version##*[![:space:]]}"}"
    commit="$PUSHED_COMMIT"
    ;;
  refs/heads/development)
    version="$BACKFILL_VERSION"
    commit="$BACKFILL_COMMIT"
    ;;
  *)
    echo "::error::Releases are only published from main and development."
    exit 1
    ;;
esac

semver='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
if ! [[ $version =~ $semver ]]; then
  echo "::error::The version is not MAJOR.MINOR.PATCH."
  exit 1
fi
if ! [[ $commit =~ ^[0-9a-f]{40}$ ]]; then
  echo "::error::The commit is not a full 40-character SHA."
  exit 1
fi

tag="v$version"
if gh release view "$tag" --repo "$REPO" > /dev/null 2>&1; then
  echo "::notice::$tag is already published; nothing to do."
  exit 0
fi

# Any lookup that fails stops the script, so only a tag GitHub confirms is
# missing lets it create one.
tag_refs="$(gh api "repos/$REPO/git/matching-refs/tags/$tag" --jq "[.[] | select(.ref == \"refs/tags/$tag\")] | length")"
case "$tag_refs" in
  0) tag_exists=false ;;
  1) tag_exists=true ;;
  *)
    echo "::error::Could not tell whether $tag exists."
    exit 1
    ;;
esac

# The back-fill is one-time. A tag without a Release on development means a
# maintainer deleted the Release and kept the tag: the back-fill is withdrawn.
if [ "$REF" = refs/heads/development ] && [ "$tag_exists" = true ]; then
  echo "::notice::$tag exists without a Release; the back-fill is withdrawn and nothing is published."
  exit 0
fi

# A tag created by hand must point at the same commit.
if [ "$tag_exists" = true ]; then
  tagged="$(gh api "repos/$REPO/commits/$tag" --jq .sha)"
  if [ "$tagged" != "$commit" ]; then
    echo "::error::$tag already exists on another commit."
    exit 1
  fi
fi

if [ "$REF" = refs/heads/development ]; then
  status="$(gh api "repos/$REPO/compare/$commit...main" --jq .status)"
  case "$status" in
    identical|ahead) ;;
    *)
      echo "::error::The commit to back-fill is not on main."
      exit 1
      ;;
  esac
fi

notes="$(mktemp)"
trap 'rm -f "$notes"' EXIT
go run ./cmd/release-notes -version "$version" -changelog CHANGELOG.md > "$notes"

# The release of main is the latest, unless a newer version is already
# published. A back-filled one is the latest only when it is the first Release
# of the repository.
latest=true
if [ "$REF" = refs/heads/development ]; then
  releases="$(gh api "repos/$REPO/releases?per_page=1" --jq length)"
  case "$releases" in
    0) ;;
    1) latest=false ;;
    *)
      echo "::error::Could not count the existing releases."
      exit 1
      ;;
  esac
else
  # A retried run of an older version must not take Latest from a newer one.
  published="$(gh api "repos/$REPO/releases?per_page=100" --paginate --jq '.[] | select(.draft == false and .prerelease == false) | .tag_name | ltrimstr("v")')"
  # shellcheck disable=SC2086 # one version per line, split on purpose
  highest="$(printf '%s\n' "$version" $published | sort -V | tail -n 1)"
  if [ "$highest" != "$version" ]; then
    latest=false
  fi
fi

# The tag is created on the commit here, and --verify-tag makes the Release use
# that tag instead of creating one, so there is no --target to be ignored.
if [ "$tag_exists" = false ]; then
  gh api --method POST "repos/$REPO/git/refs" -f ref="refs/tags/$tag" -f sha="$commit" > /dev/null
fi
gh release create "$tag" --repo "$REPO" --verify-tag --title "$tag" \
  --notes-file "$notes" --latest="$latest"

# Read the tag again: if it was moved while publishing, the Release describes
# another commit. Delete the Release and keep the tag.
bound=""
bound="$(gh api "repos/$REPO/commits/$tag" --jq .sha)" || bound=""
if [ "$bound" != "$commit" ]; then
  gh release delete "$tag" --repo "$REPO" --yes
  echo "::error::$tag does not point at $commit after publishing; the Release was deleted and the tag kept."
  exit 1
fi
echo "::notice::Published $tag on $commit."
