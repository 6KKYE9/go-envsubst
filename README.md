# 

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

﻿把 ${VAR} 或 $VAR 替换成环境变量的值，没有的变量留空。也能用 ${VAR:-默认值} 指定缺失时填什么。

用法：
  echo 你好 ${NAME} | go-envsubst -e NAME=世界
  echo 你好 ${NAME:-陌生人} | go-envsubst
  echo 端口是 ${PORT:-8080} | go-envsubst
  go-envsubst -D .env < 模板.txt        # 从 .env 文件批量载入变量
  go-envsubst -o 结果.txt < 模板.txt     # 结果写到文件
  go-envsubst -strict < 模板.txt         # 有变量没设置也没默认值时报错

参数：
  -e KEY=VAL   预设变量（可多次），覆盖环境里的值
  -D 文件      从 .env 格式文件批量载入变量（KEY=VAL 每行一个，跳过 # 注释和空行）
  -o 文件      结果写到文件，不给就打到标准输出
  -strict      遇到没设置也没默认值的变量时当作错误

测试：
  go test
