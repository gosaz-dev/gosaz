#!/usr/bin/env bash
# Flags AI-sounding patterns in Markdown. Usage: check-style.sh [paths...]
# Defaults to the repo's own docs. Prints file:line:match. Exit 1 if anything matched.
set -u
cd "$(dirname "$0")/../.." || exit 2
paths=("$@")
[ ${#paths[@]} -eq 0 ] && paths=(README.md CONTRIBUTING.md SECURITY.md AGENTS.md docs docs-site/docs skills .agents/skills/gosaz examples/ecommerce/README.md tests/README.md)

hits=0
check() { # label, regex (PCRE, case-insensitive)
  local out
  out=$(grep -rniP --include='*.md' --include='*.mdx' "$2" "${paths[@]}" 2>/dev/null | grep -v 'check-style: ok')
  if [ -n "$out" ]; then
    echo "== $1 ($(echo "$out" | wc -l))"; echo "$out" | head -40; hits=1
  fi
}

check "banned words" '\b(delve|deep[- ]dive|unpack|robust|comprehensive|seamless(ly)?|effortless(ly)?|frictionless|leverag(e|es|ing)|utiliz(e|es|ing)|harness(es|ing)?|facilitat(e|es)|crucial|pivotal|vital|tapestry|landscape|realm|showcas(e|es|ing)|underscor(e|es)|foster(s|ing)?|bolster|elevat(e|es)|empower(s|ing)?|supercharg(e|ed)|unlock(s)?|cutting[- ]edge|best[- ]in[- ]class|battle[- ]tested|enterprise[- ]grade|production[- ]ready|blazing(ly)?[- ]fast|lightning[- ]fast|game[- ]changer)\b'
check "minimizers" '\b(simply|easily|effortlessly|straightforward)\b'
check "filler" "(it'?s worth noting|it is worth noting|it'?s important to|importantly,|notably,|in this (guide|page|section|document),? (we|you)('ll| will)|let'?s (dive|explore|take a look)|below you'?ll find|in conclusion|in summary|to sum up|whether you'?re)"
check "allows/enables you" '\b(allows|enables) you to\b|provides the ability'
check "serves as" '\b(serves|stands|acts) as (a|an|the)\b'
check "vague quantity" '\b(a wide (range|variety) of|a variety of|numerous)\b'
check "not X but Y" "(not just [^.]{1,40}, but|it'?s not [^.]{1,30}[.,;] it'?s|isn'?t (just|merely|only) [^.]{1,40}[.,;—-] it'?s)"
check "trailing -ing clause" ', (ensuring|enabling|allowing|making it|highlighting|providing) '
check "em dash" '—'
check "emoji" '[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}\x{2705}\x{274C}\x{2B50}]'
check "bold bullet lead-in" '^\s*[-*] \*\*[^*]{1,40}\*\*:?'
check "exclamation" '[a-z]!(\s|$)'
exit $hits
