package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Version struct {
	Major, Minor, Patch int
	Pre                 string // 预发布标识，比如 alpha.1
	Build               string // 构建元数据，比较大小时忽略
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

func Parse(s string) (Version, error) {
	var v Version
	s = strings.TrimSpace(s)
	if s == "" {
		return v, fmt.Errorf("版本号是空的")
	}
	// v1.2.3 这种前缀很常见，容忍掉
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")

	// 先摘 build，因为 + 后面的内容里可能带 -
	if i := strings.IndexByte(s, '+'); i >= 0 {
		v.Build = s[i+1:]
		s = s[:i]
		if v.Build == "" {
			return v, fmt.Errorf("+ 后面的构建标识是空的")
		}
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		v.Pre = s[i+1:]
		s = s[:i]
		if v.Pre == "" {
			return v, fmt.Errorf("- 后面的预发布标识是空的")
		}
	}

	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return v, fmt.Errorf("版本号最多三段: %s", s)
	}
	nums := make([]int, 3)
	for i, p := range parts {
		if p == "" {
			return v, fmt.Errorf("版本号有空段: %s", s)
		}
		// 显式挡掉负号，Atoi 是认 -1 的
		if strings.ContainsAny(p, "-+ ") {
			return v, fmt.Errorf("版本号段里有非法字符: %s", p)
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, fmt.Errorf("版本号段不是数字: %s", p)
		}
		nums[i] = n
	}
	v.Major, v.Minor, v.Patch = nums[0], nums[1], nums[2]
	return v, nil
}

// a 比 b 小返回 -1，相等 0，大 1
func Compare(a, b Version) int {
	for _, p := range [][2]int{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	// 主版本号一样时，有预发布的排在正式版前面
	switch {
	case a.Pre == "" && b.Pre == "":
		return 0
	case a.Pre == "":
		return 1
	case b.Pre == "":
		return -1
	}
	return comparePre(a.Pre, b.Pre)
}

// 预发布标识按点分段比，纯数字段按数值比，混了字母就按字典序
func comparePre(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		an, aNum := strconv.Atoi(as[i])
		bn, bNum := strconv.Atoi(bs[i])
		switch {
		case aNum == nil && bNum == nil:
			if an != bn {
				if an < bn {
					return -1
				}
				return 1
			}
		case aNum == nil: // 纯数字的比带字母的小
			return -1
		case bNum == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	// 前面都一样，段多的那个更大
	switch {
	case len(as) < len(bs):
		return -1
	case len(as) > len(bs):
		return 1
	}
	return 0
}

type BumpKind int

const (
	BumpMajor BumpKind = iota
	BumpMinor
	BumpPatch
)

// 升版本号。低位要归零，这是最容易写错的地方
func Bump(v Version, kind BumpKind) Version {
	out := Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch}
	switch kind {
	case BumpMajor:
		out.Major++
		out.Minor, out.Patch = 0, 0
	case BumpMinor:
		out.Minor++
		out.Patch = 0
	case BumpPatch:
		// 预发布版升 patch 时其实是"转正"，不该再往上加
		if v.Pre != "" {
			return out
		}
		out.Patch++
	}
	return out
}

func ParseBumpKind(s string) (BumpKind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "major", "大":
		return BumpMajor, nil
	case "minor", "中":
		return BumpMinor, nil
	case "patch", "小":
		return BumpPatch, nil
	}
	return 0, fmt.Errorf("只能是 major / minor / patch，给的是 %s", s)
}

// 检查版本是否满足约束，支持 >= > <= < = 和 ^ ~
func Satisfies(v Version, constraint string) (bool, error) {
	c := strings.TrimSpace(constraint)
	if c == "" {
		return false, fmt.Errorf("约束是空的")
	}

	// 多个约束用逗号或空格分开，全部满足才算通过
	if strings.ContainsAny(c, ", ") {
		for _, one := range strings.FieldsFunc(c, func(r rune) bool { return r == ',' || r == ' ' }) {
			ok, err := Satisfies(v, one)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}

	op := "="
	for _, p := range []string{">=", "<=", "!=", "^", "~", ">", "<", "="} {
		if strings.HasPrefix(c, p) {
			op = p
			c = strings.TrimSpace(c[len(p):])
			break
		}
	}

	base, err := Parse(c)
	if err != nil {
		return false, err
	}
	cmp := Compare(v, base)

	switch op {
	case ">=":
		return cmp >= 0, nil
	case "<=":
		return cmp <= 0, nil
	case ">":
		return cmp > 0, nil
	case "<":
		return cmp < 0, nil
	case "!=":
		return cmp != 0, nil
	case "=":
		return cmp == 0, nil
	case "^":
		// 主版本号不变的范围内允许升级
		if cmp < 0 {
			return false, nil
		}
		return v.Major == base.Major, nil
	case "~":
		// 只允许 patch 升
		if cmp < 0 {
			return false, nil
		}
		return v.Major == base.Major && v.Minor == base.Minor, nil
	}
	return false, fmt.Errorf("不认识的比较符: %s", op)
}
