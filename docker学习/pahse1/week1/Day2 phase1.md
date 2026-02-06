# Day 2（4小时饱和版）UTS/PID/Mount 强化

> 今日只认结果：隔离行为可复现、可证明、可写成证据。

## 任务清单（必须按时段完成）

### 1) 90 分钟：核心开发任务
- 确认 `CLONE_NEWUTS | CLONE_NEWPID | CLONE_NEWNS` 已启用
- 在 `init` 中执行 `syscall.Sethostname([]byte("gocker-day2"))`
- 确认 `/proc` 挂载逻辑在 `init` 里执行

### 2) 45 分钟：复现实验（含反例）
- 反例实验：注释 `syscall.Mount("proc", "/proc", "proc", ...)` 进入容器执行 `ps -ef`
- 正例实验：恢复挂载再测 `ps -ef`
- 对比输出写进 `progress.md`

### 3) 30 分钟：CLI/可用性打磨
- `gocker` 无参数显示帮助
- `gocker run` 无命令返回错误
- `gocker init` 外部调用提示“仅内部使用”

### 4) 30 分钟：测试/benchmark
- 新建最小测试：`TestHelp()` / `TestRunWithoutArgs()`
- 新建空壳基准：`BenchmarkInit()`

### 5) 20 分钟：性能基线记录
- 记录一次容器启动耗时（`time` 或日志）
- 写进 `progress.md`

### 6) 30 分钟：原理笔记（10 行）
- 为什么 PID Namespace 需要重新挂载 `/proc`
- 为什么 Mount Namespace 需要 `MS_PRIVATE`

### 7) 20 分钟：面试题输出
- UTS Namespace 隔离什么？
- PID 1 进程在容器里的意义？
- `/proc` 为什么决定 `ps` 视图？

### 8) 15 分钟：复盘总结（量化）
- 今日完成 3 条关键结果
- 最大坑 + 解决方式
- 明日计划 2 条

## 验收标准
- 代码层：三大 Namespace 已启用，`Sethostname` 与 `/proc` 挂载在 `init`
- 行为层：容器内改名，宿主机不变；`ps` 视图前后差异明确
- 反例层：不挂载 `/proc` 时 `ps` 看到宿主机进程
- 测试层：最小 test + benchmark 文件存在
- 文档层：`progress.md` 有证据与复盘
