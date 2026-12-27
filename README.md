# go-permute

算法题里全排列、组合天天考，日常想列一下几种排法，又懒得现写。

## 用法

```bash
go-permute perm A B C          # 全部排列
go-permute comb 2 A B C D      # 从 A B C D 里取 2 个的组合
```

- `perm`：全排列
- `comb <k> <元素...>`：取 k 个的组合

库函数 `Permutations` / `Combinations` 对任意类型切片都可用。
