_flagcheck_line() {
  local report
  report=$(printf '%s' "$BUFFER" | command flagcheck -) || :
  zle -M "$report"
}
zle -N _flagcheck_line
bindkey '^X^F' _flagcheck_line
