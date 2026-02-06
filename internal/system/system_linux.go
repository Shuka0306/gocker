//go:build linux

package system

import (
	"fmt"
	"io"
	"os/exec"
	"syscall"
)

func SetSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS |
			syscall.CLONE_NEWNET |
			syscall.CLONE_NEWIPC,
	}
}

func SetUpMount(hostName string) error {
	// 确保当前挂载点是私有的，避免子进程继承挂载
	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("failed to set mount private: %w", err)
	}
	// 挂载 /proc 为了 ps 命令
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	if err := syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), ""); err != nil {
		return fmt.Errorf("failed to mount proc: %w", err)
	}
	// 设置主机名
	if err := syscall.Sethostname([]byte(hostName)); err != nil {
		return fmt.Errorf("failed to set hostname: %w", err)
	}

	return nil
}

func ExecCommand(path string, args []string, env []string, _ io.Reader, _ io.Writer, _ io.Writer) error {
	return syscall.Exec(path, args, env)
}
