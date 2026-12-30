#!/bin/sh
# MK-Type-Auto - Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
# Builds asr/mk-asr-{base,avx2}.exe.gz on Linux.
# Needs: git, gcc-mingw-w64-x86-64, and Rust 1.91 with the rust-src component.
set -e
here=$(cd "$(dirname "$0")" && pwd)
src=$(mktemp -d)
rev=8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0 # same commit as modelURL
git -C "$src" init -q
git -C "$src" fetch -q --depth 1 https://github.com/dkaraush/tinyasr "$rev"
git -C "$src" checkout -q FETCH_HEAD
export RUSTC_BOOTSTRAP=1 # allows -Zbuild-std on a stable compiler
cd "$src"
for v in base avx2; do
  flags=""; [ $v = avx2 ] && flags="-C target-feature=+avx2,+fma"
  RUSTFLAGS="$flags" CARGO_TARGET_DIR="$src/b-$v" cargo rustc --release --lib --no-default-features --features c-api \
    --target x86_64-pc-windows-gnu -Zbuild-std=core,alloc --crate-type staticlib
  x86_64-w64-mingw32-gcc -O2 -s -static -Iinclude "$here/asr/mkasr.c" \
    "$src/b-$v/x86_64-pc-windows-gnu/release/libtinyasr.a" -o "$here/asr/mk-asr-$v.exe"
  gzip -9 -n -f "$here/asr/mk-asr-$v.exe"
done
rm -rf "$src"
