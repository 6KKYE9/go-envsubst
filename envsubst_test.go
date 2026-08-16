package main

import (
	"reflect"
	"testing"
)

func mk(env map[string]string) *Subst {
	return New(env, Keep)
}

func TestBasic(t *testing.T) {
	s := mk(map[string]string{"NAME": "world"})
	got, _ := s.Render("hello $NAME")
	if got != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestBrace(t *testing.T) {
	s := mk(map[string]string{"A": "x", "B": "y"})
	got, _ := s.Render("${A}-${B}")
	if got != "x-y" {
		t.Errorf("got %q", got)
	}
}

func TestDefaultColonDash(t *testing.T) {
	// 缺失用默认值
	s := mk(map[string]string{})
	got, _ := s.Render("${NAME:-anon}")
	if got != "anon" {
		t.Errorf("missing: got %q", got)
	}
	// 空值也用默认值
	s2 := mk(map[string]string{"NAME": ""})
	got, _ = s2.Render("${NAME:-anon}")
	if got != "anon" {
		t.Errorf("empty: got %q", got)
	}
	// 有值不覆盖
	s3 := mk(map[string]string{"NAME": "bob"})
	got, _ = s3.Render("${NAME:-anon}")
	if got != "bob" {
		t.Errorf("set: got %q", got)
	}
}

func TestDefaultDash(t *testing.T) {
	// - 只在缺失时用，空值保留空
	s := mk(map[string]string{"NAME": ""})
	got, _ := s.Render("${NAME-anon}")
	if got != "" {
		t.Errorf("empty should stay empty: got %q", got)
	}
}

func TestAssign(t *testing.T) {
	s := mk(map[string]string{})
	got, _ := s.Render("${NAME:=def}")
	if got != "def" {
		t.Errorf("got %q", got)
	}
	if s.env["NAME"] != "def" {
		t.Errorf(":= should write back, env now %q", s.env["NAME"])
	}
}

func TestPlus(t *testing.T) {
	s := mk(map[string]string{"NAME": "bob"})
	got, _ := s.Render("${NAME:+yes}")
	if got != "yes" {
		t.Errorf("set: got %q", got)
	}
	s2 := mk(map[string]string{})
	got, _ = s2.Render("${NAME:+yes}")
	if got != "" {
		t.Errorf("unset: got %q", got)
	}
}

func TestEscape(t *testing.T) {
	s := mk(map[string]string{"A": "x"})
	got, _ := s.Render(`\$A and $A`)
	if got != "$A and x" {
		t.Errorf("got %q", got)
	}
}

func TestMissingStrategies(t *testing.T) {
	// keep 原样
	s := New(map[string]string{}, Keep)
	got, _ := s.Render("${X}")
	if got != "${X}" {
		t.Errorf("keep: got %q", got)
	}
	// empty 置空
	s = New(map[string]string{}, Empty)
	got, _ = s.Render("${X}")
	if got != "" {
		t.Errorf("empty: got %q", got)
	}
	// error 报错
	s = New(map[string]string{}, Error)
	_, err := s.Render("${X}")
	if err == nil {
		t.Errorf("error: expected err")
	}
}

func TestShortVsLong(t *testing.T) {
	s := mk(map[string]string{"FOO": "1", "FOOBAR": "2"})
	got, _ := s.Render("$FOO $FOOBAR")
	if got != "1 2" {
		t.Errorf("short should stop at word boundary: got %q", got)
	}
}

func TestCollectVars(t *testing.T) {
	got := CollectVars("${A} $B ${A:-x}")
	want := []string{"A", "B"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
