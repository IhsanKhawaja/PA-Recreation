#!/bin/zsh
# refresh.sh <branch>: merge origin/main into origin/<branch> in a scratch worktree, resolve
# append-only doc conflicts (DEVLOG: main first; other .md files: keep both sides), run the
# done checks, and push. Exits 3 (leaving the worktree in place) if a code conflict remains.
#
# Used by the PM session to keep open PRs mergeable without resuming the author agent.
# Run it with `zsh scripts/pm/refresh.sh <branch>` from anywhere inside the repo.
set -e
R=$(git rev-parse --show-toplevel)
P=$R/scripts/pm
b=$1
d=${TMPDIR:-/tmp}/orbitfall-refresh-${b//\//-}
cd $R
git fetch -q
git worktree add -q --detach $d origin/$b
cd $d
if ! git merge -q --no-edit origin/main >/dev/null 2>&1; then
  for f in $(git diff --name-only --diff-filter=U); do
    case $f in
      docs/DEVLOG.md) python3 -I $P/devlog_resolve.py $f ;;
      *.md) python3 -I -c "
import sys,re
p=sys.argv[1]; t=open(p).read()
t=re.sub(r'<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n', lambda m: m.group(1)+m.group(2), t, flags=re.S)
open(p,'w').write(t)" $f ;;
      *) echo "CODE CONFLICT: $f (worktree left at $d)"; exit 3 ;;
    esac
    git add $f
  done
  git commit -q --no-edit
fi
test -z "$(gofmt -l cmd internal)"
go vet ./...
go test ./... 2>&1 | grep -v "^ok\|no test files" || true
go test ./... >/dev/null
go run ./cmd/simbench -ai 1,2 -ticks 6000 | grep "state hash"
git push -q origin HEAD:$b
echo "pushed $b"
cd $R
git worktree remove $d
