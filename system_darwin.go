//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// setSysProcAttr 在 macOS 上什么都不做，只是打印一条日志
func setSysProcAttr(cmd *exec.Cmd) {
	fmt.Println("⚠️  [macOS] 正在模拟 Namespace 隔离（实际上没有隔离）...")
	// macOS 不支持 Cloneflags，所以这里留空
}

// setUpMount 在 macOS 上只打印日志，不执行挂载（因为没权限也不支持）
func setUpMount() {
	fmt.Println("⚠️  [macOS] 正在模拟挂载 /proc（实际上没有挂载）...")
	fmt.Println("⚠️  [macOS] 正在模拟设置主机名...")
}

// execCommand 在 macOS 上我们用 cmd.Run() 模拟一下，因为 syscall.Exec 在某些 Mac 环境下行为诡异
func execCommand(path string, args []string) error {
	cmd := exec.Command(path, args[1:]...) // args[0] 是命令本身
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
