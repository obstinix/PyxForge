#!/usr/bin/env bash
# Attaches PyxForge's Windows release files to the GitHub Release for a tag, and proves it.
#
#   release-assets.sh <tag> <version> <dir>
#
# <dir> holds the build's files: PyxForge-Setup-<version>.exe, PyxForge-Portable-<version>.zip,
# the SPDX SBOM PyxForge-<version>.spdx.json and SHA256SUMS.txt (with the programs on their own,
# which are not released: they are the same programs as in the installer and the archive).
#
# The release carries them under the channel's name, so the download says what it is:
#   PyxForge-Beta-Windows-x64.exe            the installer (PyxForge-Windows-x64.exe for a
#                                            release, -RC-, -Alpha-, -Preview- for the others)
#   PyxForge-Beta-Windows-x64-Portable.zip   the portable archive
#   PyxForge-Beta-Windows-x64.spdx.json      the SBOM
#   SHA256SUMS.txt                           the SHA-256 of those three
# The bytes are the build's, so their attestations hold (they are bound to the SHA-256).
#
# - No release for the tag: one is created as a DRAFT (a pre-release when the version has a
#   suffix such as -beta.1) with the four files. Publishing stays a maintainer's step.
# - A release with all four files: nothing is uploaded; they are checked as below.
# - A release with none of them: they are uploaded. Its draft or published state is kept.
# - A release with only some of them: it stops. Mixing files from two builds would break
#   SHA256SUMS.txt, and replacing files is a maintainer's decision.
#
# Then it downloads the release's four files and checks them against SHA256SUMS.txt, and
# fails unless all four are attached and not empty. Any failed gh call fails the script.
# The result goes to the log and to a notice annotation (readable without signing in).
set -euo pipefail

tag=$1
version=$2
dir=$3
repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}

for f in "PyxForge-Setup-$version.exe" "PyxForge-Portable-$version.zip" "PyxForge-$version.spdx.json" SHA256SUMS.txt; do
	if [ ! -s "$dir/$f" ]; then
		echo "::error::$dir/$f is missing or empty"
		exit 1
	fi
done
(cd "$dir" && sha256sum -c --ignore-missing SHA256SUMS.txt)

case "$version" in
*-beta*) channel=Beta- ;;
*-rc*) channel=RC- ;;
*-alpha*) channel=Alpha- ;;
*-*) channel=Preview- ;;
*) channel= ;;
esac
base="PyxForge-${channel}Windows-x64"
out=$(mktemp -d)
cp "$dir/PyxForge-Setup-$version.exe" "$out/$base.exe"
cp "$dir/PyxForge-Portable-$version.zip" "$out/$base-Portable.zip"
cp "$dir/PyxForge-$version.spdx.json" "$out/$base.spdx.json"
(cd "$out" && sha256sum "$base.exe" "$base-Portable.zip" "$base.spdx.json" >SHA256SUMS.txt && cat SHA256SUMS.txt)
dir=$out
files=("$base.exe" "$base-Portable.zip" "$base.spdx.json" SHA256SUMS.txt)

if ! gh release view "$tag" --repo "$repo" --json tagName >/dev/null 2>&1; then
	echo "No release for $tag: creating a draft."
	flags=(--draft --verify-tag --title "PyxForge $version"
		--notes "Windows x64 installer ($base.exe) and portable archive for PyxForge $version. Check the files against SHA256SUMS.txt, and their build provenance with gh attestation verify <file> --repo $repo. $base.spdx.json lists what they contain and what built them. The installer is not code-signed yet, so Windows SmartScreen may warn on first run; see docs/INSTALL.md.")
	case "$version" in *-*) flags+=(--prerelease --latest=false) ;; esac
	gh release create "$tag" --repo "$repo" "${flags[@]}" "${files[@]/#/$dir/}"
else
	attached=$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[].name')
	present=()
	missing=()
	for f in "${files[@]}"; do
		if grep -qxF "$f" <<<"$attached"; then present+=("$f"); else missing+=("$f"); fi
	done
	if [ ${#missing[@]} -eq 0 ]; then
		echo "The release for $tag already has all ${#files[@]} files; nothing uploaded."
	elif [ ${#present[@]} -eq 0 ]; then
		echo "Uploading to the existing release for $tag: ${missing[*]}"
		gh release upload "$tag" --repo "$repo" "${missing[@]/#/$dir/}"
	else
		echo "::error::The release for $tag has ${present[*]} but not ${missing[*]}. Files from two builds would not match SHA256SUMS.txt: delete the attached ones on the release page, then run this again."
		exit 1
	fi
fi

# Check what the release really holds, by downloading it.
check=$(mktemp -d)
trap 'rm -rf "$check" "$out"' EXIT
for f in "${files[@]}"; do
	gh release download "$tag" --repo "$repo" --dir "$check" --pattern "$f"
	if [ ! -s "$check/$f" ]; then
		echo "::error::$f is not attached to the release for $tag, or is empty"
		exit 1
	fi
done
(cd "$check" && sha256sum -c SHA256SUMS.txt)

info=$(gh release view "$tag" --repo "$repo" --json url,isDraft,isPrerelease \
	--jq '"\(.url) (draft: \(.isDraft), pre-release: \(.isPrerelease))"')
sizes=$(cd "$check" && for f in "${files[@]}"; do printf '%s %s bytes; ' "$f" "$(wc -c <"$f" | tr -d ' ')"; done)
echo "Release for $tag: $info"
echo "Attached and checked: $sizes"
echo "::notice title=Release $tag::$info. Attached and checked against SHA256SUMS.txt: $sizes"
