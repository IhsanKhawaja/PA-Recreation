import re, sys
# Resolve append-only conflicts in an md file: main's (theirs) block first, then the branch's (ours).
p = sys.argv[1]
t = open(p).read()
pat = re.compile(r"<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n", re.S)
n = 0
def rep(m):
    global n
    n += 1
    ours, theirs = m.group(1), m.group(2)
    return theirs.rstrip("\n") + "\n\n" + ours
t = pat.sub(rep, t)
assert "<<<<<<<" not in t and ">>>>>>>" not in t
open(p, "w").write(t)
print("resolved", n)
