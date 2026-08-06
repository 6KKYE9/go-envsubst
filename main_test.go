package main

import "testing"

func TestSubst(t *testing.T) {
	env := map[string]string{"NAME": "世界", "VER": "1.0"}
	got := subst("你好 ${NAME}，版本 $VER，缺的 $MISS", env)
	want := "你好 世界，版本 1.0，缺的 "
	if got != want {
		t.Fatalf("替换不符:\n 得到 %q\n 想要 %q", got, want)
	}
}
