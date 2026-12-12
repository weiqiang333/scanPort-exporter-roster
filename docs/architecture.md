# 架构设计

## 目录

- [分层与数据流](#分层与数据流)
- [模块职责](#模块职责)
- [合并语义](#合并语义)
- [写入与热加载](#写入与热加载)
- [测试接缝](#测试接缝)
- [扩展新来源](#扩展新来源)

## 分层与数据流

```
scanroster.yml
     |
     v
internal/roster   加载与校验配置
     |
     v
internal/source   各来源 Fetch() -> []model.Node（归一化节点）
     |
     v
internal/merge    Apply(现有配置, 节点, 策略) -> 新配置 + 变更统计
     |
     v
internal/cli      编排：原子写入、可选 /reload、退出码
```

三层之间只通过公开边界通信：来源层产出统一的 `model.Node{NodeIP, Hostname, Ports}`，合并层只认节点与 YAML，互不感知对方细节。

## 模块职责

| 模块 | 职责 |
| --- | --- |
| `internal/model` | 节点词汇表，全项目唯一的节点结构 |
| `internal/roster` | `scanroster.yml` 的结构、默认值与校验（含列名匹配器 `Match` 与 `RowFilter`/`HostnameRule` 规则类型） |
| `internal/source` | `Source` 接口与四个实现；共享表格提取（`table.go`）、行过滤与 hostname 清洗（`rules.go`）、CSV/Markdown/HTML 解析器、HTTP 客户端 |
| `internal/merge` | 基于 `yaml.Node` 树编辑 `scan_address_port`，保留注释与无关键 |
| `internal/cli` | 命令解析、来源编排、原子写入、热加载 |

表格类来源（confluence / http / file）共用同一条提取管线：解析出表格列表，经 `nodesFromTablesWithRules` 包装器先按 `row_filter` 过滤行，再选第一张表头匹配 `columns.node_ip` 的表按列映射生成节点，最后按 `hostname` 规则清洗主机名。原提取函数 `nodesFromTables` 保持不变，规则未配置时行为与旧版一致。因此新增文档格式只需新增一个解析器。

## 合并语义

- 键：`node_ip`。输入节点先去重（后出现的覆盖先出现的），再与现有条目比对。
- `merge`：命中则原地更新 `hostname`/`ports` 标量（保留该条目注释），未命中则追加新条目；`prune` 删除来源中不存在的条目。没有 `node_ip` 的条目无法定位，始终保留。
- `replace`：按来源顺序重建整段，命中旧条目时复用原节点以保留注释。
- 统计：`added` / `updated` / `removed` / `unchanged`，用于日志、dry-run 与是否触发 reload 的判断。

实现上编辑 `yaml.Node` 树而非反序列化到 struct 再序列化，这是注释与无关键得以保留的原因。重新编码会统一缩进为 2 空格，空行与对齐可能变化，语义不变。

## 写入与热加载

- 原子写入：同目录临时文件 + rename，崩溃不会留下半截配置。
- 失败隔离：任一必需来源失败或合并出错时，目标文件完全不动。
- 热加载：仅在写入成功且 `stats.Changed()` 时 GET `reload_url`；失败时退出码 1 并明确提示"配置已写入但 reload 失败"。

## 测试接缝

测试只打在三个公开边界上（TDD，先红后绿）：

| 接缝 | 位置 | 覆盖 |
| --- | --- | --- |
| A | `source.Source.Fetch()` | 各来源的提取与字段映射，fixture + httptest 模拟 Confluence/API/页面 |
| B | `merge.Apply()` | merge/replace/prune、去重、注释保留、非法输入 |
| C | `cli.Run()` | 端到端：临时目录跑 sync，验证落盘结果、dry-run、reload 触发、失败隔离 |

不为内部解析函数单独建测试，它们通过接缝 A/C 间接覆盖。

## 扩展新来源

1. 在 `internal/source` 新增实现 `Source` 接口（`Name()` + `Fetch(ctx)`）。
2. 在 `source.New` 工厂注册类型分支。
3. 在 `internal/roster` 的 `SourceConfig` 增加专属字段与 `Validate` 校验。
4. 按接缝 A 先写失败测试（httptest 或 fixture），再实现。
5. 同步更新 [来源详解](sources.md) 与 [配置参考](configuration.md)。