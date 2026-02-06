# 从零实现 Docker：核心原理学习笔记

## 1. 容器的本质：进程的“平行宇宙”

容器不是虚拟机，它本质上是宿主机上的一个**普通进程**，只是被 Linux 内核戴上了一副**特制的眼镜（Namespace）**，让它看到的世界和别人不一样。

### 核心机制：Linux Namespace
Linux 内核通过 `struct nsproxy` 结构体，为每个进程维护了一组指向资源的指针。

| Namespace | 隔离内容 | 效果 | 对应的 Clone Flag |
| :--- | :--- | :--- | :--- |
| **UTS** | 主机名/域名 | 容器内 `hostname` 独立，不影响宿主机 | `CLONE_NEWUTS` |
| **PID** | 进程编号 | 容器内进程 PID 为 1，宿主机看是 9527 | `CLONE_NEWPID` |
| **Mount** | 挂载点视图 | 容器内挂载目录（如 `/proc`），宿主机不可见 | `CLONE_NEWNS` |
| **IPC** | 信号量/消息队列 | 容器间无法通过共享内存通信 | `CLONE_NEWIPC` |
| **Net** | 网络设备/IP | 容器有独立的 `eth0` 和 IP 地址 | `CLONE_NEWNET` |
| **User** | 用户/组 ID | 容器内的 root 可能是宿主机的普通用户 | `CLONE_NEWUSER` |

---

## 2. 容器启动的三阶段模型

我们在 Go 代码中通过“两段式启动”来实现容器环境的初始化。

### 第一阶段：父进程 (The Launcher)
**角色**：总指挥、房东
**动作**：
1.  **准备**：解析用户命令（如 `sh`）。
2.  **申请**：通过 `SysProcAttr` 设置 `Cloneflags`，向内核申请 Namespace 隔离。
3.  **发射**：调用 `cmd.Run()`，触发内核 `clone()` 系统调用。
4.  **等待**：阻塞等待子进程结束。

### 第二阶段：内核分裂 (The Fork)
**动作**：
1.  **复制**：`copy_process` 复制父进程结构体。
2.  **切割**：`copy_namespaces` 根据 flag 创建新的 Namespace 对象（如 `new_uts_ns`, `new_pid_ns`）。
3.  **重定向**：将新进程的指针指向这些新对象。
    - **UTS**：`malloc` 新内存，`memcpy` 旧主机名。
    - **PID**：申请新表，分配 **PID 1**。
    - **Mount**：复制一份挂载树副本。

### 第三阶段：子进程 (The Init Process)
**角色**：先遣队、装修工
**动作**：
1.  **自执行 (Re-exec)**：运行 `/proc/self/exe`，传入 `child` 参数。
    - *目的*：为了进入隔离环境后，能执行初始化代码。
2.  **初始化 (Setup)**：
    - `Sethostname`：修改独立的主机名。
    - `Mount proc`：挂载独立的 `/proc` 文件系统。
3.  **变身 (Exec)**：
    - 调用 `exec("sh")`，用用户命令替换当前进程。
    - *结果*：`sh` 继承了所有隔离环境，成为了容器内的 PID 1。

---

## 3. 关键技术点解析

### Q: 为什么要运行 `/proc/self/exe`（自执行）？
- **原因 1**：Go 运行时是多线程的，而 Linux 要求 PID Namespace 的创建必须在单线程环境下。通过 `exec` 重启自己可以获得一个干净的单线程环境。
- **原因 2**：需要在进入容器后、运行用户命令前，执行一段初始化代码（`child` 函数）。如果直接运行 `sh`，它不懂怎么初始化（改名、挂载）。

### Q: 为什么容器里的 PID 是 1？
- **PID Namespace** 是新建的（非 Copy）。
- 内核规定，新 Namespace 里的第一个进程自动分配 PID 1。
- 此时该进程拥有**双重身份**：
  - 在宿主机视角：PID 9527（普通进程）。
  - 在容器视角：PID 1（特权进程）。

### Q: 为什么必须挂载 `/proc`？
- **现象**：虽然 PID 隔离了，但默认的文件系统视图（`/proc` 目录）还是宿主机的。`ps` 命令读的是宿主机的 `/proc`，所以会看到所有进程。
- **原理**：`mount -t proc proc /proc`。
  - 创建一个新的 procfs 实例，绑定当前的 PID Namespace。
  - 将这个实例覆盖挂载到 `/proc` 目录。
  - 之后 `ps` 读到的就是容器内的进程列表了。

### Q: Linux 文件系统树与挂载
- **树 (VFS)**：Linux 只有一棵树，根是 `/`。
- **挂载 (Mount)**：把“数据源”（硬盘/内存/内核接口）接在树枝上的动作。
- **隔离**：Mount Namespace 给了容器一棵**独立的树**（副本）。容器在自己的树上修改挂载点（如 `/proc`），不会影响宿主机的树。

---

## 4. 代码逻辑图解

```go
// 1. 父进程 (宿主机空间)
func run() {
    // 准备启动子进程，设置隔离标志
    cmd := exec.Command("/proc/self/exe", "child", ...)
    cmd.SysProcAttr = { CLONE_NEWUTS | CLONE_NEWPID | CLONE_NEWNS }
    cmd.Run() // --> 触发 clone 系统调用
}

      ||
      ||  <-- 内核空间分裂 (Namespace Barrier)
      \/

// 2. 子进程 (隔离空间, PID=1)
func child() {
    // 此时已在隔离环境
    syscall.Sethostname("container") // 改自己的名牌
    syscall.Mount("proc", "/proc")   // 装自己的监控
    
    // 3. 变身用户命令
    exec("sh") 
}
```

---

## 5. 一个月类 Docker 项目周拆解（OCI + K8s 标准）

> 目标：做一个可接入 Kubernetes 的容器运行时原型，路线为 `OCI Runtime -> containerd -> RuntimeClass`。
> 时间：30 天，每天 6 小时，总计约 180 小时。

### 每日固定节奏（6 小时）
- 4h 核心开发：实现当日功能点
- 1h 测试与反例：写最小测试并做正反例复现
- 1h 文档与面试输出：记录证据、原理与复盘

### 第 1 周：OCI Runtime Core（Namespace + cgroups v2）
- 目标：把 `gocker` 变成最小 OCI runtime 形态
- 核心任务：`create/start/state/kill/delete`、UTS/PID/Mount、`/proc`、`pivot_root`、cgroups v2
- 交付物：可运行的 OCI bundle + 第 1 周验证报告
- 完成标准：容器隔离行为可复现，资源限制生效，异常退出码可追踪

### 第 2 周：Rootfs / Image / CNI
- 目标：完善镜像根文件系统和网络标准接入
- 核心任务：overlayfs snapshot、`import/export`、CNI bridge/host-local/portmap
- 交付物：`gocker image`、`gocker network` 基础命令
- 完成标准：双容器互通，端口映射可用，rootfs 可复现迁移

### 第 3 周：containerd 接入
- 目标：让 containerd 可调用你的 runtime
- 核心任务：runtime 二进制适配、containerd runtime 配置、`ctr/nerdctl` 端到端验证
- 交付物：containerd 配置样例 + e2e 脚本 + runbook
- 完成标准：通过 containerd 启停容器稳定，日志和状态查询可用

### 第 4 周：K8s RuntimeClass + 工程化交付
- 目标：K8s 按标准调用你的 runtime，形成可展示项目
- 核心任务：`RuntimeClass`、Pod 验证、CI(test/build/push/deploy)、监控与健康检查
- 交付物：K8s demo（app+db+cache）+ 演示视频 + 架构图 + 复盘报告
- 完成标准：Pod 可用、滚动更新/回滚可验证、项目可在新环境复现

### 文档入口
- 第一周逐日任务详见：`docker学习/pahse1/第一周详细任务.md`
