#!/usr/bin/env bash
# PRWD 三端一键构建脚本
set -e

echo "🔨 Building PRWD for all platforms..."

GOOS=windows GOARCH=amd64 go build -o skills/windows/prwd/prwd.exe .
echo "  ✅ windows/amd64 → skills/windows/prwd/prwd.exe"

GOOS=linux GOARCH=amd64 go build -o skills/linux/prwd/prwd .
echo "  ✅ linux/amd64   → skills/linux/prwd/prwd"

GOOS=darwin GOARCH=amd64 go build -o skills/darwin/prwd/prwd .
echo "  ✅ darwin/amd64   → skills/darwin/prwd/prwd"

echo ""
echo "🎉 Done! All binaries built successfully."
ls -lh skills/*/prwd/prwd* 2>/dev/null || true
