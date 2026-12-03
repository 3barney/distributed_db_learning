# Explain

> **Defend from memory.** What quantity strictly decreases after each unsuccessful comparison in your binary search, even on its last iteration?

## Day 7 · Write the short report

Use these prompts to finish the three [deliverables](README.md#deliverables). The paths below start at the repository root.

### `learning/docs/algorithms/binary-search.md`

Describe what your search returns for a match, a duplicate, and an absent value. State the invariant using the same bounds as your code. Show how the initial bounds establish it, how each update preserves it, and what the exit condition proves. Identify a quantity that decreases on every continuing iteration. Explain the time and space costs, and connect your edge-case tests to the argument.

### `learning/docs/algorithms/merge-sort.md`

Identify the base case, the two recursive subproblems, and the work of combining their results. Derive `T(n) = 2T(n/2) + O(n)` for an even split. Show how the work per level and the number of levels give the overall time bound. Describe the maximum temporary storage in use at once, including the recursion stack.

### `learning/docs/benchmarks/week01.md`

Use your recorded measurements to describe how run time changed as the input grew. Cite the sizes and measurements behind each comparison. Explain any unexpected pattern you investigated and record any question the measurements leave open.

## Oral check

Close your notes. Trace an unsuccessful binary search and justify why the target cannot remain when the search ends. Then derive merge sort's time bound aloud, starting with what happens to one input of size `n`. Reopen the reports and revise any step you could not justify.
