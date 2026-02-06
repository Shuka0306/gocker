# Day2 进度记录（导师带练）

## 今日代码完成项
- 已确认三大 namespace 标志存在：`CLONE_NEWUTS | CLONE_NEWPID | CLONE_NEWNS`。
- 已将容器 hostname 调整为 `gocker-day2`。
- `/proc` 挂载逻辑保留在 `init` 流程内执行。
- 已完成 CLI 防呆：
  - `gocker` 无参数显示帮助。
  - `gocker run` 无命令返回错误。
  - `gocker init` 外部调用返回“仅内部使用”。

## 测试与基准结果
- `go test ./...` 通过。
- `BenchmarkInit` 已添加并可运行。

## 本机验证输出（macOS）
- `go run .` 输出帮助：`Usage: gocker run <command> [args...]`。
- `go run . run` 返回：`gocker run requires a command`。
- `go run . init` 返回：`gocker init is internal only (仅内部使用)`。

## Linux 验证命令（你在 Linux 主机执行）
- 正例：
  - `sudo ./gocker run sh -c 'hostname; ps -ef | sed -n "1,8p"'`
- 反例（临时注释 `/proc` 挂载）：
  - `sudo ./gocker run sh -c 'ps -ef | sed -n "1,8p"'`

## 原理笔记（10 行）
- PID namespace 只隔离 PID 空间，不会自动替换 `/proc` 数据源。
- `ps` 的信息来自 `/proc`，所以 `/proc` 挂载决定进程视图。
- 新 PID namespace 里重新挂载 procfs，`ps` 才会看到容器视图。
- Mount namespace 给的是挂载树副本，不是默认私有传播。
- 若不设 `MS_PRIVATE`，容器挂载事件可能传播到宿主机。
- `MS_REC|MS_PRIVATE` 用来递归切断挂载传播链。
- UTS namespace 让容器拥有独立 hostname。
- 容器内 PID 1 需承担 init 职责并回收僵尸进程。
- `syscall.Exec` 会替换当前进程映像但保留已有隔离上下文。
- Day2 的关键是正反例对照证据，而不是单次成功输出。

## 面试题速答
- UTS Namespace 隔离什么：`hostname/domainname`。
- PID 1 的意义：容器内 init，负责信号处理与子进程回收。
- `/proc` 为什么决定 `ps` 视图：`ps` 读取 `/proc` 的进程元数据。
