package main

import "testing"

func TestPermutations(t *testing.T) {
	got := Permutations([]int{1, 2, 3})
	if len(got) != 6 {
		t.Fatalf("3 个元素该有 6 个排列，得到 %d", len(got))
	}
	want := [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}}
	for i := range want {
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Errorf("排列 %d 不对: %v", i, got[i])
			}
		}
	}
	if len(Permutations([]int{})) != 1 {
		t.Error("空集该有 1 个排列（空排列）")
	}
}

func TestCombinations(t *testing.T) {
	got := Combinations([]int{1, 2, 3, 4}, 2)
	if len(got) != 6 {
		t.Fatalf("C(4,2) 该有 6 个，得到 %d", len(got))
	}
	// 取 0 个和取满都该有 1 个
	if len(Combinations([]int{1, 2, 3}, 0)) != 1 {
		t.Error("取 0 个该有 1 个")
	}
	if len(Combinations([]int{1, 2, 3}, 3)) != 1 {
		t.Error("取满该有 1 个")
	}
	if len(Combinations([]int{1, 2}, 5)) != 0 {
		t.Error("k 超范围该返回空")
	}
}
