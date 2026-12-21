_flagcheck_line() {
  printf '\n'
  printf '%s' "$READLINE_LINE" | command flagcheck - || :
}
bind -x '"\C-x\C-f":_flagcheck_line'
