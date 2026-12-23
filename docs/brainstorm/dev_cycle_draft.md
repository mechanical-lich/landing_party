# Draft: a faster check cycle for `CLAUDE.md`

DRAFT, 2026-12-22, for the owner to read. Nothing here is in force.
`CLAUDE.md` is unchanged.

The owner, 2026-12-22: "It feels like they run more tests than they need
to do get the checks done and it may be slowing down the dev cycle more
than necessary. I still want to make sure we don't have regressions, but I
also feel like we are getting held back by 25 minutes worth of tests for
small iterations."

## What changes

1. A branch has two states, **ready to look at** and **ready to merge**.
   The long checks belong only to the second.
2. The long checks run **once per batch of branches**, on the branches
   merged together, not once per branch.

The tiers themselves (which code needs which check) do not change. Neither
does the rule that nothing reaches `dev` without them.

## Proposed text

### Replaces the opening of "Checking a change"

> Run the checks that match what the change touches, at the point in the
> work that calls for them. A branch is in one of two states.
>
> **Ready to look at.** The work is built and its author believes it is
> right. It has had the quick checks only, a minute or two in all:
>
> - `go build ./...` and `go vet` on the packages changed;
> - the tests for what changed, narrowed
>   (`make test-game TESTFLAGS=-test.run=Foo`), and any new tests run
>   shuffled;
> - the vmtest scripts for the screens changed
>   (`make vmtest SCRIPT=<name>`).
>
> A session stops here and reports. Every round of the owner's feedback
> returns the branch to this state with the same quick checks. Do not run
> `make test` in full, `make vmtest-all` or a soak to reach it.
>
> **Ready to merge.** The owner has said the work is right. Now the long
> checks for the tiers the change touches run, once, as described under
> "The long checks run once, on what will be merged". A branch is not
> reported as ready to merge until they have passed.
>
> The report always says which state the branch is in and names each
> check that was run and each that was not.
>
> CI only builds; these local runs are how the tests are enforced.

### The tier sections

Unchanged, but for these lines:

- "Every change: `make test`" becomes "Every change, before it merges:
  `make test`", and loses "Run `make test` in full before you finish."
- Under vmtest, "Before you finish, run `make vmtest-all`" becomes
  "Before it merges, `make vmtest-all` runs".
- Under the soaks, "Quick soaks, per change" becomes "Quick soaks, before
  a change merges".
- "If you're unsure whether a tier applies, run it" becomes "If you're
  unsure whether a tier applies, say so in the report; whoever runs the
  long checks decides."

### Replaces "Run each long check once per commit"

> ### The long checks run once, on what will be merged
>
> The long checks are `make test`, `make vmtest-all` and the soaks. They
> are run on the code that is about to land on `dev`, by one runner, with
> nothing else heavy running on the machine.
>
> - **A batch.** When one or more branches are ready to merge, they are
>   merged together onto `dev`'s head in a scratch `git worktree` (never
>   in the main checkout, and nothing is pushed or committed to `dev`).
>   The long checks run once on that result: `make test`,
>   `make vmtest-all`, and the soaks that the combined diff calls for by
>   the table above. A batch whose diff touches none of the soaks' code
>   has no soak.
> - **Who runs it.** The coordinating session, or a single branch's own
>   session when it is the only one in the batch. Never two long checks
>   at once on one machine: the second waits.
> - **Where the output goes.**
>   `<main checkout>/.claude/checks/batch-<short dev commit>-<date>/`,
>   with `<check>.log` for each check and a `branches.txt` naming each
>   branch and its head commit. The folder is git-ignored.
> - **What it is good for.** The batch's logs stand for the owner's merge
>   of those branches at those commits onto that `dev`. A code or data
>   commit to any of them afterwards, or to `dev`, needs the tiers it
>   touches again; a docs or plan commit does not.
> - **The baseline.** A soak is compared with the last batch's soak log,
>   which is `dev`'s. `dev` itself is not soaked again for a comparison.
> - **If it fails.** Read the failure before rerunning anything. If it
>   does not name its branch, rerun only the failing check on `dev` plus
>   one branch to find which. The branch that broke goes back to "ready
>   to look at"; the others merge.
> - **Checking someone else's work:** read the batch's logs; rerun only
>   what a log cannot show: the new tests, and the vmtest scripts the
>   change touched, to look at their frames.
>
> A soak fails on its thresholds. If one fails, read its table before
> changing anything: say whether the change moved the numbers, and never
> tune a threshold to make it pass unless the owner decided the new
> behaviour is right.

## What it costs and what it keeps

- **Keeps:** one full `make test`, one `make vmtest-all` and the soaks the
  diff calls for, on the exact code that lands on `dev`. Two branches are
  also checked together, which per-branch runs never did.
- **Costs:** a failure in a batch of two or more has to be traced to its
  branch: one more run of the failing check, on a failure only.
- **Time:** alone, the full set is about 13 minutes (`make test` 2,
  `make vmtest-all` 3, `make soak` 8). Today a branch runs it after each
  round of feedback, and two builds running it side by side take about 25
  minutes each. Under this draft a round of feedback costs a minute or
  two, and a batch costs 13 minutes once.

## Not in this draft

Two script changes that would help further, each a small build of its
own:

- A `make` target that reads the diff against `dev` and prints which
  tiers the path lists call for, so nobody has to judge it.
- A lock in the long `make` targets, so a second long check waits for the
  first by itself.

## Open for the owner

1. Is "the owner has said the work is right" the right trigger for the
   long checks, or should a session run them unasked once it has no open
   questions?
2. Should the coordinating session always run the batch, or may a lone
   branch's session run its own?
3. Does the full soak before `dev` merges to `main` stay as it is? (This
   draft leaves it alone.)
