package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

const usage = `go-semver - 语义化版本号工具

用法:
  go-semver parse <版本>              拆开看各段
  go-semver cmp <版本A> <版本B>       比大小
  go-semver bump <版本> <major|minor|patch>  升版本
  go-semver check <版本> <约束>       判断是否满足约束
  go-semver sort                      从标准输入读版本号，排好序输出

例子:
  go-semver parse v1.2.3-alpha.1+build5
  go-semver cmp 1.2.3 1.10.0
  go-semver bump 1.2.3 minor
  go-semver check 1.5.0 ">=1.2.0,<2.0.0"
  type versions.txt | go-semver sort
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "parse":
		err = runParse(os.Args[2:])
	case "cmp":
		err = runCmp(os.Args[2:])
	case "bump":
		err = runBump(os.Args[2:])
	case "check":
		err = runCheck(os.Args[2:])
	case "sort":
		err = runSort()
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "不认识的命令: %s\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "出错:", err)
		os.Exit(1)
	}
}

func runParse(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("需要一个版本号")
	}
	v, err := Parse(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("主版本  %d\n", v.Major)
	fmt.Printf("次版本  %d\n", v.Minor)
	fmt.Printf("修订号  %d\n", v.Patch)
	if v.Pre != "" {
		fmt.Printf("预发布  %s\n", v.Pre)
	}
	if v.Build != "" {
		fmt.Printf("构建号  %s\n", v.Build)
	}
	fmt.Printf("规范化  %s\n", v)
	return nil
}

func runCmp(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要两个版本号")
	}
	a, err := Parse(args[0])
	if err != nil {
		return err
	}
	b, err := Parse(args[1])
	if err != nil {
		return err
	}
	switch Compare(a, b) {
	case -1:
		fmt.Printf("%s < %s\n", a, b)
		os.Exit(1)
	case 1:
		fmt.Printf("%s > %s\n", a, b)
		os.Exit(2)
	default:
		fmt.Printf("%s == %s\n", a, b)
	}
	return nil
}

func runBump(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要版本号和升级类型")
	}
	v, err := Parse(args[0])
	if err != nil {
		return err
	}
	kind, err := ParseBumpKind(args[1])
	if err != nil {
		return err
	}
	fmt.Println(Bump(v, kind))
	return nil
}

func runCheck(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要版本号和约束")
	}
	v, err := Parse(args[0])
	if err != nil {
		return err
	}
	ok, err := Satisfies(v, args[1])
	if err != nil {
		return err
	}
	if ok {
		fmt.Printf("%s 满足 %s\n", v, args[1])
	} else {
		fmt.Printf("%s 不满足 %s\n", v, args[1])
		os.Exit(2)
	}
	return nil
}

func runSort() error {
	sc := bufio.NewScanner(os.Stdin)
	var vs []Version
	bad := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		v, err := Parse(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "跳过 %q: %v\n", line, err)
			bad++
			continue
		}
		vs = append(vs, v)
	}
	if err := sc.Err(); err != nil {
		return err
	}
	sort.Slice(vs, func(i, j int) bool { return Compare(vs[i], vs[j]) < 0 })
	for _, v := range vs {
		fmt.Println(v)
	}
	if bad > 0 {
		fmt.Fprintf(os.Stderr, "有 %d 行没解析出来\n", bad)
	}
	return nil
}
