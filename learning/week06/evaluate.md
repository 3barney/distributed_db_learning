# Evaluate · Skip lists and randomized algorithms

> **Predict before checking.** With the same byte keys and lookup order, which skip-list measurements do you predict will vary across the 100 seeds?

1. Across 100 random seeds, record maximum height, average search comparisons, and the number of nodes at each level. Preserve the workload and seed for outliers.
2. Compare skip-list and AVL search and insertion costs using corresponding key sequences. State whether you count comparisons, measure elapsed time, or both.
3. Test deletion, updates, and lower bounds below, within, and above the key range. Compare range output with the sorted reference keys.

## Evidence to retain

Record all 100 seeds or a reproducible way to obtain them, the height and level distributions, mean search comparisons, and the matched AVL comparison. Use the [Week 6 evaluation record](../docs/benchmarks/week06.md).

[Week checklist](README.md)
