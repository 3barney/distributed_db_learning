# Evaluate

> **Predict before checking.** With distinct keys and a linear search that returns at its first match, what shape do you predict for the comparison-count plot if every target is the first element?

## Day 5 · Compare results

- For each search, check that a reported index is in bounds and holds the target. For a standard-library reference on Go 1.18, run `sort.SearchInts` on a sorted copy of the input and check whether its insertion point contains the target. On duplicate values, test the index guarantee you chose. Give binary search sorted data.
- For merge sort, keep a copy of each original input, sort that copy with the standard library, and compare the entire expected sequence with your result. Include an empty input, odd and even lengths, reverse order, and repeated values.
- Repeat the comparisons on randomized inputs. For a failure, record the input, the target if relevant, the expected result, and the actual result so you can repeat the case.
- Include negative numbers in the search cases. Compare both insertion sort and merge sort with the standard-library sort on copies of the same inputs. Use a failing randomized input as a reproducible test case if you find one.

## Day 6 · Benchmark growth

Choose several increasing sizes. For each search, describe where the target occurs or whether it is absent. For merge sort, record the starting order. Keep these conditions consistent across sizes, and give every sort iteration fresh equivalent input. State whether input preparation is included in the timed work.

Across those sizes, generate 100,000 sorted test inputs. On each input, use the same target for linear and binary search. Count inspected elements separately from the timed runs, then plot comparison count against input size for both searches. Label the axes and record how the target positions were selected.

Record the command, Go version, machine, input choices, and measurements in `learning/docs/benchmarks/week01.md` at the repository root. A table with these columns will support the analysis.

| Algorithm | Input size | Input or target condition | Measured ns/op |
| --- | ---: | --- | ---: |
| | | | |

Compare neighboring sizes for the same algorithm and input condition. If the trend surprises you, inspect the timed work, repeat the measurement, and describe what the repeat showed. Distinguish observations from explanations that still need evidence.
