# iximiuz Labs commands

Run these in a terminal on the Mac. Replace `<id>` with the ID from
`labctl playground list`.

## Sign in

```bash
labctl auth whoami      # am I signed in?
labctl auth login       # sign in (opens a browser page)
```

## Start a lab

```bash
labctl playground start k3s-bare --ssh     # start and log in
labctl playground start k3s-bare --open    # start and open in the browser
labctl playground catalog                  # list all official labs
```

| Lab | What it is |
|---|---|
| `k3s-bare` | Small one-node Kubernetes. Enough for day 1. |
| `k3s` | Several nodes, with a load balancer and Helm |
| `k8s-omni` | Several nodes, built with kubeadm |
| `golang` | Go and an editor, no Kubernetes |

## Use a running lab

```bash
labctl playground list                # running labs and their IDs
labctl playground list --all          # include stopped and recently ended ones
labctl ssh <id>                       # log in again
labctl playground open <id>           # open it in the browser
labctl playground lifetime <id>       # show how long it lasts
labctl playground lifetime <id> 3h    # change it (counted from the start)
```

## Finish

```bash
labctl playground stop <id>       # pause, keeps its state
labctl playground restart <id>    # resume a stopped lab
labctl playground destroy <id>    # delete it and everything in it
```

Commit and push before you destroy a lab.

## Get files into the lab

With git, inside the lab:

```bash
git clone https://github.com/Yakshith15/distrisys.git    # first time
cd ~/distrisys && git pull                               # after pushing a change
```

If the repo is private again, copy from the Mac instead:

```bash
labctl cp -r ./day1-ambassador <id>:~/day1-ambassador    # Mac to lab
labctl cp <id>:~/some/file ./some/file                   # lab to Mac
```

## The usual loop

1. Edit on the Mac.
2. `git add <files>`, `git commit -m "..."`, `git push`
3. In the lab: `git pull`, then `kubectl apply -f <file>`

## More help

```bash
labctl --help
labctl playground start --help
```
