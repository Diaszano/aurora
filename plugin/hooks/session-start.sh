#!/bin/sh
# Liga o modo orquestrador quando a sessão foi aberta pelo comando `orq`.
# Reaproveita o SKILL.md para que `orq` e `/orq` tenham sempre as mesmas regras.
[ -n "${ORQ_EXECUTOR:-}" ] || exit 0
ORQ_REVIEWER=${ORQ_REVIEWER:-opus}
for m in "$ORQ_EXECUTOR" "$ORQ_REVIEWER"; do
  case "$m" in sonnet|opus|haiku|fable) ;; *) exit 0 ;; esac
done
args="$ORQ_EXECUTOR $ORQ_REVIEWER"

if grep -Eq '"source"[[:space:]]*:[[:space:]]*"compact"'; then
  echo "The user opened this session with \`orq\`, equivalent to \`/orq $args\`. If they later ran \`/orq\` with other models or \`off\`, that later choice wins over the arguments below."
else
  echo "The user opened this session with \`orq\`. This is equivalent to running \`/orq $args\` now, and it replaces any earlier \`/orq\` choice."
fi
echo
awk 'done_fm; /^---$/ && ++n == 2 { done_fm = 1 }' "$(dirname "$0")/../skills/orq/SKILL.md" | sed "s/\\\$ARGUMENTS/$args/"
