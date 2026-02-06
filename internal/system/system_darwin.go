//go:build darwin

package system

import (
	"fmt"
	"io"
	"os/exec"
)

func SetSysProcAttr(cmd *exec.Cmd) {
	fmt.Println("⚠️  [macOS] 正在模拟 Namespace 隔离（实际上没有隔离）...")
	_ = cmd
}

func SetUpMount(hostName string) error {
	fmt.Println("⚠️  [macOS] 正在模拟挂载 /proc（实际上没有挂载）...")
	fmt.Printf("⚠️  [macOS] 正在模拟设置主机名: %s\n", hostName)
	return nil
}

func ExecCommand(path string, args []string, _ []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.Command(path, args[1:]...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}
