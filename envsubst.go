package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// 支持的几种写法：
//
//	${VAR}       取环境变量，没有就留空（或按 missing 策略处理）
//	$VAR         同上，但只认到非变量字符为止
//	${VAR:-def}  没有或为空时用 def
//	${VAR-def}   没有时才用 def（空值不算没有）
//	${VAR:=def}  没有或为空时写入环境并取 def
//	${VAR:+alt}  有且非空时取 alt，否则留空
//
// 转义：\$ 原样保留美元符号，不替换。
var longRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-|:-|=|:=|\+:|:\+|-|\+)?([^}]*)\}`)
var shortRe = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)

// Missing 决定变量不存在时的行为。
type Missing int

const (
	Keep  Missing = iota // 原样保留 ${VAR}
	Empty                // 替换成空串
	Error                // 直接报错
)

type Subst struct {
	env     map[string]string
	missing Missing
}

func New(env map[string]string, missing Missing) *Subst {
	return &Subst{env: env, missing: missing}
}

// Render 对整段文本做替换。
func (s *Subst) Render(text string) (string, error) {
	var sb strings.Builder
	pos := 0
	for pos < len(text) {
		// 先找 \$ 转义。
		if text[pos] == '\\' && pos+1 < len(text) && text[pos+1] == '$' {
			sb.WriteByte('$')
			pos += 2
			continue
		}
		loc := longRe.FindStringSubmatchIndex(text[pos:])
		if loc != nil && loc[0] == 0 {
			replaced, err := s.replaceLong(text[pos : pos+loc[1]])
			if err != nil {
				return "", err
			}
			sb.WriteString(replaced)
			pos += loc[1]
			continue
		}
		// 没有长写法，看短写法 $VAR。
		sm := shortRe.FindStringSubmatch(text[pos:])
		if sm != nil && strings.Index(text[pos:], sm[0]) == 0 {
			val, err := s.lookup(sm[1], "", false, false)
			if err != nil {
				return "", err
			}
			sb.WriteString(val)
			pos += len(sm[0])
			continue
		}
		sb.WriteByte(text[pos])
		pos++
	}
	return sb.String(), nil
}

// replaceLong 处理一段 ${...} 匹配。参数从正则的 submatch 位置里抠。
func (s *Subst) replaceLong(seg string) (string, error) {
	m := longRe.FindStringSubmatch(seg)
	name := m[1]
	op := m[2]
	arg := m[3]
	switch op {
	case ":-":
		return s.lookup(name, arg, true, true)
	case "-":
		return s.lookup(name, arg, true, false)
	case ":=":
		v, err := s.lookup(name, arg, true, true)
		if err != nil {
			return "", err
		}
		if _, ok := s.env[name]; !ok || s.env[name] == "" {
			s.env[name] = arg
		}
		return v, nil
	case "+":
		return s.lookupAlt(name, arg, false), nil
	case ":+":
		return s.lookupAlt(name, arg, true), nil
	default: // 无操作符
		v, err := s.lookup(name, "", false, false)
		if err != nil {
			return "", err
		}
		return v, nil
	}
}

// lookup 常规取值。defWhenMissing 表示变量缺失时用 def；
// defWhenEmpty 表示变量为空时也用 def（即 :- 和 := 的语义）。
func (s *Subst) lookup(name, def string, defWhenMissing, defWhenEmpty bool) (string, error) {
	val, ok := s.env[name]
	if !ok {
		if defWhenMissing {
			return def, nil
		}
		return s.onMissing(name)
	}
	if val == "" && defWhenEmpty {
		return def, nil
	}
	return val, nil
}

// lookupAlt 处理 ${VAR:+alt}：有值返回 alt，否则空。
func (s *Subst) lookupAlt(name, alt string, needNonEmpty bool) string {
	val, ok := s.env[name]
	if !ok {
		return ""
	}
	if needNonEmpty && val == "" {
		return ""
	}
	return alt
}

func (s *Subst) onMissing(name string) (string, error) {
	switch s.missing {
	case Keep:
		return "${" + name + "}", nil
	case Empty:
		return "", nil
	case Error:
		return "", fmt.Errorf("缺少环境变量: %s", name)
	}
	return "", nil
}

// CollectVars 扫描文本里出现过的变量名，方便先检查一下哪些会被用到。
func CollectVars(text string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, m := range longRe.FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	for _, m := range shortRe.FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	return out
}

// 把 "KEY=VAL" 拆成 map，给 --env 用。
func parseEnvPair(pair string) (string, string, error) {
	i := strings.Index(pair, "=")
	if i < 0 {
		return "", "", fmt.Errorf("env 参数要写成 KEY=VAL: %q", pair)
	}
	return pair[:i], pair[i+1:], nil
}

// currentEnv 把系统环境读成 map，方便默认就用真实环境。
func currentEnv() map[string]string {
	m := map[string]string{}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return m
}
