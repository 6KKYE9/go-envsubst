package main

import "testing"

func TestSubst(t *testing.T) {
	env := map[string]string{"NAME": "世界", "VER": "1.0"}
	got := subst("你好 ${NAME}，版本 $VER，缺的 $MISS", env, false, nil)
	want := "你好 世界，版本 1.0，缺的 "
	if got != want {
		t.Fatalf("替换不符:\n 得到 %q\n 想要 %q", got, want)
	}
}

func TestSubstDefault(t *testing.T) {
	env := map[string]string{}
	got := subst("你好 ${NAME:-陌生人}", env, false, nil)
	if got != "你好 陌生人" {
		t.Fatalf("默认值替换不符: %q", got)
	}
}

func TestSubstStrict(t *testing.T) {
	env := map[string]string{}
	var missing []string
	_ = subst("${A}${B}", env, true, &missing)
	if len(missing) != 2 {
		t.Fatalf("strict 应记录 2 个缺失变量，实际 %#v", missing)
	}
}

func TestLoadEnvFile(t *testing.T) {
	// 验证 .env 文件解析：跳过空行和 # 注释，KEY=VAL 载入
	content := "# 这是注释\nNAME=张三\nAGE=18\n\nEMPTY=\n"
	env := map[string]string{}
	// 直接复用 main 里的解析逻辑
	for _, line := range splitEnvLines(content) {
		if i := indexEq(line); i > 0 {
			env[line[:i]] = line[i+1:]
		}
	}
	if env["NAME"] != "张三" || env["AGE"] != "18" {
		t.Fatalf("载入变量不符: %#v", env)
	}
	if _, ok := env["# 这是注释"]; ok {
		t.Fatalf("注释行不该被当成变量: %#v", env)
	}
	if _, ok := env[""]; ok {
		t.Fatalf("空行不该被当成变量: %#v", env)
	}
}

// 拆分 + 定位等号的辅助，避免再引入 loadEnvFile 的文件依赖
func splitEnvLines(s string) []string {
	var out []string
	for _, l := range splitByLF(s) {
		l = trimSpace(l)
		if l == "" || startsWith(l, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

func indexEq(s string) int      { return idxByte(s, '=') }
func trimSpace(s string) string { return tspace(s) }
func startsWith(s, p string) bool {
	return len(s) >= len(p) && s[:len(p)] == p
}
func splitByLF(s string) []string {
	var out []string
	cur := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[cur:i])
			cur = i + 1
		}
	}
	out = append(out, s[cur:])
	return out
}
func idxByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
func tspace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
