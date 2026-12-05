# Baseline Model Evaluation With Stratified Splits and Leakage Checks

Before any real model is trained, an applied ML project needs an honest baseline: a reproducible train/eval split, a trivial predictor, one number describing how well it does, and a check that no row appears in both splits. If a sophisticated model cannot beat this baseline on a clean split, it is not learning anything real.

## Task

You are given a tabular dataset where each row has a stable integer id, some categorical features and a class label. Build the baseline report:

1. **Split**: rows with `id % K == 0` go to the eval set; all other rows go to the training set.
2. **Majority classifier**: the label that occurs most often in the training set. Break ties by taking the lexicographically smallest label.
3. **Accuracy**: fraction of eval rows whose label equals the majority label, printed as a reduced fraction `numerator/denominator` (`0/1` if the eval set is empty).
4. **Leakage**: number of eval rows whose feature tuple exactly matches some training row (the label is ignored when comparing).
5. **Per-class counts**: for each label appearing in either split, in lexicographic order, print `CLASS <label> <train_count> <eval_count>`.

## Input

First line: `N K`. Then `N` lines:

```text
N K
<id> <feature>... <label>
```

Every row has at least one feature; all rows in a file have the same number of features.

Constraints: `1 <= N <= 10^5`, `2 <= K <= 100`, `1 <= id <= 10^9`, ids are unique, features and labels are tokens of up to 16 characters `[a-z0-9]`.

## Output

Exactly `4 + L` lines where `L` is the number of distinct labels:

```text
MAJORITY <label>
TRAIN <n_train> EVAL <n_eval>
ACC <num>/<den>
LEAK <count>
CLASS <label> <train_count> <eval_count>   (L lines, sorted by label)
```

## Sample

Input:
```text
6 3
1 sunny hot no
2 sunny mild no
3 overcast hot yes
4 rainy mild yes
5 rainy cool yes
6 sunny mild yes
```

Output:
```text
MAJORITY no
TRAIN 4 EVAL 2
ACC 0/1
LEAK 1
CLASS no 2 0
CLASS yes 2 2
```

## Notes

- Use a hash map from label to counts; sorting only the distinct labels keeps this O(N log L).
- Reduce the accuracy fraction with a greatest-common-divisor routine; `2/4` is wrong, `1/2` is right.
- `LEAK 1` in the sample: row id 6 (`sunny mild`) is in eval while row id 2 (`sunny mild`, different label) is in train. In a real project you would de-duplicate before splitting, or group rows by entity.
- O(N) plus sorting the labels is expected.
