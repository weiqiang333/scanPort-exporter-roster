# 常见问题

## 目录

- [config.yml 还是 config.yaml？](#configyml-还是-configyaml)
- [同步后注释和字段顺序会变吗？](#同步后注释和字段顺序会变吗)
- [手工添加的节点会被删掉吗？](#手工添加的节点会被删掉吗)
- [Confluence 认证怎么配？](#confluence-认证怎么配)
- [文档里有多张表格怎么办？](#文档里有多张表格怎么办)
- [端口格式支持哪些写法？](#端口格式支持哪些写法)
- [Windows 控制台输出中文乱码？](#windows-控制台输出中文乱码)
- [go build 拉不下依赖？](#go-build-拉不下依赖)
- [为什么不做常驻进程？](#为什么不做常驻进程)

## config.yml 还是 config.yaml？

都支持。scanroster 不关心文件名，`target.config_file` 指到哪个文件就维护哪个。上游 scanPort-exporter 发行包默认是 `config/config.yaml`，按实际路径配置即可。

## 同步后注释和字段顺序会变吗？

注释与无关键（`timeout_ms`、`process`、`prometheus` 等）原样保留，键顺序不变。但重新编码会统一缩进为 2 空格，段间空行与行尾对齐可能变化，YAML 语义完全不变。介意的话用 `-dry-run` 先预览。

## 手工添加的节点会被删掉吗？

默认不会。`merge` 策略只更新/新增来源里出现的节点；只有显式开启 `prune: true` 或 `-prune` 才会删除来源中不存在的节点。`replace` 策略则以来源为唯一事实，整段重建。没有 `node_ip` 的条目任何情况下都保留。

## Confluence 认证怎么配？

- Cloud：`username` 填邮箱，`token` 填 API token
- Server/Data Center PAT：`username` 留空，只填 `token`
- 推荐用 `token_env: CONFLUENCE_TOKEN` 从环境变量注入，避免明文写进配置文件

详见 [来源详解](sources.md#confluencewiki-页面)。

## 文档里有多张表格怎么办？

选用第一张表头能匹配 `columns.node_ip` 的表格，其余忽略。列名匹配大小写不敏感，支持别名列表（如 `["IP地址", "IP"]`），所以不同文档的列名差异用别名即可覆盖，无需改文档。

## 只想保留某些账号/资源类型的行怎么办？

用 `row_filter`：`column` 填正则定位列（如 `"账号.*"`），`contains_any` 填关键词列表（如 `["阿里云", "ECS /", "AWS "]`），单元格包含任一关键词的行才保留（或关系）。用途列名称太长时可用 `hostname.take: last_word`（或 `first_word`）按空格取末/首段。两者都是表格类来源的可选配置，见 [配置参考](configuration.md#row_filter-与-hostname行过滤与主机名清洗)。

## 端口格式支持哪些写法？

与上游一致：单端口 `80`、列表 `80,443`、区间 `50001-50010`、混合 `80,443,50001-50010`。scanroster 只透传字符串不做展开；API 来源的数组值（`[9200, 9300]`）会自动拼成 `"9200,9300"`。

## Windows 控制台输出中文乱码？

文件本身是 UTF-8，乱码只是控制台代码页问题。执行 `chcp 65001` 或在 Windows Terminal 中运行即可正常显示。

## go build 拉不下依赖？

默认代理 `proxy.golang.org` 在部分网络不可达，改用国内镜像：

```sh
GOPROXY=https://goproxy.cn,direct go build -o scanroster .
```

另外注意 confluence SDK 的模块路径是小写 `github.com/virtomize/confluence-go-api`（仓库名首字母大写，但 go.mod 声明为小写）。

## 为什么不做常驻进程？

单次执行 + 系统调度器（cron/计划任务）是最简单可靠的形态：无状态、失败即退出、日志归调度器管。需要周期同步时见 [快速上手](getting-started.md#定时调度)。