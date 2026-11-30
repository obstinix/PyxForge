#!/usr/bin/env bash
# zsh-secure-fpath.sh makes zsh's function folders on a CI runner safe for compinit. Ubuntu's
# /etc/zsh/zshrc runs compinit in every interactive zsh, and compinit stops to ask "Ignore insecure
# directories and continue [y] or abort compinit [n]?" when a folder on zsh's function path is
# group- or world-writable, as some are on GitHub's Ubuntu image. A new terminal then waits on
# that question, and the shell-integration tests (internal/shellint) time out on it.
#
# The folders compaudit names lose their group and world write permission; anything still
# insecure afterwards fails this step, with the list, rather than a test later.
set -euo pipefail

audit() { zsh -fc 'autoload -Uz compaudit; compaudit' 2>/dev/null | grep '^/' || true; }

insecure=$(audit)
if [ -z "$insecure" ]; then
  echo "zsh: no insecure function folders"
  exit 0
fi
echo "zsh: securing:"
echo "$insecure"
echo "$insecure" | xargs -r -d '\n' sudo chmod g-w,o-w
left=$(audit)
if [ -n "$left" ]; then
  echo "zsh: still insecure after chmod (owned by another user?):" >&2
  echo "$left" >&2
  exit 1
fi
echo "zsh: function folders secured"
