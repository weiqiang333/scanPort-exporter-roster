# scanroster

自动维护 [scanPort-exporter](https://github.com/weiqiang333/scanPort-exporter) 的节点清单。

`scanroster` 从 Confluence wiki 页面、HTTP 文档、本地 Markdown/CSV 文件或 JSON API 中提取扫描目标（IP、主机名、端口），并更新 exporter `config.yml` 中的 `scan_address_port` 段。列名与 JSON 字段路径全部可配置，文档不需要遵循固定格式。

[English](README.md)

## 目录

- [scanroster](#scanroster)
- [目录](#目录)
- [特性](#特性)
- [工作原理](#工作原理)
- [快速开始](#快速开始)
- [配置](#配置)
- [命令行参考](#命令行参考)
- [文档](#文档)
- [构建](#构建)
- [CI 与发布](#ci-与发布)

## 特性

- 四种来源类型：`confluence`、`http`（HTML/Markdown/CSV 页面）、`file`（本地 `.md` / `.csv` / `.html`）、`api`（任意 JSON 接口）
- 字段匹配配置化：表格类来源映射列名（支持别名列表、大小写不敏感），API 来源映射 JSON 字段路径（`data.items`、`meta.name`、数组下标）
- 行级规则（表格类来源）：`row_filter` 按关键词保留行（或关系），`hostname` 把过长的主机名按空格取首/末段
- 两种写入策略：`merge`（按 `node_ip` 更新/新增，可选 `prune` 清理）与 `replace`（以来源为准全量重建）
- 保留配置中无关字段与注释；临时文件 +  rename 原子写入
- 可选热加载：仅在有变更时调用 exporter 的 `GET /reload`
- `-dry-run` 预览结果，不落盘
- 单二进制 `scanroster`，可交叉编译 linux/windows/darwin

## 工作原理

```
来源（confluence / http / file / api）
        | Fetch() -> 归一化节点 {node_ip, hostname, ports}
        v
合并层（strategy: merge | replace，prune）
        | 编辑 YAML 节点树，保留注释与其他字段
        v
config.yml（原子写入）-> 可选 GET /reload
```

每次同步执行一次 `scanroster sync`，用 cron 或 Windows 计划任务按需调度。

## 快速开始

```sh
# 构建（Go 1.23+）
go build -o scanroster .

# 运行自带示例
cd examples
../scanroster sync -roster scanroster.yml -dry-run   # 预览
../scanroster sync -roster scanroster.yml            # 写入 config.yml
```

示例从 `nodes.csv` 读取并合并 3 个节点到 `config.yml`，`timeout_ms`、`process` 等字段与所有注释原样保留。

## 配置

`scanroster.yml`（全部来源类型见 [examples/scanroster.yml](examples/scanroster.yml)）：

```yaml
target:
  config_file: config.yml
  reload_url: http://127.0.0.1:9106/reload   # 可选

strategy: merge        # merge | replace
prune: false           # 仅 merge：删除来源中不存在的节点
defaults:
  ports: "80,443"      # 行内缺少端口时的默认值

sources:
  - name: wiki-nodes
    type: confluence
    url: https://wiki.example.com
    space: OPS
    title: "节点清单"
    token_env: CONFLUENCE_TOKEN
    columns:
      node_ip: ["IP地址", "IP"]   # 别名列表，大小写不敏感
      hostname: "主机名"
      ports: "端口"
```

完整参考：[docs/configuration.md](docs/configuration.md)。

## 命令行参考

| 命令 / 参数 | 说明 |
| --- | --- |
| `sync` | 从所有来源拉取节点并更新目标配置 |
| `-roster <path>` | roster 配置路径（默认 `scanroster.yml`） |
| `-config <path>` | 覆盖 `target.config_file` |
| `-strategy merge\|replace` | 覆盖 `strategy` |
| `-prune` | 删除来源中不存在的节点（merge 策略） |
| `-dry-run` | 只打印结果配置，不写文件 |
| `-reload-url <url>` | 覆盖 `target.reload_url` |
| `version` | 打印版本 |
| `help` | 显示用法 |

退出码：`0` 成功，`1` 同步/热加载失败，`2` 用法错误。

## 文档

详细文档都在 [docs/](docs/) 下，每篇开头带目录：

| 文档 | 内容 |
| --- | --- |
| [快速上手](docs/getting-started.md) | 安装、首次同步、定时调度 |
| [配置参考](docs/configuration.md) | `scanroster.yml` 全量字段 |
| [来源详解](docs/sources.md) | 各来源配置与提取规则 |
| [架构设计](docs/architecture.md) | 分层、合并语义、测试接缝 |
| [开发指南](docs/development.md) | 构建、测试、TDD 流程 |
| [CI 与发布](docs/ci.md) | GitHub Actions、Dependabot、模板 |
| [常见问题](docs/faq.md) | FAQ |

## 构建

```sh
make build                 # ./scanroster
make test                  # go test ./...
make vet                   # go vet ./...
make dist VERSION=v0.1.0   # 交叉编译到 dist/
```

没有 make 时：`go build -ldflags "-X scanroster/internal/cli.Version=v0.1.0" -o scanroster .`

默认 Go 代理不可达时，使用 `GOPROXY=https://goproxy.cn,direct`。

## CI 与发布

- 每次 push/PR 在 ubuntu + windows 双系统上跑 vet、测试（Linux 额外跑 race 检测）与构建
- 推送 `v*` tag 自动测试把关、交叉编译五个平台二进制并发布 GitHub Release（附 SHA256SUMS）
- Dependabot 每周跟进 Go 依赖与 Actions 版本更新
- 主分支 push 通过 Jekyll（`static.yml`）把本文档发布为 GitHub Pages 站点

详见 [docs/ci.md](docs/ci.md)。