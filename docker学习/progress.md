### 📅 第一阶段 · Day 2 进度记录
- 非 root 报错原因：创建新的 Namespace 需要特权（如 CAP_SYS_ADMIN），普通用户无权限导致 `clone()` 失败并返回 `operation not permitted`。
- UTS 隔离内容：隔离的是 hostname 和 domainname。

- parallels@ceph-node3:~/Desktop/gocker$ ./gocker run sh 【主进程】启动中 (PID: 16976)...
2026/02/06 15:45:21 运行结束（如果你在 macOS 上看到这个报错是正常的）: fork/exec /proc/self/exe: operation not permitted