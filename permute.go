package main

// Permutations 返回所有全排列，元素顺序保持输入相对顺序
func Permutations[T any](items []T) [][]T {
	res := [][]T{}
	n := len(items)
	used := make([]bool, n)
	cur := make([]T, 0, n)
	var rec func()
	rec = func() {
		if len(cur) == n {
			cp := make([]T, n)
			copy(cp, cur)
			res = append(res, cp)
			return
		}
		for i := 0; i < n; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			cur = append(cur, items[i])
			rec()
			cur = cur[:len(cur)-1]
			used[i] = false
		}
	}
	rec()
	return res
}

// Combinations 返回从 items 里取 k 个的所有组合（不考虑顺序）
func Combinations[T any](items []T, k int) [][]T {
	res := [][]T{}
	n := len(items)
	if k < 0 || k > n {
		return res
	}
	idx := make([]int, k)
	var rec func(int, int)
	rec = func(start, depth int) {
		if depth == k {
			cp := make([]T, k)
			for j, i := range idx {
				cp[j] = items[i]
			}
			res = append(res, cp)
			return
		}
		// 剩下的位置够填满 k-depth 个才继续
		for i := start; i <= n-(k-depth); i++ {
			idx[depth] = i
			rec(i+1, depth+1)
		}
	}
	rec(0, 0)
	return res
}
