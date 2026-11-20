#!/bin/sh
#
# Creates the shop listings that stock.sh meant to create.
#
# It reads the same table out of stock.sh and makes the same
# API calls, but skips the copy step: stock.sh copies each
# picture out of ~/Downloads into pictures/, and those copies
# are already committed while ~/Downloads no longer holds the
# originals.
#
# The pictures are attached by the server at startup, which
# matches them to products by slug. So: run this, then
# restart the server.
#
# Safe to run twice. A listing that already exists is refused
# by the unique slug and reported as a skip.

set -eu

BASE=${BASE:-http://localhost:8080}

case "$BASE" in
    http://localhost:*|http://127.0.0.1:*) ;;
    *)
        if [ -z "${SEED_EMAIL:-}" ] || [ -z "${SEED_PASSWORD:-}" ] || [ "${SEED_PASSWORD:-}" = password123 ]; then
            echo "Remote seeding requires SEED_EMAIL and a private SEED_PASSWORD."
            exit 1
        fi
        ;;
esac
SEED_EMAIL=${SEED_EMAIL:-stockroom@example.com}
SEED_PASSWORD=${SEED_PASSWORD:-password123}
SEED_NAME=${SEED_NAME:-Stockroom}

REPO=${REPO_DIR:-$(CDPATH= cd "$(dirname "$0")" && pwd)}

for TOOL in curl jq; do
    if ! command -v "$TOOL" >/dev/null 2>&1; then
        echo "$TOOL is required to seed the demo catalog."
        exit 1
    fi
done

SEED_TMP=$(mktemp -d /tmp/ecb-seed.XXXXXX)
trap 'rm -rf "$SEED_TMP"' EXIT
trap 'exit 1' HUP INT TERM
JAR=$SEED_TMP/cookies

if [ ! -f "$REPO/stock.sh" ]; then
    echo "No stock.sh under $REPO."
    exit 1
fi

# The rows between the <<LIST marker and the closing LIST.
# Read out of stock.sh rather than copied here, so the two
# cannot drift apart.
#
# The marker sits at the end of a line -- "done <<'LIST'" --
# rather than at the start of one, so the pattern matches it
# anywhere on the line.
awk '/<<.LIST./{f=1;next} /^LIST$/{f=0} f' \
    "$REPO/stock.sh" > "$SEED_TMP/list"

if [ ! -s "$SEED_TMP/list" ]; then
    echo "Could not read the listing table."
    exit 1
fi

if ! curl -sSf -m 5 "$BASE/health" > /dev/null; then
    echo "The server is not answering on $BASE."
    exit 1
fi

# A fresh database has no seller. Registration returns 409
# on later runs; every other failure must stop the seed.
REGISTER=$(jq -nc --arg name "$SEED_NAME" --arg email "$SEED_EMAIL" --arg password "$SEED_PASSWORD" \
    '{name:$name,email:$email,password:$password,role:"seller"}')
STATUS=$(curl -sS -m 10 -o "$SEED_TMP/response" -w '%{http_code}' \
    -X POST "$BASE/register" -H 'Content-Type: application/json' \
    -d "$REGISTER")

case "$STATUS" in
    201|409) ;;
    *)
        echo "Could not create the demo seller (HTTP $STATUS)."
        cat "$SEED_TMP/response"
        exit 1
        ;;
esac

# The body is built by jq rather than by interpolating into a
# string: half these names carry apostrophes, ampersands and
# emoji, and a quoting mistake would quietly create a listing
# with a mangled name rather than fail.
LOGIN=$(jq -nc \
    --arg email "$SEED_EMAIL" \
    --arg password "$SEED_PASSWORD" \
    '{email:$email,password:$password}')

curl -fsS -m 10 -o /dev/null -c "$JAR" -X POST "$BASE/login" \
    -H 'Content-Type: application/json' \
    -d "$LOGIN"

# curl succeeds on a 401, so the session is proved by asking
# who we are before any listing is attempted. Without this a
# failed sign in would look exactly like a run that created
# nothing.
if ! curl -fsS -m 10 -b "$JAR" "$BASE/me" \
    | jq -e --arg email "$SEED_EMAIL" '.email == ($email | ascii_downcase) and (.role == "seller" or .role == "admin")' >/dev/null; then

    echo "The seller sign in did not take. Nothing created."
    exit 1
fi

CREATED=0
SKIPPED=0

while IFS='|' read -r FILE CAT NAME PRICE MATCH; do

    [ -z "$FILE" ] && continue

    # Same reduction the server applies to a name to make its
    # slug, so this agrees with the filenames on disk.
    SLUG=$(printf '%s' "$NAME" | tr 'A-Z' 'a-z' \
        | sed 's/[^a-z0-9][^a-z0-9]*/-/g; s/^-//; s/-$//')

    if [ -z "$(ls "$REPO/pictures/$SLUG".* 2>/dev/null)" ]; then
        echo "  no picture  $SLUG"
        continue
    fi

    # Check the exact slug before creating anything. A server
    # error must never be reported as an existing listing.
    curl -fsS -m 10 -G -b "$JAR" "$BASE/products" \
        --data-urlencode "q=$NAME" \
        --data-urlencode 'include_inactive=true' \
        --data-urlencode 'per_page=100' > "$SEED_TMP/products"

    if jq -e --arg slug "$SLUG" '.data | any(.slug == $slug)' \
        "$SEED_TMP/products" >/dev/null; then
        echo "  already     $SLUG"
        SKIPPED=$((SKIPPED + 1))
        continue
    fi

    BODY=$(jq -nc \
        --arg name "$NAME" \
        --argjson category "$CAT" \
        --argjson price "$PRICE" \
        '{category_id:$category,name:$name,price:$price,currency:"NGN"}')

    curl -fsS -m 10 -b "$JAR" -X POST "$BASE/products" \
        -H 'Content-Type: application/json' \
        -d "$BODY" < /dev/null > "$SEED_TMP/response"

    ID=$(jq -er '.id' "$SEED_TMP/response")


    # Ten of each, so a listing somebody clicks is not
    # immediately sold out. Stock is a ledger, so this is a
    # movement rather than a number being set.
    curl -fsS -m 10 -o /dev/null -b "$JAR" -X POST \
        "$BASE/products/$ID/restock" \
        -H 'Content-Type: application/json' \
        -d '{"quantity":10}' < /dev/null

    echo "  created     $SLUG"

    CREATED=$((CREATED + 1))

done < "$SEED_TMP/list"

echo
echo "$CREATED created, $SKIPPED already there"
echo
echo "Now restart the server to attach the pictures."
