package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// envFlag 支持同一个 -env 多次写。
type envFlag struct{ pairs []string }

func (e *envFlag) String() string     { return strings.Join(e.pairs, ",") }
func (e *envFlag) Set(v string) error { e.pairs = append(e.pairs, v); return nil }

func main() {
	var envPairs envFlag
	missing := flag.String("missing", "keep", "变量缺失时策略: keep(原样) / empty(置空) / error(报错)")
	listVars := flag.Bool("list", false, "只列出文本里用到的变量名，不做替换")
	dotEnv := flag.String("D", "", "从 .env 格式文件批量载入变量，KEY=VAL 每行一个")
	outFile := flag.String("o", "", "结果写到文件，不给就打到标准输出")
	strict := flag.Bool("strict", false, "遇到没设置也没默认值的变量就报错（等同 -missing=error）")
	flag.Var(&envPairs, "env", "额外注入的环境变量，格式 KEY=VAL，可多次")
	flag.Parse()

	env := currentEnv()
	if *dotEnv != "" {
		loadDotEnv(*dotEnv, env)
	}
	for _, p := range envPairs.pairs {
		k, v, err := parseEnvPair(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		env[k] = v
	}

	var strategy Missing
	switch *missing {
	case "keep":
		strategy = Keep
	case "empty":
		strategy = Empty
	case "error":
		strategy = Error
	default:
		fmt.Fprintf(os.Stderr, "unknown -missing value: %s\n", *missing)
		os.Exit(2)
	}
	if *strict {
		strategy = Error
	}

	// 文本来源：管道、文件名、或者直接跟在参数里的字符串。
	var text string
	if *listVars || flag.NArg() > 0 {
		if flag.NArg() > 0 {
			text = flag.Arg(0)
		} else {
			text = readStdin()
		}
	} else {
		text = readStdin()
	}

	if *listVars {
		for _, v := range CollectVars(text) {
			fmt.Println(v)
		}
		return
	}

	s := New(env, strategy)
	out, err := s.Render(text)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *outFile != "" {
		if err := os.WriteFile(*outFile, []byte(out), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Print(out)
}

// loadDotEnv 读 .env 格式文件：跳过空行和 # 注释，KEY=VAL 载入 map。
func loadDotEnv(path string, env map[string]string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || k == "" {
			continue
		}
		env[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
}

func readStdin() string {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var b []byte
	for sc.Scan() {
		b = append(b, sc.Bytes()...)
		b = append(b, '\n')
	}
	return string(b)
}
