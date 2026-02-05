//go:build linux

package main

import (
	"log"
	"os"
	"os/exec"
	"syscall"
)

// setSysProcAttr 设置 Namespace 隔离参数
func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | // 隔离 Hostname
			syscall.CLONE_NEWPID | // 隔离 PID
			syscall.CLONE_NEWNS | // 隔离 Mount
			syscall.CLONE_NEWNET | // 隔离 Network
			syscall.CLONE_NEWIPC, // 隔离 IPC
	}
}

// setUpMount 负责容器内部的挂载操作
func setUpMount() {
	// 1. 防止挂载传播到宿主机 (MS_PRIVATE)
	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		log.Fatalf("failed to set mount private: %v", err)
	}

	// 2. 挂载 /proc 为了 ps 命令
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	if err := syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), ""); err != nil {
		log.Fatalf("failed to mount proc: %v", err)
	}

	// 3. 修改主机名
	if err := syscall.Sethostname([]byte("gocker-container")); err != nil {
		log.Fatalf("failed to set hostname: %v", err)
	}
}

// execCommand 执行真正的用户命令（替换当前进程）
func execCommand(path string, args []string) error {
	return syscall.Exec(path, args, os.Environ())
}
