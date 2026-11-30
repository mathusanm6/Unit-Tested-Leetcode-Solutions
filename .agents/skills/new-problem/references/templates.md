# Templates and code adaptation

File templates for Step 4 of `SKILL.md`, plus the mechanical adaptation rules.

## `BUILD.bazel`

Single solution:
```python
load("//problems:defs.bzl", "leetcode_cc_problem", "leetcode_go_problem", "leetcode_py_problem")

leetcode_cc_problem()

leetcode_py_problem()

leetcode_go_problem()
```

Multiple solutions:
```python
load("//problems:defs.bzl", "leetcode_cc_problem", "leetcode_go_problem", "leetcode_py_problem")

variants = [
    "hash_map",
    "brute_force",
]

leetcode_cc_problem(variants = variants)

leetcode_py_problem(variants = variants)

leetcode_go_problem(variants = variants)
```
*(Omit `leetcode_go_problem` if no Go solution is provided. For tree problems using `TreeNode`, pass `extra_deps = ["//common/trees"]` to `leetcode_cc_problem`, `extra_deps = ["//common"]` to `leetcode_py_problem`, and `extra_deps = ["//common/trees:trees_go"]` to `leetcode_go_problem`).*

## `config.yml`

Single solution:
```yaml
problem:
  number: 88
  title: "Merge Sorted Array"
  leetcode_url: "https://leetcode.com/problems/merge-sorted-array/"
  difficulty: "easy"
  tags: ["Two Pointers"]

solutions:
  python: "problems/merge_sorted_array/merge_sorted_array.py"
  cpp: "problems/merge_sorted_array/merge_sorted_array.cc"
  go: "problems/merge_sorted_array/merge_sorted_array.go"

complexity:
  time: "O(m + n)"
  space: "O(1)"

notes: ""
readme_link: ""
```

Multiple solutions:
```yaml
problem:
  number: 1
  title: "Two Sum"
  leetcode_url: "https://leetcode.com/problems/two-sum/"
  difficulty: "easy"
  tags: ["Arrays & Hashing"]

solutions:
  - name: "Hash Map"
    python: "problems/two_sum/two_sum_hash_map.py"
    cpp: "problems/two_sum/two_sum_hash_map.cc"
    go: "problems/two_sum/two_sum_hash_map.go"
    time: "O(n)"
    space: "O(n)"
  - name: "Brute Force"
    python: "problems/two_sum/two_sum_brute_force.py"
    cpp: "problems/two_sum/two_sum_brute_force.cc"
    go: "problems/two_sum/two_sum_brute_force.go"
    time: "O(n^2)"
    space: "O(1)"

notes: ""
readme_link: ""
```

## `<snake>.py`

The project targets Python 3.14.8 (`.python-version`, `pyproject.toml`, CI); don't downgrade syntax.
A **free function** (never `class Solution`, no `self`), modern type hints (`list[int]`, `X | None`),
no `from typing import ...` for builtins.

```python
def merge(nums1: list[int], m: int, nums2: list[int], n: int) -> None:
    ...
```

## `<snake>_test.py`

Single solution:
```python
"""Test cases for the merge function."""

import pytest
from merge_sorted_array import merge
```

Multiple solutions:
```python
"""Test cases for the two_sum function."""

import importlib
import os

import pytest

_module_name = os.environ.get("LEETCODE_SOLUTION_MODULE", "two_sum_hash_map")
_solution_mod = importlib.import_module(_module_name)
twoSum = _solution_mod.twoSum
```


@pytest.mark.parametrize(
    "nums1, m, nums2, n, expected",
    [
        ([1, 2, 3, 0, 0, 0], 3, [2, 5, 6], 3, [1, 2, 2, 3, 5, 6]),  # Basic case
        ([], 0, [], 0, []),  # Empty arrays
    ],
    ids=[
        "basic_case",
        "both_empty",
    ],
)
def test_merge(nums1, m, nums2, n, expected):
    merge(nums1, m, nums2, n)
    assert nums1 == expected
```

## `<snake>.h`

```cpp
#pragma once

#include <vector>

void merge(std::vector<int>& nums1, int m, std::vector<int>& nums2, int n);
```

## `<snake>.cc`

```cpp
#include "merge_sorted_array.h"
#include <vector>

void merge(std::vector<int>& nums1, int m, std::vector<int>& nums2, int n) {
    ...
}
```

## `<snake>_test.cc`

GoogleTest value-parameterised tests with C++20 designated initialisers:

```cpp
#include "merge_sorted_array.h"

#include <gtest/gtest.h>
#include <string>
#include <vector>

struct MergeSortedArrayCase {
    std::string test_name;
    std::vector<int> nums1;
    int m;
    std::vector<int> nums2;
    int n;
    std::vector<int> expected;
};

using MergeSortedArrayTest = ::testing::TestWithParam<MergeSortedArrayCase>;

TEST_P(MergeSortedArrayTest, TestCases) {
    MergeSortedArrayCase testCase = GetParam();
    merge(testCase.nums1, testCase.m, testCase.nums2, testCase.n);
    EXPECT_EQ(testCase.nums1, testCase.expected);
}

INSTANTIATE_TEST_SUITE_P(
    MergeSortedArrayTestCases, MergeSortedArrayTest,
    ::testing::Values(
        MergeSortedArrayCase{.test_name = "BasicExample",
                             .nums1 = {1, 2, 3, 0, 0, 0},
                             .m = 3,
                             .nums2 = {2, 5, 6},
                             .n = 3,
                             .expected = {1, 2, 2, 3, 5, 6}}),
    [](const ::testing::TestParamInfo<MergeSortedArrayCase> &info) { return info.param.test_name; });
```

## Tree problems (`TreeNode`)

- Python solution: `from common import TreeNode`.
- Python test: add repo root to `sys.path`:
  ```python
  import sys
  from pathlib import Path

  root_dir = Path(__file__).parent.parent.parent
  sys.path.insert(0, str(root_dir))

  from <snake> import <fn>
  from common import TreeNode
  ```
- C++: `#include "../../common/trees/treenode.h"`.
- Go: `import "github.com/mathusanm6/LeetCode/common/trees"` and use `*trees.TreeNode`.

## `<snake>.go` & `<snake>_test.go` (when Go is provided)

- Package name is `<snake>` (e.g. `package two_sum`, `package merge_sorted_array`).
- Free function only (no `type Solution struct{}`).
- `<snake>_test.go` uses standard library `testing` with table-driven `t.Run` subtests matching the Python `ids` names (`snake_case`):
  ```go
  package merge_sorted_array

  import (
  	"reflect"
  	"testing"
  )

  func TestMerge(t *testing.T) {
  	tests := []struct {
  		name     string
  		nums1    []int
  		m        int
  		nums2    []int
  		n        int
  		expected []int
  	}{
  		{
  			name:     "basic_example",
  			nums1:    []int{1, 2, 3, 0, 0, 0},
  			m:        3,
  			nums2:    []int{2, 5, 6},
  			n:        3,
  			expected: []int{1, 2, 2, 3, 5, 6},
  		},
  	}

  	for _, tc := range tests {
  		t.Run(tc.name, func(t *testing.T) {
  			nums1 := append([]int(nil), tc.nums1...)
  			merge(nums1, tc.m, tc.nums2, tc.n)
  			if !reflect.DeepEqual(nums1, tc.expected) {
  				t.Errorf("got %v, want %v", nums1, tc.expected)
  			}
  		})
  	}
  }
  ```

## Adapting the code (mechanical changes only)

- **Always** remove `class Solution:` / `class Solution { public: ... };` and `self`, de-indent, and
  make it a free function. Helper methods become free functions (Python: nested or module-level; C++:
  anonymous namespace in `.cc`).
- Add missing `#include`s, move the signature to `.h`.
- Python: replace `typing.List[int]` by `list[int]`, `Optional[X]` by `X | None`.
- C++: use `std::size_t` for indexing where appropriate to avoid signed/unsigned comparison warnings under `-Wall -Wextra -Wpedantic`.
- Keep the LeetCode function name unchanged.
