# 配置参考

`scanroster.yml` 全量字段说明。可运行示例见 [examples/scanroster.yml](../examples/scanroster.yml)。

## 目录

- [顶层结构](#顶层结构)
- [target](#target)
- [strategy 与 prune](#strategy-与-prune)
- [defaults](#defaults)
- [sources 通用字段](#sources-通用字段)
- [columns：表格列名匹配](#columns表格列名匹配)
- [row_filter 与 hostname：行过滤与主机名清洗](#row_filter-与-hostname行过滤与主机名清洗)
- [fields 与 items_path：API 字段路径](#fields-与-items_pathapi-字段路径)
- [认证相关字段](#认证相关字段)
- [命令行覆盖](#命令行覆盖)

## 顶层结构

```yaml
target: { ... }
strategy: merge
prune: false
defaults: { ... }
sources: [ ... ]
```

| 字段 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `target` | map | 见下 | 目标配置文件与热加载地址 |
| `strategy` | string | `merge` | 写入策略：`merge` 或 `replace` |
| `prune` | bool | `false` | merge 模式下删除来源中不存在的节点 |
| `defaults` | map | 空 | 节点字段缺省值 |
| `sources` | list | 必填 | 至少一个来源 |

## target

| 字段 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `config_file` | string | `config.yml` | scanPort-exporter 配置文件路径，相对路径按进程工作目录解析 |
| `reload_url` | string | 空 | 写入且有变更后 GET 该地址（如 `http://127.0.0.1:9106/reload`） |

目标文件不存在时会创建；scanroster 只维护 `scan_address_port` 段，其余键与注释原样保留。

## strategy 与 prune

- `merge`：以 `node_ip` 为键。来源里有的更新/新增，来源里没有的默认保留；`prune: true`（或 `-prune`）时删除。没有 `node_ip` 的手工条目始终保留。
- `replace`：`scan_address_port` 整段按来源数据重建，顺序与来源一致。`prune` 对 replace 无意义。

同一 `node_ip` 在多个来源/多行中重复出现时，**后出现的覆盖先出现的**。

## defaults

| 字段 | 说明 |
| --- | --- |
| `ports` | 行内端口列为空或不存在时使用的默认端口串，如 `"80,443"` |

`hostname` 缺省时自动回退为 `node_ip`，无需配置。

## sources 通用字段

| 字段 | 类型 | 适用 | 说明 |
| --- | --- | --- | --- |
| `name` | string | 全部 | 日志与报错中的来源名，缺省为 `<type>-<序号>` |
| `type` | string | 全部 | `confluence` / `http` / `file` / `api` |
| `optional` | bool | 全部 | `true` 时该来源失败仅告警，不中断同步 |
| `url` | string | confluence / http / api | 来源地址 |
| `method` | string | http / api | HTTP 方法，默认 `GET` |
| `headers` | map | http / api | 附加请求头 |
| `insecure` | bool | confluence / http / api | 跳过 TLS 证书校验 |
| `path` | string | file | 本地文件路径 |
| `format` | string | file / http | `csv` / `markdown` / `html`；file 按扩展名推断，http 按 Content-Type 与内容嗅探 |
| `columns` | map | confluence / http / file | 表格列名匹配，见下 |
| `row_filter` | map | confluence / http / file | 按关键词过滤表格行，见下 |
| `hostname` | map | confluence / http / file | hostname 清洗规则，见下 |
| `items_path` / `fields` | string / map | api | JSON 路径匹配，见下 |

各来源专属字段（`space`、`title`、`page_id`、`username`、`token`、`token_env`）见 [来源详解](sources.md)。

## columns：表格列名匹配

`columns` 把节点字段映射到表格列名，三个键固定为 `node_ip`（必填）、`hostname`、`ports`：

```yaml
columns:
  node_ip: ["IP地址", "IP", "node_ip"]   # 别名列表，命中任意一个即可
  hostname: "主机名"
  ports: "端口"
```

匹配规则：

- 大小写不敏感，忽略首尾空白
- 值可以是单个字符串或字符串列表（别名）
- 文档中有多张表格时，选用**第一张**表头能匹配 `columns.node_ip` 的表
- 找不到匹配列时该来源报错（`optional: true` 则跳过）

行级规则：`node_ip` 为空的行跳过；`hostname` 为空回退为 IP；`ports` 为空回退为 `defaults.ports`。

## row_filter 与 hostname：行过滤与主机名清洗

表格类来源（confluence / http / file）的可选规则，不配置时行为与旧版完全一致：

```yaml
row_filter:
  column: "账号.*"                          # 正则匹配表头，定位过滤列
  contains_any: ["阿里云", "ECS /", "AWS "]  # 或关系：命中任一关键词才保留该行
hostname:
  take: last_word                           # 按空格分割取最后一段
```

### row_filter

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `column` | string | Go 正则，对表头匹配（忽略首尾空白），定位过滤列；可以是 `columns` 之外的任意列 |
| `contains_any` | list | 关键词列表，**或关系**：单元格包含任一关键词即保留该行（大小写不敏感的子串匹配） |

- `column` 或 `contains_any` 任一为空时不过滤
- 表头匹配不到 `column` 的表格原样保留，不影响其他表格的选取
- 正则非法时该来源报错（`optional: true` 则跳过）
- 过滤发生在选表之前：若选中表的行全被过滤掉，返回空列表，不会回退到下一张表

### hostname

| 取值 | 行为 |
| --- | --- |
| `last_word` | hostname 按空白分割取最后一段 |
| `first_word` | hostname 按空白分割取第一段 |
| 留空 | 保留原值 |

适合清理带长后缀的名称：`"alb-app-v2-0001 / DNS快照：alb-x.example.com"` 按 `last_word` 得到 `"DNS快照：alb-x.example.com"`，按 `first_word` 得到 `"alb-app-v2-0001"`。不含空白的值不受影响。

## fields 与 items_path：API 字段路径

```yaml
items_path: data.items     # 响应中节点数组的位置，留空表示根即数组
fields:
  node_ip: addr            # 必填
  hostname: meta.name      # 支持点号嵌套
  ports: port_list
```

路径语法：

- 点号分隔逐层取值：`data.items`、`meta.name`
- 数组下标作为路径段：`hosts.0.ip`
- 字段值为数组时自动用逗号拼接：`[9200, 9300]` 变成 `"9200,9300"`，适合端口列表
- 数字保持原样输出（不会出现 `9200.0`）

`items_path` 必须解析为数组，否则报错。行级回退规则与表格来源一致。

## 认证相关字段

| 字段 | 适用 | 说明 |
| --- | --- | --- |
| `username` + `token` | confluence | Basic 认证（Cloud 用邮箱 + API token，Server 用账号 + 密码/PAT） |
| `token`（`username` 留空） | confluence | PAT Bearer 认证 |
| `token_env` | confluence | 从环境变量读取 token，优先于 `token`；变量为空则启动报错 |
| `headers` | http / api | 任意认证头，如 `Authorization: "Bearer xxx"` |

推荐把敏感信息放环境变量（`token_env`），不要写进配置文件。

## 命令行覆盖

| 参数 | 覆盖项 |
| --- | --- |
| `-config` | `target.config_file` |
| `-strategy` | `strategy` |
| `-reload-url` | `target.reload_url` |
| `-prune` | 与 `prune` 取或（任一为 true 即生效） |

其余字段只能改配置文件。