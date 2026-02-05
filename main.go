package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: ./godocker <command>")
	}
	switch os.Args[1] {
	case "run":
		run()
	case "init":
		initContainer()
	default:
		log.Fatalf("Unknown command: %s", os.Args[1])
	}
}

// run命令 创建沙箱环境
func run() {
	// 执行 /proc/self/exe，传递 run 命令和参数
	cmd := exec.Command("/proc/self/exe", append([]string{"init"}, os.Args[2:]...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Error running command: %v", err)
	}
}

// initContainer 初始化容器 挂载
func initContainer() {
	// ===========================
	// 🚧 装修阶段（Mount 隔离）
	// ===========================

	// 1. 关门保平安（MS_PRIVATE）
	// 这一步非常重要！
	// 默认情况下，新房间的墙是透风的。如果你在房间里挂画（挂载 /proc），隔壁（宿主机）也能看到。
	// syscall.MS_PRIVATE 就像是把房间门锁死，告诉内核：“我在这个房间里做的任何挂载操作，都不要传出去！”
	// 如果不加这行，你在容器里挂载 /proc，宿主机的 ps 命令就会乱套。
	if err := syscall.Mount("", "/", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		log.Fatalf("Error mounting rootfs: %v", err)
	}
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	// 2.挂载/proc
	if err := syscall.Mount("proc", "/proc", syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, ""); err != nil {
		log.Fatalf("Error mounting proc: %v", err)
	}
	if err := syscall.Sethostname([]byte("gocker-container")); err != nil {
		log.Fatalf("Error setting hostname: %v", err)
	}
	// ===========================
	// 🚀 变身阶段
	// ===========================

	// 准备要执行的用户命令（比如 "sh"）
	command := os.Args[2]
	args := os.Args[2:]

	// 找到命令的绝对路径（比如 /bin/sh）
	path, err := exec.LookPath(command)
	if err != nil {
		log.Fatalf("找不到命令 %s: %v", command, err)
	}

	// 这一步叫“夺舍”（Exec）
	// syscall.Exec 会用新的程序（sh）完全替换当前进程（gocker init）。
	// 执行完这行代码，"gocker init" 这个程序就消失了，PID 保持不变，但身体变成了 "sh"。
	// 这就是为什么容器里的 PID 1 是 sh，而不是 gocker init。
	if err := syscall.Exec(path, args, os.Environ()); err != nil {
		log.Fatalf("Error execve: %v", err)
	}
}
