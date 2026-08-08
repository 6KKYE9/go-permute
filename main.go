package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "用法: permute <perm|comb> <元素...>  [k]")
		os.Exit(2)
	}
	mode := os.Args[1]
	elems := os.Args[2:]
	if mode == "comb" {
		if len(elems) < 2 {
			fmt.Fprintln(os.Stderr, "组合需要: permute comb <k> <元素...>")
			os.Exit(2)
		}
		k, err := strconv.Atoi(elems[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "k 必须是整数")
			os.Exit(1)
		}
		for _, c := range Combinations(elems[1:], k) {
			fmt.Println(strings.Join(c, " "))
		}
		return
	}
	if mode == "perm" {
		for _, p := range Permutations(elems) {
			fmt.Println(strings.Join(p, " "))
		}
		return
	}
	fmt.Fprintln(os.Stderr, "只支持 perm / comb")
	os.Exit(2)
}
