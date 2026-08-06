package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// 把 ${VAR} 或 $VAR 替换成环境变量的值，没有就留空
func subst(text string, env map[string]string) string {
	re := regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}|\$([A-Za-z_][A-Za-z0-9_]*)`)
	return re.ReplaceAllStringFunc(text, func(m string) string {
		var name string
		if strings.HasPrefix(m, "${") {
			name = m[2 : len(m)-1]
		} else {
			name = m[1:]
		}
		if v, ok := env[name]; ok {
			return v
		}
		return ""
	})
}

func main() {
	flag.Parse()
	env := map[string]string{}
	// 允许 -e KEY=VAL 预设变量，覆盖环境
	defs := flag.Args()
	for _, d := range defs {
		if i := strings.Index(d, "="); i > 0 {
			env[d[:i]] = d[i+1:]
		}
	}
	// 环境里的变量也能用，预设的优先
	for _, kv := range os.Environ() {
		if i := strings.Index(kv, "="); i > 0 {
			k := kv[:i]
			if _, ok := env[k]; !ok {
				env[k] = kv[i+1:]
			}
		}
	}

	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		fmt.Println(subst(sc.Text(), env))
	}
}
