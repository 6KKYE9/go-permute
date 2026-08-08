# go-permute

零依赖的排列 / 组合命令行工具，基于 Go 泛型实现。

## 用法

```bash
go-permute perm A B C          # 全部排列
go-permute comb 2 A B C D      # 从 A B C D 里取 2 个的组合
```

- `perm`：全排列
- `comb <k> <元素...>`：取 k 个的组合

库函数 `Permutations` / `Combinations` 对任意类型切片都可用。
