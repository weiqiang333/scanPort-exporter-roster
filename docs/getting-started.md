# 快速上手

## 目录

- [环境要求](#环境要求)
- [构建与安装](#构建与安装)
- [第一次同步](#第一次同步)
- [预览变更（dry-run）](#预览变更dry-run)
- [热加载 exporter](#热加载-exporter)
- [定时调度](#定时调度)
- [下一步](#下一步)

## 环境要求

- Go 1.23+（仅构建时需要，运行时无依赖）
- 一个可用的 [scanPort-exporter](https://github.com/weiqiang333/scanPort-exporter) 配置文件（`config.yml` 或 `config.yaml` 均可，路径在 roster 配置中指定）

## 构建与安装

```sh
go build -o scanroster .
```

或使用 Makefile：

```sh
make build                 # 产物 ./scanroster
make dist VERSION=v0.1.0   # 交叉编译 linux/windows/darwin 到 dist/
```

默认 Go 代理不可达时：

```sh
GOPROXY=https://goproxy.cn,direct go build -o scanroster .
```

把二进制放进 PATH（如 `/usr/local/bin/scanroster`）即可全局调用。

## 第一次同步

1. 准备 roster 配置 `scanroster.yml`，描述节点从哪里来、写到哪里去。最小示例：

   ```yaml
   target:
     config_file: /usr/local/scanPort-exporter/config/config.yaml
   strategy: merge
   defaults:
     ports: "80,443"
   sources:
     - name: local-csv
       type: file
       path: nodes.csv
       columns:
         node_ip: ["IP地址", "IP"]
         hostname: "主机名"
         ports: "端口"
   ```

2. 执行同步：

   ```sh
   scanroster sync -roster scanroster.yml
   ```

   输出形如：

   ```
   source "local-csv": 3 nodes
   synced config.yml: added=2 updated=1 removed=0 unchanged=0
   ```

仓库 [examples/](../examples/) 目录提供了一套可直接运行的示例（CSV 来源 + exporter 配置）。

## 预览变更（dry-run）

落盘前先看看结果：

```sh
scanroster sync -roster scanroster.yml -dry-run
```

stdout 会打印变更统计与完整的结果配置，目标文件不会被修改。

## 热加载 exporter

配置 `target.reload_url`（或 `-reload-url` 参数）后，scanroster 在**写入且确有变更**时会调用 exporter 的热加载接口：

```yaml
target:
  config_file: config.yml
  reload_url: http://127.0.0.1:9106/reload
```

无变更的同步不会触发 reload。reload 失败时配置已写入，进程以退出码 1 结束并提示。

## 定时调度

scanroster 是单次执行工具，交给系统调度器即可。

Linux cron（每 10 分钟）：

```cron
*/10 * * * * cd /etc/scanroster && /usr/local/bin/scanroster sync -roster scanroster.yml >> sync.log 2>&1
```

Windows 计划任务：

```powershell
schtasks /Create /TN "scanroster-sync" /SC MINUTE /MO 10 `
  /TR "C:\tools\scanroster.exe sync -roster C:\tools\scanroster.yml"
```

注意：roster 中的相对路径（`config_file`、`path`）相对于**进程工作目录**解析，调度时建议固定工作目录或使用绝对路径。

## 下一步

- [配置参考](configuration.md)：`scanroster.yml` 全量字段
- [来源详解](sources.md)：Confluence / HTTP / 文件 / API 的接入方式
- [常见问题](faq.md)