#!/bin/bash
# backend/internal/domain/stock/ は開発者本人が実装する範囲（CLAUDE.md 参照）。
# Claude の Edit / Write / NotebookEdit による書き込みをブロックする。
# 注意: Bash 経由の書き込みはこの hook では防げない。CLAUDE.md のルールで禁止している。
set -euo pipefail

input=$(cat)
path=$(printf '%s' "$input" | jq -r '.tool_input.file_path // .tool_input.notebook_path // empty')

# パスに ".." が混ざっても検出できるよう、末尾の domain/stock で判定する
case "$path" in
  */domain/stock|*/domain/stock/*)
    echo "ブロック: backend/internal/domain/stock/ は開発者本人が実装する範囲です。Claude は書き込めません（CLAUDE.md の「開発者本人が実装する範囲」を参照）。" >&2
    exit 2
    ;;
esac

exit 0
