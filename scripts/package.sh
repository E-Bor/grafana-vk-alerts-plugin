#!/bin/sh
set -eu

id=$(node -p "require('./src/plugin.json').id")
version=$(node -p "require('./src/plugin.json').info.version")
executable=$(node -p "require('./src/plugin.json').executable")
if [ "$#" -eq 0 ]; then
    echo "Specify at least one target in PLATFORMS." >&2
    exit 1
fi

mkdir -p .build artifacts
work=$(mktemp -d "$PWD/.build/package.XXXXXX")
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM
stage="$work/$id"
mkdir -p "$stage/img" "$stage/docs"
cp src/plugin.json .build/frontend/module.js src/README.ru.md LICENSE "$stage/"
# Grafana embeds the translation in one page, so omit the repository's relative language links.
{
    sed '/<!-- repository language links -->$/d' src/README.md
    printf '\n<details>\n<summary>Russian</summary>\n\n'
    sed '/<!-- repository language links -->$/d' src/README.ru.md
    printf '\n</details>\n'
} > "$stage/README.md"
cp src/img/logo.svg "$stage/img/"
cp docs/*.md "$stage/docs/"

for platform do
    case "$platform" in
        linux/amd64|linux/arm64|darwin/amd64|darwin/arm64|windows/amd64|windows/arm64) ;;
        *) echo "Unsupported platform: $platform" >&2; exit 1 ;;
    esac
    os=${platform%/*}
    arch=${platform#*/}
    binary="$stage/${executable}_${os}_${arch}"
    if [ "$os" = windows ]; then binary="$binary.exe"; fi
    echo "Building $platform"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o "$binary" ./pkg
    chmod 0755 "$binary"
done

(cd "$work" && zip -q -X -r plugin.zip "$id")
unzip -tq "$work/plugin.zip"
archive="artifacts/$id-$version.zip"
mv "$work/plugin.zip" "$archive"
echo "$archive"
