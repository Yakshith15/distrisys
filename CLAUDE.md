# distrisys

Hands-on work for *Designing Distributed Systems* (Brendan Burns, 1st edition,
2017): one week, 28 Dec 2026 to 3 Jan 2027, 2 hours a day (14 hours total).
The result is one repo with five small builds and a README.

Book: `~/Desktop/Books/DesigningDistributedSystems.pdf`
Page numbers below are the printed ones. PDF page = printed page + 14.
To read a chapter: `pdftotext -layout -f <first> -l <last> <pdf> -`

## About the user

- Holds the CKAD and is very comfortable with Kubernetes. Skip the basics
  (pods, Services, Deployments, probes) and don't explain YAML.
- Asked for practicals alongside the reading.
- Has not chosen a language. Go and Python are both installed; ask on day 2.

Suggested default, not something they asked for: this is for learning, so give
hints and review their code before writing full solutions, unless they ask for
the code.

## Where to run things

- All cluster and Kubernetes work happens on iximiuz Labs, never on this Mac.
  Don't install or suggest `kind`, `minikube` or similar here.
- Ask before installing anything, even if this plan mentions it.
- Labs are ephemeral. Keep every file in this repo, one folder per day, and
  commit before a playground is stopped.

## Status

Update this section as work lands.

- [ ] Day 1: ambassador
- [ ] Day 2: hash ring started
- [ ] Day 3: sharded cache
- [ ] Day 4: scatter/gather
- [ ] Day 5: leader election
- [ ] Day 6: work queue started
- [ ] Day 7: thumbnailer finished, README written, repo pushed

As of 28 Dec 2026: nothing is built. The repo is on GitHub as
`Yakshith15/distrisys` (private).

## Plan

### Day 1, Mon 28 Dec: ch 1-4 (p. 1-39, skim 1-2)
Setup: a Kubernetes playground on iximiuz Labs.
Build: an ambassador container that sends 10% of traffic to a second version.
Done when: about 100 of 1,000 requests reach v2, and the app container has no
knowledge of the split.

### Day 2, Tue 29 Dec: ch 5-6 (p. 45-71, skim 5)
Build: start a consistent hash ring with virtual nodes, with tests.
Done when: keys map to nodes deterministically and spread roughly evenly.

### Day 3, Wed 30 Dec: no reading
Build: put the ring in front of 3 cache shards, then add a fourth.
Done when: moved keys are measured for both approaches. Expect about 25% with
the ring and about 75% with `hash % N`.

### Day 4, Thu 31 Dec: ch 7-8 (p. 73-92, skim 8)
Build: a scatter/gather service with a root, several leaves and a timeout per
leaf. Make one leaf slow.
Done when: latency is compared with and without the timeout, and the root
returns partial results when a leaf times out.

### Day 5, Fri 1 Jan: ch 9 (p. 93-105, read slowly)
Build: leader election with etcd leases and at least 2 candidates.
Done when: killing the leader hands over leadership after the lease expires.
Then pause the leader past its lease and resume it: it may still act as leader.
Explain how a fencing token prevents the damage.

### Day 6, Sat 2 Jan: ch 10-12 (p. 109-141)
Build: start a work queue on Kubernetes Jobs, with a source container and a
worker container (interfaces on p. 110-113).
Done when: each work item creates exactly one Job, and restarting the queue
manager does not process items twice.

### Day 7, Sun 3 Jan: ch 13 (p. 143-144)
Build: finish the video thumbnailer (p. 115) on top of the queue. Write the
README: what each build shows, plus the numbers measured on days 3 and 4.
Done when: the repo is pushed.

If behind, cut day 1's build first. Keep days 3 and 5.

Left out on purpose: the `topz` sidecar and the replicated nginx service, which
are too basic for a CKAD holder.

## Where the 2017 book is out of date

- `extensions/v1beta1` and `apps/v1beta1` are gone. Use `apps/v1`, which also
  requires `spec.selector`.
- Ch 8 uses Kubeless, which is discontinued. Read it for the ideas only.
- Ch 9 uses the CoreOS etcd operator, which is archived. Run plain etcd.
- Ch 9's `etcdctl set --swap-with-value` is v2 syntax. Use `etcdctl txn` and
  `etcdctl lease grant`.
- Not checked: whether the `ganomede/twemproxy` image (ch 3 and 6) still pulls
  or runs on arm64.

## Local environment (checked 28 Dec 2026)

- Apple Silicon Mac (arm64), so check that images support arm64.
- Installed: Docker 29.10.1, kubectl 1.36.1, Go 1.25.5, Python 3.14,
  Node 18.20.8.

## Open item: the plan is not on the Upskill Board

Filing failed on 28 Dec 2026. The CLI could not reach the board's Supabase
backend: its hostname returned NXDOMAIN, from public DNS as well. The project is
probably paused or deleted. The board's web page still loads. Only the user can
restore it, from the Supabase dashboard.

Once it is back, run `list` to check for duplicates, then file it:

```bash
node ~/Desktop/claude/projects/upskill-board/scripts/board.mjs \
  add "Finish Designing Distributed Systems with 5 practicals" \
  --track "System Design" --priority medium --due 2027-01-03 \
  --notes "Plan: ~/Desktop/claude/projects/distrisys/CLAUDE.md"
```

Close it with the repo URL as evidence. The command needs network access outside
the Claude Code sandbox, because Node 18's fetch ignores the sandbox proxy.

## After this book

*Designing Data-Intensive Applications*, 2nd edition, is also in
`~/Desktop/Books`. It covers what this book skips: consistency, replication,
failure handling and fencing.
