package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// 把 ${VAR} / $VAR 替换成环境变量的值
// 支持 ${VAR:-默认值} 写法：变量没设就填默认值
// strict 为 true 时遇到没设也没默认值的变量就记一笔缺失
func subst(text string, env map[string]string, strict bool, missing *[]string) string {
	re := regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}|\$([A-Za-z_][A-Za-z0-9_]*)`)
	return re.ReplaceAllStringFunc(text, func(m string) string {
		var name, def string
		hasDef := false
		if strings.HasPrefix(m, "${") {
			inner := m[2 : len(m)-1]
			if i := strings.Index(inner, ":-"); i >= 0 {
				name = inner[:i]
				def = inner[i+2:]
				hasDef = true
			} else {
				name = inner
			}
		} else {
			name = m[1:]
		}
		if v, ok := env[name]; ok {
			return v
		}
		if hasDef {
			return def
		}
		if strict && missing != nil {
			*missing = append(*missing, name)
		}
		return ""
	})
}

func main() {
	outPath := flag.String("o", "", "结果写到这个文件，不给就打到标准输出")
	strict := flag.Bool("strict", false, "遇到没设置也没默认值的变量时当作错误")
	envFile := flag.String("D", "", "从一个 .env 格式文件批量载入变量（KEY=VAL 每行一个），可被 -e 覆盖")
	flag.Parse()

	env := map[string]string{}
	// 先载入 .env 文件（如果给了）
	if *envFile != "" {
		loadEnvFile(*envFile, env)
	}
	// 允许 -e KEY=VAL 预设变量（位置参数形式），覆盖环境和文件
	for _, d := range flag.Args() {
		if i := strings.Index(d, "="); i > 0 {
			env[d[:i]] = d[i+1:]
		}
	}
	// 环境里的变量也能用，文件/预设的优先
	for _, kv := range os.Environ() {
		if i := strings.Index(kv, "="); i > 0 {
			k := kv[:i]
			if _, ok := env[k]; !ok {
				env[k] = kv[i+1:]
			}
		}
	}

	var missing []string
	var b strings.Builder
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		b.WriteString(subst(sc.Text(), env, *strict, &missing))
		b.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读输入出错: %v\n", err)
		os.Exit(1)
	}
	result := b.String()

	if *strict && len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "以下变量没设置也没给默认值: %v\n", missing)
		os.Exit(1)
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(result), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写入 %s\n", *outPath)
		return
	}
	fmt.Print(result)
}

// loadEnvFile 从 .env 格式文件读变量，跳过空行和 # 注释
func loadEnvFile(path string, env map[string]string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读 .env 失败: %v\n", err)
		os.Exit(1)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			env[line[:i]] = line[i+1:]
		}
	}
}
