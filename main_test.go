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
