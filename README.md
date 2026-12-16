# watchdog

轻量级运维看门狗。由 crontab 定时触发，按 YAML 配置逐条执行规则：先跑 `check`，条件成立再跑 `action`。

典型用途：某进程不存在时尝试启动。

## 配置文件

配置为 YAML，一个文件可包含多条 `rules`，按顺序依次执行。完整示例见 [example/watchdog.yaml](example/watchdog.yaml)。

```yaml
# 可选，执行 check / action 时使用的 shell，默认 /bin/sh
shell: /bin/sh

# 可选，单条 check / action 的默认超时，默认 30s
timeout: 30s

# 全局日志：程序运行日志写入该文件；未配置时输出到 stderr
log_file: /var/log/watchdog.log
# 可选，日志级别：debug / info / warn / error，默认 info
log_level: info

rules:
  - name: my-app
    check: "! pgrep -f '/usr/local/bin/my-app' >/dev/null"
    action: "/usr/local/bin/my-app -c /etc/my-app.conf"

  - name: worker
    check: |
      pgrep -f 'worker' >/dev/null && exit 1
      exit 0
    action: |
      cd /opt/worker && ./start.sh
    # 可选，覆盖全局 timeout
    timeout: 60s
```

### 字段说明

| 字段 | 层级 | 必填 | 说明 |
|------|------|------|------|
| `shell` | 全局 | 否 | 执行脚本使用的 shell，默认 `/bin/sh` |
| `timeout` | 全局 / 规则 | 否 | 超时时间；规则级覆盖全局，默认 `30s` |
| `log_file` | 全局 | 否 | 全局日志文件路径；未配置时输出到 stderr |
| `log_level` | 全局 | 否 | 日志级别：`debug` / `info` / `warn` / `error`，默认 `info` |
| `rules` | 全局 | 是 | 规则列表，按顺序执行 |
| `name` | 规则 | 是 | 规则名，用于日志 |
| `check` | 规则 | 是 | 检查脚本（shell） |
| `action` | 规则 | 是 | 条件成立后执行的脚本（shell） |

### 日志

- 通过全局字段 `log_file` 指定日志文件；`log_level` 控制输出级别。
- 级别从低到高：`debug` < `info` < `warn` < `error`，只输出不低于配置级别的日志。
- 日志内容包括：每条规则的 `name`、`check` / `action` 是否执行、退出码、超时与错误信息。
- 未配置 `log_file` 时，日志输出到 **stderr**（便于 crontab 另行重定向）。

### 执行语义

1. 按 `rules` 顺序处理每一条规则。
2. 用配置的 `shell` 执行 `check`。
3. **`check` 退出码为 `0`**：条件成立，执行 `action`。
4. **`check` 退出码非 `0`**：条件不成立，跳过 `action`。
5. 一条规则失败（超时、`action` 非 0 等）不阻断后续规则，继续执行下一条。

### 关于 check 脚本

`check` / `action` 均为任意 shell 脚本，通用性更强。进程存活检查推荐用 `pgrep`，避免 `ps \| grep` 误匹配到 grep 自身：

```bash
# 进程不存在 → 退出 0（需要执行 action）
# 进程已存在 → 退出非 0（跳过 action）
! pgrep -f 'my-app' >/dev/null
```

## 安装

```bash
go install github.com/vearne/watchdog@latest
# 或本地构建
make build
# 等价于: go build -ldflags "-s -w" -o watchdog .
```

打 tag 后 GitHub Actions 会自动发布多平台二进制（`v*`）：

```bash
git tag v0.1.0
git push origin v0.1.0
```

## 使用

```bash
watchdog -c /etc/watchdog.yaml
# 或
watchdog -c example/watchdog.yaml
```

进程退出码：配置/日志初始化失败，或任一条规则的 check 异常 / action 失败时为 `1`；参数错误为 `2`；全部成功（含跳过）为 `0`。

## crontab 示例

```cron
*/1 * * * * /usr/local/bin/watchdog -c /etc/watchdog.yaml
```

## License

[MIT](LICENSE)
