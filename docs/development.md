# 开发指南

## 目录

- [环境准备](#环境准备)
- [常用命令](#常用命令)
- [目录结构](#目录结构)
- [TDD 工作流](#tdd-工作流)
- [依赖说明](#依赖说明)
- [发布](#发布)

## 环境准备

- Go 1.23+
- 可选：make（没有也能用原生 go 命令）

默认 Go 代理不可达时，在命令前设置环境变量（不要改全局配置）：

```powershell
$env:GOPROXY = "https://goproxy.cn,direct"
```

## 常用命令

```sh
make build    # 构建 ./scanroster
make test     # go test ./...
make vet      # go vet ./...
make dist VERSION=v0.1.0   # 交叉编译到 dist/
```

单包测试：

```sh
go test ./internal/source/ -run TestConfluence -v
```

## 目录结构

```
main.go                  入口，仅调用 cli.Run
internal/model/          节点结构
internal/roster/         roster 配置加载与校验
internal/source/         来源接口与实现、表格/CSV/MD/HTML 解析
internal/merge/          YAML 节点树合并
internal/cli/            命令编排
internal/*/testdata/     测试 fixture
examples/                可运行示例
docs/                    文档（每篇带目录）
```

## TDD 工作流

遵循红 → 绿循环，测试只打在三个预确认接缝上（见 [架构设计](architecture.md#测试接缝)）：

1. 在接缝处写一个失败测试（先跑一次确认红）
2. 写最小实现让它变绿
3. 下一个切片；重构放在评审阶段，不混进循环

约定：

- 测试通过公开接口验证行为，不 mock 内部协作对象、不测私有函数
- 期望值来自独立事实（fixture 字面量、规格），不在测试里重算实现逻辑
- 网络来源一律用 `httptest` 模拟，测试不出网
- 每完成一个模块跑单包测试，收尾跑全量 `go test ./...` 与 `go vet ./...`

## 依赖说明

| 依赖 | 用途 |
| --- | --- |
| `gopkg.in/yaml.v3` | roster 配置解析；目标配置的节点树编辑（保留注释） |
| `github.com/virtomize/confluence-go-api` | Confluence REST 对接（注意模块路径是小写 virtomize） |
| `golang.org/x/net/html` | HTML 表格解析 |

保持最小依赖：JSON 路径、Markdown 表格、CSV 均为内置实现，不引入第三方解析库。

## 发布

```sh
make dist VERSION=v0.1.0
```

产物命名 `scanroster-<os>-<arch>[.exe]`，版本号通过 ldflags 注入 `internal/cli.Version`：

```sh
go build -ldflags "-X scanroster/internal/cli.Version=v0.1.0" -o scanroster .
```