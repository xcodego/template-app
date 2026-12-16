#!/usr/bin/env bash
set -euo pipefail

# 在 cmd/ 下执行代码生成：
# - 读 config.yaml，连 MySQL/TiDB + RisingWave
# - 生成 gdbmodel、db.sql / risingwave.sql
# - 合并 word.txt 与表字段，写出 gconst/word.go
ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT_DIR/cmd"

echo "running db/codegen in $ROOT_DIR/cmd"
go run .
echo "build done"
