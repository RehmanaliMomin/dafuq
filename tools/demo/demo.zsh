# Minimal zsh setup sourced (hidden) by demo.tape. Run vhs from the repo root
# after `make build` so ./dafuq is on PATH.
export PATH="$PWD:$PATH"
export HOME="$(mktemp -d)" DAFUQ_AI=false
PROMPT='%F{cyan}%~%f $ '
eval "$(dafuq alias)"
mkdir -p ~/demo/sub && cd ~/demo/sub && git init -q -b main &&
  git -c user.name=demo -c user.email=demo@example.com commit -q --allow-empty -m init && clear
