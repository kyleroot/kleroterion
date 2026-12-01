#!/usr/bin/env bash
# Builds the reference program printed in RFC 3797, section 8, so that the
# tests can compare this package with it (see reference_test.go).
#
# The C code is extracted from the RFC's text each time and is not kept in
# this repository. Two things are supplied around it:
#
#   - MD5. The RFC's code expects the MD5 routines of RFC 1321 in "global.h"
#     and "MD5.h"; the headers written here map them onto OpenSSL's.
#   - One correction. The code allocates `pool` bytes for an array of `pool`
#     two-byte entries, and so writes past the end of it. The allocation is
#     doubled here. Nothing else in the program is changed.
#
# Usage: build.sh OUTPUT [RFC_TEXT]
# Needs: a C compiler, OpenSSL headers (libssl-dev), and curl unless RFC_TEXT
# is given.
set -euo pipefail
out=$1
rfc=${2:-}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

if [ -z "$rfc" ]; then
  rfc=$work/rfc3797.txt
  curl -fsS --max-time 60 -o "$rfc" https://www.rfc-editor.org/rfc/rfc3797.txt
fi

# The program runs from its opening comment to the end of NPentropy. Page
# breaks (a footer, a form feed and a header) fall inside it and are removed.
awk '
  /Reference code for/ && !started { started = 1; print "/*"; }
  started && /Eastlake 3rd +Informational/ { next }
  started && /^RFC 3797 +Verifiable Random Selection/ { next }
  started { gsub(/\f/, ""); print }
  /end NPentropy/ { exit }
' "$rfc" > "$work/reference.c"
grep -q 'longremainder' "$work/reference.c" || { echo "could not find the reference code in $rfc" >&2; exit 1; }

before=$(grep -c 'malloc ( (size_t)pool )' "$work/reference.c" || true)
[ "$before" = 1 ] || { echo "the allocation to correct was not found exactly once" >&2; exit 1; }
sed -i 's/malloc ( (size_t)pool )/malloc ( (size_t)pool * sizeof (unsigned short) )/' "$work/reference.c"

: > "$work/global.h"
cat > "$work/MD5.h" <<'H'
#include <openssl/md5.h>
#define MD5Init MD5_Init
#define MD5Update MD5_Update
#define MD5Final MD5_Final
char *gets(char *);
H

${CC:-cc} -std=gnu89 -w -I"$work" -o "$out" "$work/reference.c" -lcrypto -lm
