# 来源详解

四种来源类型的接入方式与提取规则。通用字段见 [配置参考](configuration.md)。

## 目录

- [confluence：wiki 页面](#confluencewiki-页面)
- [http：通用文档页面](#http通用文档页面)
- [file：本地文档文件](#file本地文档文件)
- [api：JSON 接口](#apijson-接口)
- [多来源组合与去重](#多来源组合与去重)

## confluence：wiki 页面

基于 [Virtomize/confluence-go-api](https://github.com/Virtomize/confluence-go-api) SDK，读取页面的 storage 格式正文（HTML），从表格中提取节点。

### 定位页面

两种方式二选一：

- `space` + `title`：按空间与标题搜索，取第一个命中页面
- `page_id`：直接按页面 ID 读取（URL 中 `pageId=12345` 的数字）

### 认证

| 场景 | 配置 |
| --- | --- |
| Confluence Cloud | `username` 填邮箱，`token` 填 API token（Basic 认证） |
| Server/Data Center PAT | `username` 留空，`token` 填 PAT（Bearer 认证） |
| Server 账号密码 | `username` + `token`（密码） |

推荐 `token_env` 从环境变量注入，避免明文入库。

### 示例

```yaml
- name: wiki-nodes
  type: confluence
  url: https://wiki.example.com      # 基础地址即可，自动补 /rest/api
  space: OPS
  title: "节点清单"
  username: admin
  token_env: CONFLUENCE_TOKEN
  columns:
    node_ip: ["IP地址", "IP"]
    hostname: "主机名"
    ports: "端口列表"
```

`url` 也可以直接写完整的 REST 根（以 `/rest/api` 结尾时不再追加）。Cloud 站点填 `https://<domain>.atlassian.net/wiki`。自签证书加 `insecure: true`。

### 行过滤与 hostname 清洗

表格类来源（confluence / http / file）都支持 `row_filter` 与 `hostname` 可选规则。典型场景：wiki 清单里混着云资产与 NAT/代理条目，只想要云资产；用途列带着很长的 DNS 快照后缀：

```yaml
- name: wiki
  type: confluence
  url: https://wiki.example.com
  page_id: "12345"
  token_env: CONFLUENCE_TOKEN          # username 留空走 PAT Bearer 认证
  columns:
    node_ip: ["公网IP", "公网 IP"]
    hostname: "用途"
  row_filter:
    column: "账号.*"                   # 定位“账号 / 地域 / 资源”列
    contains_any: ["阿里云", "ECS /", "AWS "]   # 或关系，只保留云资产行
  hostname:
    take: last_word                    # 用途按空格分割取最后一段
```

字段语义与边界行为见 [配置参考](configuration.md#row_filter-与-hostname行过滤与主机名清洗)。

## http：通用文档页面

抓取任意 URL 返回的文档，支持 HTML、Markdown、CSV 三种表格载体。

格式判定顺序：

1. 显式 `format` 配置
2. 响应 `Content-Type`（含 html / markdown / csv）
3. 内容嗅探：含 `<table` 按 HTML，含管道表格按 Markdown
4. 都失败则报错，提示显式配置 `format`

```yaml
- name: http-page
  type: http
  url: https://example.com/nodes.html
  headers:
    Authorization: "Bearer xxx"
  columns:
    node_ip: "IP"
    hostname: "Hostname"
    ports: "Ports"
```

HTML 表格取每个 `<table>` 的第一行 `<tr>` 作表头（`th`/`td` 均可），单元格取纯文本。Markdown 支持标准管道表格与转义竖线 `\|`。

## file：本地文档文件

读取本地 `.csv` / `.md` / `.markdown` / `.html` / `.htm` 文件，格式按扩展名推断，其他扩展名需显式 `format`。

```yaml
- name: local-csv
  type: file
  path: nodes.csv
  columns:
    node_ip: ["IP地址", "IP"]
    hostname: "主机名"
    ports: "端口"
```

CSV 首行为表头，支持引号包裹的逗号值（如 `"80,443"`）。适合从 CMDB 导出表格、人工维护清单等场景。

## api：JSON 接口

从任意返回 JSON 的接口提取节点，字段路径完全配置化。

```yaml
- name: cmdb
  type: api
  url: https://cmdb.example.com/api/nodes
  items_path: data.items        # 节点数组位置，留空表示根即数组
  fields:
    node_ip: addr               # 必填
    hostname: meta.name         # 点号嵌套路径
    ports: port_list            # 数组自动拼成 "9200,9300"
```

响应示例与提取结果：

```json
{
  "data": {
    "items": [
      {"addr": "192.168.10.1", "meta": {"name": "es-1"}, "port_list": [9200, 9300]}
    ]
  }
}
```

得到 `node_ip: 192.168.10.1`、`hostname: es-1`、`ports: "9200,9300"`。

路径语法：点号逐层取值，数组下标作路径段（`hosts.0.ip`）。`items_path` 必须解析为数组；`node_ip` 为空的元素跳过。

## 多来源组合与去重

`sources` 是列表，按顺序抓取并拼接：

- 同一 `node_ip` 出现在多个来源时，**后出现的覆盖先出现的**（可用于"基础清单 + 覆盖清单"模式）
- 任一必需来源失败则整次同步失败，目标文件不动；`optional: true` 的来源失败仅告警
- 全部来源成功后才进入合并与写入阶段