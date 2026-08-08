package main

import (
	"sort"
	"testing"
)

func mustParse(t *testing.T, s string) Version {
	t.Helper()
	v, err := Parse(s)
	if err != nil {
		t.Fatalf("解析 %q 失败: %v", s, err)
	}
	return v
}

func TestParseBasic(t *testing.T) {
	v := mustParse(t, "1.2.3")
	if v.Major != 1 || v.Minor != 2 || v.Patch != 3 {
		t.Errorf("解析错了: %+v", v)
	}
}

// v 前缀很常见，得容忍
func TestParseVPrefix(t *testing.T) {
	for _, s := range []string{"v1.2.3", "V1.2.3", " v1.2.3 "} {
		v := mustParse(t, s)
		if v.String() != "1.2.3" {
			t.Errorf("%q 该解析成 1.2.3，得到 %s", s, v)
		}
	}
}

// 只写一两段的也要能用，缺的补 0
func TestParseShort(t *testing.T) {
	if v := mustParse(t, "2"); v.String() != "2.0.0" {
		t.Errorf("得到 %s", v)
	}
	if v := mustParse(t, "2.5"); v.String() != "2.5.0" {
		t.Errorf("得到 %s", v)
	}
}

// build 里可能带 -，得先摘 build 再摘 pre，否则会拆错
func TestParsePreAndBuild(t *testing.T) {
	v := mustParse(t, "1.2.3-alpha.1+build-20260808")
	if v.Pre != "alpha.1" {
		t.Errorf("预发布错了: %q", v.Pre)
	}
	if v.Build != "build-20260808" {
		t.Errorf("构建号错了: %q", v.Build)
	}
}

func TestParseBad(t *testing.T) {
	for _, s := range []string{
		"", "abc", "1.2.3.4", "1..3", "1.2.x",
		"1.2.3-", "1.2.3+", "-1.2.3",
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q 该报错", s)
		}
	}
}

// 1.10.0 比 1.9.0 大，按字符串比会搞反
func TestCompareNumeric(t *testing.T) {
	a, b := mustParse(t, "1.9.0"), mustParse(t, "1.10.0")
	if Compare(a, b) != -1 {
		t.Error("1.9.0 该小于 1.10.0")
	}
	if Compare(b, a) != 1 {
		t.Error("反过来该大于")
	}
	if Compare(a, a) != 0 {
		t.Error("自己跟自己该相等")
	}
}

// 预发布版排在正式版前面
func TestComparePreLower(t *testing.T) {
	pre, rel := mustParse(t, "1.0.0-alpha"), mustParse(t, "1.0.0")
	if Compare(pre, rel) != -1 {
		t.Error("预发布版该小于正式版")
	}
}

func TestComparePreOrder(t *testing.T) {
	seq := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta",
		"1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0",
	}
	for i := 0; i+1 < len(seq); i++ {
		a, b := mustParse(t, seq[i]), mustParse(t, seq[i+1])
		if Compare(a, b) != -1 {
			t.Errorf("%s 该小于 %s", seq[i], seq[i+1])
		}
	}
}

// beta.11 比 beta.2 大，纯数字段要按数值比不能按字典序
func TestComparePreNumericSegment(t *testing.T) {
	a, b := mustParse(t, "1.0.0-beta.2"), mustParse(t, "1.0.0-beta.11")
	if Compare(a, b) != -1 {
		t.Error("beta.2 该小于 beta.11")
	}
}

// build 元数据不参与比大小
func TestCompareIgnoresBuild(t *testing.T) {
	a, b := mustParse(t, "1.2.3+aaa"), mustParse(t, "1.2.3+zzz")
	if Compare(a, b) != 0 {
		t.Error("构建号不该影响大小")
	}
}

// 升位的时候低位要归零
func TestBumpResetsLower(t *testing.T) {
	v := mustParse(t, "1.2.3")
	if got := Bump(v, BumpMajor).String(); got != "2.0.0" {
		t.Errorf("升主版本该是 2.0.0，得到 %s", got)
	}
	if got := Bump(v, BumpMinor).String(); got != "1.3.0" {
		t.Errorf("升次版本该是 1.3.0，得到 %s", got)
	}
	if got := Bump(v, BumpPatch).String(); got != "1.2.4" {
		t.Errorf("升修订号该是 1.2.4，得到 %s", got)
	}
}

// 升位要把预发布和构建号丢掉，不然会变成 2.0.0-alpha 这种怪东西
func TestBumpDropsPre(t *testing.T) {
	v := mustParse(t, "1.2.3-alpha.1+build1")
	got := Bump(v, BumpMajor)
	if got.Pre != "" || got.Build != "" {
		t.Errorf("升位后该清掉预发布和构建号: %s", got)
	}
}

// 预发布版升 patch 就是转正，不该再 +1
func TestBumpPatchOnPre(t *testing.T) {
	v := mustParse(t, "1.2.3-rc.1")
	if got := Bump(v, BumpPatch).String(); got != "1.2.3" {
		t.Errorf("rc 升 patch 该转正成 1.2.3，得到 %s", got)
	}
}

func TestParseBumpKind(t *testing.T) {
	for _, s := range []string{"major", "MAJOR", " Major "} {
		if k, err := ParseBumpKind(s); err != nil || k != BumpMajor {
			t.Errorf("%q 该识别成 major", s)
		}
	}
	if _, err := ParseBumpKind("huge"); err == nil {
		t.Error("乱写的类型该报错")
	}
}

func TestSatisfiesOps(t *testing.T) {
	v := mustParse(t, "1.5.0")
	cases := []struct {
		c    string
		want bool
	}{
		{">=1.2.0", true},
		{">1.5.0", false},
		{"<=1.5.0", true},
		{"<1.0.0", false},
		{"=1.5.0", true},
		{"1.5.0", true},
		{"!=1.5.0", false},
		{"^1.0.0", true},
		{"^2.0.0", false},
		{"~1.5.0", true},
		{"~1.4.0", false},
	}
	for _, c := range cases {
		got, err := Satisfies(v, c.c)
		if err != nil {
			t.Errorf("%s 报错: %v", c.c, err)
			continue
		}
		if got != c.want {
			t.Errorf("1.5.0 %s 该是 %v，得到 %v", c.c, c.want, got)
		}
	}
}

// 多个约束要全部满足
func TestSatisfiesMulti(t *testing.T) {
	v := mustParse(t, "1.5.0")
	if ok, _ := Satisfies(v, ">=1.2.0,<2.0.0"); !ok {
		t.Error("该满足这个区间")
	}
	if ok, _ := Satisfies(v, ">=1.2.0,<1.4.0"); ok {
		t.Error("不该满足，上界卡住了")
	}
	if ok, _ := Satisfies(v, ">=1.2.0 <2.0.0"); !ok {
		t.Error("空格分隔也该支持")
	}
}

// ^ 不能允许跨主版本
func TestCaretStaysInMajor(t *testing.T) {
	if ok, _ := Satisfies(mustParse(t, "2.0.0"), "^1.5.0"); ok {
		t.Error("^1.5.0 不该匹配 2.0.0")
	}
	if ok, _ := Satisfies(mustParse(t, "1.4.0"), "^1.5.0"); ok {
		t.Error("^ 是往上兼容，比基准低的不该匹配")
	}
}

func TestSatisfiesBad(t *testing.T) {
	v := mustParse(t, "1.0.0")
	if _, err := Satisfies(v, ""); err == nil {
		t.Error("空约束该报错")
	}
	if _, err := Satisfies(v, ">=abc"); err == nil {
		t.Error("约束里版本号非法该报错")
	}
}

func TestSortOrder(t *testing.T) {
	in := []string{"1.10.0", "1.2.0", "1.0.0-rc.1", "1.0.0", "2.0.0", "1.9.9"}
	var vs []Version
	for _, s := range in {
		vs = append(vs, mustParse(t, s))
	}
	sort.Slice(vs, func(i, j int) bool { return Compare(vs[i], vs[j]) < 0 })

	want := []string{"1.0.0-rc.1", "1.0.0", "1.2.0", "1.9.9", "1.10.0", "2.0.0"}
	for i := range want {
		if vs[i].String() != want[i] {
			t.Errorf("第 %d 位该是 %s，得到 %s", i, want[i], vs[i])
		}
	}
}
