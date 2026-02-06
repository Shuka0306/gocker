package runtime

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"gocker/internal/system"
)

const (
	InternalInitEnv   = "GOCKER_INTERNAL_INIT"
	ContainerHostName = "gocker-day2"
)

type IOStreams struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

func IsInternalInit() bool {
	return os.Getenv(InternalInitEnv) == "1"
}

func Run(commandArgs []string, streams IOStreams) error {
	fmt.Fprintf(streams.Out, "【主进程】启动中 (PID: %d)...\n", os.Getpid())
	// 运行自己这样的话才能有机会初始化容器
	cmd := exec.Command("/proc/self/exe", append([]string{"init"}, commandArgs...)...)
	cmd.Env = append(os.Environ(), InternalInitEnv+"=1")
	system.SetSysProcAttr(cmd)

	cmd.Stdin = streams.In
	cmd.Stdout = streams.Out
	cmd.Stderr = streams.Err

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run child process: %w", err)
	}

	return nil
}

func Init(commandArgs []string, streams IOStreams) error {
	if len(commandArgs) == 0 {
		return errors.New("init requires a command")
	}

	fmt.Fprintf(streams.Out, "【容器进程】初始化中 (PID: %d)...\n", os.Getpid())
	
	if err := system.SetUpMount(ContainerHostName); err != nil {
		return err
	}

	command := commandArgs[0]
	fmt.Fprintf(streams.Out, "【容器进程】执行用户命令: %s %v\n", command, commandArgs)

	path, err := exec.LookPath(command)
	if err != nil {
		return fmt.Errorf("找不到命令 %s: %w", command, err)
	}

	if err := system.ExecCommand(path, commandArgs, os.Environ(), streams.In, streams.Out, streams.Err); err != nil {
		return err
	}

	return nil
}
