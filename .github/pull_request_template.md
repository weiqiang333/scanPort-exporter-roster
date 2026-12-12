## 变更说明 / Summary

<!-- 这个 PR 做了什么，为什么 / What and why -->

## 检查清单 / Checklist

- [ ] 测试打在预确认接缝上（Source.Fetch / merge.Apply / cli.Run），先红后绿 / Tests at agreed seams, red before green
- [ ] `go test ./...` 与 `go vet ./...` 通过 / Both pass locally
- [ ] 行为变化已同步 docs/ 对应文档（开头带目录）/ Docs updated with TOC
- [ ] 涉及配置或 CLI 时，README.md 与 README-cn.md 已同步 / Both READMEs updated if config/CLI changed
- [ ] 未引入非必要依赖 / No unnecessary new dependencies