# go-envsubst

改配置最烦的就是复制粘贴一堆环境变量。把模板写成 `连接 ${DB_HOST}:${DB_PORT}` 这种，再让这个工具把变量填进去，比手改稳多了，也不怕把密码写死在文件里。

```bash
echo '你好 ${NAME}，版本 $VER' | go-envsubst -env NAME=世界 -env VER=1.0
# 你好 世界，版本 1.0

echo '端口 ${PORT:-8080}' | go-envsubst          # 没设 PORT 就填 8080
go-envsubst -D .env < 模板.txt                   # 从 .env 批量载入变量
go-envsubst -o 结果.txt < 模板.txt               # 结果直接落盘
go-envsubst -list < 模板.txt                     # 只看看用到了哪些变量
```

## 用法

```bash
go-envsubst [选项] [文本或 -]
  -env KEY=VAL   预设变量，可多次，覆盖环境里的同名值
  -D 文件        从 .env 格式文件批量载入（KEY=VAL 每行一个，跳过 # 注释和空行）
  -o 文件        结果写到文件，不给就打到标准输出
  -missing 策略  变量缺失时怎么办：keep(原样保留) / empty(置空) / error(报错)
  -strict        等同 -missing=error，缺变量直接退出
  -list          只列出用到的变量名，不替换
```

没给文本就等管道；给了字符串参数就直接处理那段。

## 认哪些写法

- `${VAR}` 和 `$VAR`：短写法 `$VAR` 只吃到变量名边界为止，后面能直接接文字，比如 `$HOME/bin` 不会把 `bin` 算进变量名。
- `${VAR:-默认}`：没有**或为空**时用默认值。
- `${VAR-默认}`：只有**没设置**时才用，空值不算没设置。
- `${VAR:=默认}`：同 `:-`，但还会把默认值写回环境，后面再引用就直接是它了。
- `${VAR:+替身}`：有值（非空）时换成替身，没值就留空。
- `\$VAR`：反斜杠转义，美元符原样保留不替换。

## 几个踩过的地方

短写法 `$VAR` 曾经会一直吃到行尾，导致 `$FOObar` 把 `bar` 也算成变量名的一部分——现在严格卡在 `[A-Za-z0-9_]` 上。还有 `${NAME:-默认}` 这种，早期把 `:-` 当成了普通变量名，直接原样打印出来，现在按操作符拆开了。

## 当库用

`New(env, missing)` 拿到 `*Subst`，`Render(text)` 出结果，`CollectVars(text)` 扫出变量名。
