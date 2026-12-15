# Git tree verification

`master-origin` preserves the original history. `master` builds on the reconstructed history and uses eight split migrations. The verification commit on `master-rewrite` restores the original migration layout. The report is recorded in a follow-up commit so the verification snapshot has the exact original tree.

| Snapshot | Commit | Git tree ID |
| --- | --- | --- |
| Original history | `94b208e5ebe3718ad31f4bd0722a19bd27a20ca9` | `48d5674cf52feff215c48fd7f2034d51ec59da93` |
| Reconstructed baseline with eight migrations | `94532c9a7c7377971ebe91f43374e2f37121ff56` | `8d9a11dddf92f4b2a39b1f3a255acf255a838a5f` |
| Reconstructed snapshot with original migrations | `7ff4d143a2fdbaf09f989e4def0e540b8d45b112` | `48d5674cf52feff215c48fd7f2034d51ec59da93` |

## Reproduce the comparison

Run the commands below from a clone that contains `master-origin` and `master-rewrite`. Fetch those branches from `origin` if needed.

```bash
git rev-parse '94b208e5ebe3718ad31f4bd0722a19bd27a20ca9^{tree}' '7ff4d143a2fdbaf09f989e4def0e540b8d45b112^{tree}'
git diff --exit-code 94b208e5ebe3718ad31f4bd0722a19bd27a20ca9 7ff4d143a2fdbaf09f989e4def0e540b8d45b112
```

The first command prints the same tree ID twice. The second prints nothing and exits with status 0. Use the pinned verification commit so the comparison continues to work after this branch advances.

## Compare the split migration baseline

```bash
git diff --stat 94b208e5ebe3718ad31f4bd0722a19bd27a20ca9 94532c9a7c7377971ebe91f43374e2f37121ff56 -- migrations/
git diff --exit-code 94b208e5ebe3718ad31f4bd0722a19bd27a20ca9 94532c9a7c7377971ebe91f43374e2f37121ff56 -- . ':(exclude)migrations/**'
```

The first command lists migration changes. The second prints nothing and exits with status 0 because the baseline matches the original outside `migrations/`.

Both migration sets were applied, rolled back, and reapplied with Goose 3.27.0
on PostgreSQL 17.9. The schema-only dumps matched after excluding ownership and
privileges and stripping the random restriction keys. The recorded SHA-256
of both normalized dumps is
`8bec68e12621a49d0381838e66b43ab07e732c5b0dd84c1cd1902cb727b7d6a7`.
