# Release helper. See docs/release.md.

SHELL := bash
.SHELLFLAGS := -euo pipefail -c
.ONESHELL:

# The git remote that holds the project's main branch.
REMOTE ?= origin

export RELEASE_VERSION
export REMOTE

.PHONY: release
# release: set a new version, commit, tag and push. The push of the tag triggers
# the release workflow in .github/workflows/release.yml, which builds and
# publishes the images and creates the GitHub release.
#
#   RELEASE_VERSION=v0.1.0 make release
#   RELEASE_VERSION=v0.1.0-rc.0 make release
#
# Release candidates are cut from main like any other release: CI refuses a tag
# that is not on main.
release:
	@
	fail() { echo "release: $$*" >&2; exit 1; }

	[ -n "$${RELEASE_VERSION:-}" ] \
	  || fail "RELEASE_VERSION is not set, e.g. RELEASE_VERSION=v0.1.0 make release"

	# Same shape the release workflow's tag filter accepts.
	pattern='^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z][0-9A-Za-z.-]*)?$$'
	[[ "$$RELEASE_VERSION" =~ $$pattern ]] \
	  || fail "RELEASE_VERSION '$$RELEASE_VERSION' must look like v0.1.0 or v0.1.0-rc.0"

	# CI refuses a tag that is not on main, so refuse to cut one here.
	branch="$$(git rev-parse --abbrev-ref HEAD)"
	[ "$$branch" = main ] || fail "must be on main, not '$$branch'"
	[ -z "$$(git status --porcelain)" ] || fail "working tree is not clean"

	# Release exactly what the remote's main has. Anything local and unpushed
	# would be pushed along with the release commit without having been reviewed.
	git fetch --quiet "$$REMOTE" main
	[ "$$(git rev-parse HEAD)" = "$$(git rev-parse FETCH_HEAD)" ] \
	  || fail "local main is not at $$REMOTE/main; pull or push first"

	if git rev-parse --quiet --verify "refs/tags/$$RELEASE_VERSION" >/dev/null; then
	  fail "tag $$RELEASE_VERSION already exists locally"
	fi
	remote_tag="$$(git ls-remote --tags "$$REMOTE" "refs/tags/$$RELEASE_VERSION")"
	[ -z "$$remote_tag" ] || fail "tag $$RELEASE_VERSION already exists on $$REMOTE"

	printf 'Release version %s from %s? [y/N] ' "$$RELEASE_VERSION" "$$(git rev-parse --short HEAD)"
	read -r answer || answer=n
	[ "$$answer" = y ] || fail "cancelled"

	# The version in version.txt is the default image tag of `tptctl django
	# install`. The swagger version in main_gen.go is generated from it, so
	# keep the two in step.
	printf '%s\n' "$$RELEASE_VERSION" > internal/version/version.txt
	awk -v version="// @version $$RELEASE_VERSION" \
	  '/\/\/ @version/ {print version; next} 1' \
	  cmd/rest-api/main_gen.go > cmd/rest-api/main_gen.go.tmp
	mv cmd/rest-api/main_gen.go.tmp cmd/rest-api/main_gen.go
	grep -Fxq "// @version $$RELEASE_VERSION" cmd/rest-api/main_gen.go \
	  || fail "did not find the '// @version' line in cmd/rest-api/main_gen.go"

	git add internal/version/version.txt cmd/rest-api/main_gen.go
	git commit -m "release: cut version $$RELEASE_VERSION"
	git tag "$$RELEASE_VERSION"

	# Push the commit and only this tag, together. If the push is refused,
	# neither reaches the remote.
	if ! git push --atomic "$$REMOTE" main "refs/tags/$$RELEASE_VERSION"; then
	  echo "release: push failed and nothing was pushed. To undo the local release:" >&2
	  echo "  git tag -d $$RELEASE_VERSION && git reset --hard HEAD~1" >&2
	  exit 1
	fi
	echo "version $$RELEASE_VERSION released; follow the release workflow in GitHub Actions"
