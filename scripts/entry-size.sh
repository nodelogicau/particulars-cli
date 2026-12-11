#!/usr/bin/env bash
# entry-size.sh — where the bytes in a recall entry are, per field (#48).
#
# Measures `particulars recall --json`, compacted, which is the JSON the MCP
# knowledge_recall tool sends as its data text block (the same Entry struct,
# HTML escaping off). The MCP result also carries it as structuredContent, so
# the wire holds about twice the totals reported here; the shares are the same.
#
# Sizes are UTF-8 bytes. A field's bytes are its whole `"key":value,` fragment,
# so the categories add up to the entry. `content` lengths are in code points.
#
# Usage: scripts/entry-size.sh [workspace]   (default: $DKF_WORKSPACE or cwd)
# Needs particulars and jq on PATH.
set -euo pipefail

ws=${1:-${DKF_WORKSPACE:-.}}
pt() { particulars --workspace "$ws" "$@"; }

# Per-entry field sizes. Input: an array of entries. Output: an array of
# {id, type, total, content, unresolved, quote, source, inputs, basis,
# fixed, other, cp} where fixed is scope+retracted (on every entry) and
# other is everything else, braces and commas included.
read -r -d '' SIZES <<'JQ' || true
def frag($k; $v): ({($k): $v} | tojson | utf8bytelength) - 2 + 1;
def f($e; $k): if $e | has($k) then frag($k; $e[$k]) else 0 end;
map(. as $e
  | ($e | tojson | utf8bytelength) as $total
  | (if ($e.source.document? | type) == "object" and ($e.source.document | has("quote"))
     then frag("quote"; $e.source.document.quote) else 0 end) as $quote
  | {id, type, total: $total,
     content: f($e; "content"), unresolved: f($e; "unresolved"),
     quote: $quote, source: (f($e; "source") - $quote),
     inputs: f($e; "inputs"), basis: f($e; "basis"),
     fixed: (f($e; "scope") + f($e; "retracted")),
     cp: ($e.content | length)}
  | .other = (.total - .content - .unresolved - .quote - .source - .inputs - .basis - .fixed))
JQ

# Report on an array of size records.
read -r -d '' REPORT <<'JQ' || true
def pct($xs; $p): ($xs | sort) as $s | if ($s|length) == 0 then 0
  else $s[(((($s|length) * $p) | ceil) - 1) | if . < 0 then 0 else . end] end;
def share($n; $d): if $d == 0 then "-" else ((1000 * $n / $d | round) / 10 | tostring) + "%" end;
def breakdown:
  (map(.total) | add // 0) as $t
  | ["content","unresolved","quote","source","inputs","basis","fixed","other"] as $ks
  | "    entries \(length), \($t) bytes",
    ($ks[] as $k | (map(.[$k]) | add // 0) as $n
     | "    \({content:"content",unresolved:"unresolved",quote:"source.document.quote",
          source:"source (rest)",inputs:"inputs",basis:"basis",fixed:"scope+retracted",
          other:"everything else"}[$k] | . + (" " * (22 - length)))\($n | tostring | (" " * (7 - length)) + .)  \(share($n; $t))");
def bytype(f): (map(select(.type == "claim")) | "  claims", f), (map(select(.type == "synthesis")) | "  syntheses", f);
if $mode == "corpus" then
  "Per field, every non-withdrawn object:", bytype(breakdown),
  "", "Entry size (bytes):",
  bytype(map(.total) | "    median \(pct(.; 0.5)), p90 \(pct(.; 0.9)), max \(max // 0)"),
  "", "content length (code points):",
  bytype(map(.cp) | "    median \(pct(.; 0.5)), p90 \(pct(.; 0.9)), max \(max // 0), over 200: \(map(select(. > 200)) | length)/\(length) (\(share(map(select(. > 200)) | length; length)))")
else
  bytype(breakdown), "  both", breakdown
end
JQ

# Every non-withdrawn object: a full recall of each particular, deduplicated
# by id (merged particulars return the same objects).
corpus=$(pt register --json | jq -r '.particulars[].id' | while read -r id; do
  pt recall "$id" --json | jq -c '.entries'
done | jq -s 'add | unique_by(.id)' | jq "$SIZES")

echo "# Recall entry size per field"
echo
echo "workspace: $(cd "$ws" && pwd)"
echo
jq -r --arg mode corpus "$REPORT" <<<"$corpus"

call() { # label, recall args...
  local label=$1; shift
  local out; out=$(pt recall "$@" --json)
  local entries; entries=$(jq -c '[.entries[]?, .particulars[]?.entries[]?]' <<<"$out")
  echo
  echo "$label: response $(jq -c . <<<"$out" | tr -d '\n' | LC_ALL=C wc -c | tr -d ' ') bytes"
  jq "$SIZES" <<<"$entries" | jq -r --arg mode call "$REPORT"
}

call 'recall "Dialectical Knowledge Format", entry_limit 5' "Dialectical Knowledge Format" --entry-limit 5
call 'recall query "timeout", entry_limit 5' --query timeout --entry-limit 5
call 'recall query "entry limit", entry_limit 5' --query "entry limit" --entry-limit 5
call 'recall query "compact status", entry_limit 5' --query "compact status" --entry-limit 5
