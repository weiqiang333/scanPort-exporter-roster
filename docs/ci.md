# CI 与发布

`.github/` 下的自动化能力说明。

## 目录

- [CI 工作流](#ci-工作流)
- [Release 工作流](#release-工作流)
- [文档站工作流](#文档站工作流)
- [如何发一个版本](#如何发一个版本)
- [Dependabot](#dependabot)
- [Issue 与 PR 模板](#issue-与-pr-模板)

## CI 工作流

文件：`.github/workflows/ci.yml`

触发：push 到 `main` / `master`，以及所有 Pull Request。

在 ubuntu 与 windows 双系统矩阵上执行：

1. `go vet ./...`
2. `go test ./...`
3. `go test -race ./...`（仅 ubuntu，race 检测需要 cgo 工具链）
4. `go build -o scanroster .`

Go 版本由 `go.mod` 决定（`setup-go` 的 `go-version-file`），升级 Go 只需改 go.mod。

## Release 工作流

文件：`.github/workflows/release.yml`

触发：推送 `v*` 形式的 tag（如 `v0.1.0`）。

流程：

1. 全量测试把关，失败则不发布
2. `make dist VERSION=<tag>` 交叉编译五个平台产物到 `dist/`：
   - `scanroster-linux-amd64` / `scanroster-linux-arm64`
   - `scanroster-windows-amd64.exe`
   - `scanroster-darwin-amd64` / `scanroster-darwin-arm64`
3. 生成 `SHA256SUMS` 校验文件
4. 创建 GitHub Release，附带全部产物，自动生成 release notes

版本号通过 ldflags 注入二进制，`scanroster version` 输出与 tag 一致。

## 文档站工作流

文件：`.github/workflows/static.yml`

触发：push 到 `main` / `master`，或在 Actions 页面手动运行（workflow_dispatch）。

流程：`actions/jekyll-build-pages` 按根目录 `_config.yml`（cayman 主题）把 README 与 docs/ 渲染成静态站点，`actions/deploy-pages` 发布到 GitHub Pages。

要点：

- 首次使用前需在仓库 Settings → Pages 把 Source 设为 **GitHub Actions**
- `_config.yml` 的 front matter 默认值让无 front matter 的 Markdown 也被渲染；`jekyll-relative-links` 插件把文档间的 `.md` 链接转成站点页面链接
- 入口页为根目录 `index.md`，代码与构建产物已在 `_config.yml` 中排除

## 如何发一个版本

```sh
git tag v0.1.0
git push origin v0.1.0
```

推送后 Actions 自动完成测试、构建与发布，无需本地手工打包。

## Dependabot

文件：`.github/dependabot.yml`

每周检查两类更新并自动提 PR：

- `gomod`：Go 依赖（yaml.v3、confluence-go-api、x/net）
- `github-actions`：工作流中使用的 action 版本

## Issue 与 PR 模板

- `.github/ISSUE_TEMPLATE/bug_report.yml`：表单式 Bug 报告，必填版本与来源类型，提示抹掉 token
- `.github/ISSUE_TEMPLATE/feature_request.yml`：功能建议，引导先描述场景再给方案
- `.github/pull_request_template.md`：PR 检查清单（测试接缝、test/vet、文档目录、中英 README 同步）