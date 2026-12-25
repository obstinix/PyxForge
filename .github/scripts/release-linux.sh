#!/usr/bin/env bash
# Attaches PyxForge's Linux release files to the GitHub Release for a tag, beside the Windows
# files that release-assets.sh put there, and proves it.
#
#   release-linux.sh <tag> <version> <dir>
#
# <dir> holds what tools/linuxpkg wrote: the Debian package, the portable archive, the AppImage and
# SHA256SUMS-linux.txt. They keep their names, which carry the version: the updater of an installed
# PyxForge and the website look for them. With all of them attached already nothing is uploaded; with
# only some of them it stops, because files of two builds would not match their checksums.
set -euo pipefail

tag=$1
version=$2
dir=$3
repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}
files=("PyxForge-$version-linux-x64.deb" "PyxForge-Portable-$version-linux-x64.tar.gz" "PyxForge-$version-linux-x64.AppImage" SHA256SUMS-linux.txt)

(cd "$dir" && sha256sum -c SHA256SUMS-linux.txt)
attached=$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[].name')
missing=()
for f in "${files[@]}"; do
	[ -s "$dir/$f" ] || { echo "::error::$dir/$f is missing or empty"; exit 1; }
	grep -qxF "$f" <<<"$attached" || missing+=("$f")
done
case ${#missing[@]} in
0) echo "The release for $tag already has the Linux files; nothing uploaded." ;;
"${#files[@]}") gh release upload "$tag" --repo "$repo" "${files[@]/#/$dir/}" ;;
*)
	echo "::error::The release for $tag has some of the Linux files but not ${missing[*]}: delete the attached ones on the release page, then run this again."
	exit 1
	;;
esac

# Check what the release really holds, by downloading it.
check=$(mktemp -d)
trap 'rm -rf "$check"' EXIT
for f in "${files[@]}"; do
	gh release download "$tag" --repo "$repo" --dir "$check" --pattern "$f"
done
(cd "$check" && sha256sum -c SHA256SUMS-linux.txt)
echo "::notice title=Release $tag::The Linux files are attached and checked against SHA256SUMS-linux.txt: ${files[*]}"
