#!/usr/bin/env bash
# Builds the reference program printed in RFC 3797, section 8, so that the
# tests can compare this package with it (see reference_test.go).
#
# The C code is extracted from the RFC's text each time and is not kept in
# this repository. Two things are supplied around it:
#
#   - MD5. The RFC's code expects the MD5 routines of RFC 1321 in "global.h"
#     and "MD5.h"; the headers written here map them onto OpenSSL's.
#   - Two corrections, both applied below and nowhere else:
#
#     1. The code allocates `pool` bytes for an array of `pool` two-byte
#        entries, and so writes past the end of it. The allocation is made
#        the right size.
#     2. Section 4 of the RFC says to order each source's values from
#        smallest to largest. The code does that for whole numbers but
#        leaves fractional ("float") values in the order typed. They are
#        sorted here before the code formats them.
#
#   Neither is in the RFC's errata as of 2026-11-30.
#
# It also builds OUTPUT-sha256: the same program with SHA-256 in place of MD5,
# to compare this package's SHA-256 with. Only what depends on the size and
# name of the hash is changed.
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

# Correction 1: the size of the selection table.
[ "$(grep -c 'malloc ( (size_t)pool )' "$work/reference.c")" = 1 ] ||
  { echo "the allocation to correct was not found exactly once" >&2; exit 1; }
sed -i 's/malloc ( (size_t)pool )/malloc ( (size_t)pool * sizeof (unsigned short) )/' "$work/reference.c"

# Correction 2: sort fractional values. The loop that formats them is
# preceded by a sort of the (whole part, fractional digits) pairs.
[ "$(grep -c 'for ( k = 0, j /= 2; k < j; k++ )' "$work/reference.c")" = 1 ] ||
  { echo "the loop over fractional values was not found exactly once" >&2; exit 1; }
sed -i 's|for ( k = 0, j /= 2; k < j; k++ )|j /= 2; kleroterion_sort_fractions ( array, sarray, j ); for ( k = 0; k < j; k++ )|' "$work/reference.c"
cat >> "$work/reference.c" <<'C'

/* Added by hack/reference/build.sh, not part of RFC 3797: order fractional
   values by magnitude. A value is a whole part and a string of fractional
   digits; a missing digit counts as zero. */
static int kleroterion_compare ( long wa, char *fa, long wb, char *fb )
{
    if ( wa != wb )
        return wa < wb ? -1 : 1;
    for ( ; *fa || *fb; fa += ( *fa != 0 ), fb += ( *fb != 0 ) )
    {
        char ca = *fa ? *fa : '0', cb = *fb ? *fb : '0';
        if ( ca != cb )
            return ca < cb ? -1 : 1;
    }
    return 0;
}

void kleroterion_sort_fractions ( long *whole, char fraction[16][256], int count )
{
    int  pass, k;
    long tw;
    char tf[256];
    for ( pass = 0; pass < count - 1; ++pass )
        for ( k = 0; k < count - 1; ++k )
            if ( kleroterion_compare ( whole[k], fraction[k],
                                       whole[k+1], fraction[k+1] ) > 0 )
            {
                tw = whole[k]; whole[k] = whole[k+1]; whole[k+1] = tw;
                strcpy ( tf, fraction[k] );
                strcpy ( fraction[k], fraction[k+1] );
                strcpy ( fraction[k+1], tf );
            }
}
C

: > "$work/global.h"
cat > "$work/MD5.h" <<'H'
#include <openssl/md5.h>
#define MD5Init MD5_Init
#define MD5Update MD5_Update
#define MD5Final MD5_Final
char *gets(char *);
H

${CC:-cc} -std=gnu89 -w -I"$work" -o "$out" "$work/reference.c" -lcrypto -lm

# The same program with SHA-256. Its 32 bytes need room, a longer loop in the
# remainder, and a wider table.
sed \
  -e 's/uc16\[16\]/uc16[32]/' \
  -e 's/dividend\[16\]/dividend[32]/' \
  -e 's/kruft = 0; i < 16; ++i/kruft = 0; i < 32; ++i/' \
  -e 's/index        hex value of MD5        div/index                      hex value of SHA-256                      div/' \
  -e 's/^\( *\)"\(%02X\)\{16\}  "$/\1"%s  "/' \
  -e 's/^\( *usel+1, \)uc16\[0\].*/\1kleroterion_hex ( uc16 ),/' \
  -e '/^ *uc16\[7\],/d' \
  -e 's/^\( *\)uc16\[14\],uc16\[15\], /\1/' \
  "$work/reference.c" > "$work/reference-sha256.c"
[ "$(grep -c 'uc16\[32\]\|dividend\[32\]\|i < 32\|of SHA-256\|"%s  "\|kleroterion_hex' "$work/reference-sha256.c")" = 7 ] ||
  { echo "the places that depend on the hash were not found once each" >&2; exit 1; }
cat >> "$work/reference-sha256.c" <<'C'

/* Added by hack/reference/build.sh, not part of RFC 3797. */
char *kleroterion_hex ( unsigned char *hash )
{
    static char text[65];
    int i;
    for ( i = 0; i < 32; ++i )
        sprintf ( text + 2 * i, "%02X", hash[i] );
    return text;
}
C
cat > "$work/MD5.h" <<'H'
#include <openssl/sha.h>
#define MD5_CTX SHA256_CTX
#define MD5Init SHA256_Init
#define MD5Update SHA256_Update
#define MD5Final SHA256_Final
char *gets(char *);
char *kleroterion_hex ( unsigned char * );
H

${CC:-cc} -std=gnu89 -w -I"$work" -o "$out-sha256" "$work/reference-sha256.c" -lcrypto -lm
