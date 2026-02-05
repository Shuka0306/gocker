package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: gocker run <command>")
		return
	}

	switch os.Args[1] {
	case "run":
		run()
	case "init":
		initContainer()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
	}
}

// run 是主进程（中介），负责准备环境并启动子进程
func run() {
	fmt.Printf("【主进程】启动中 (PID: %d)...\n", os.Getpid())

	// 再次调用自己，传入 init 参数
	cmd := exec.Command("/proc/self/exe", append([]string{"init"}, os.Args[2:]...)...)

	// 设置隔离参数（具体实现在 system_*.go 中）
	// 在 Linux 下，这里会设置 Cloneflags
	// 在 macOS 下，这里什么都不做
	setSysProcAttr(cmd)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// 在 macOS 上运行 /proc/self/exe 会失败，这是预期的
		log.Printf("运行结束（如果你在 macOS 上看到这个报错是正常的）: %v", err)
	}
}

// initContainer 是容器内进程（装修工）
func initContainer() {
	fmt.Printf("【容器进程】初始化中 (PID: %d)...\n", os.Getpid())

	// 设置挂载隔离（具体实现在 system_*.go 中）
	// 在 Linux 下，这里会挂载 /proc 并设置 MS_PRIVATE
	setUpMount()

	command := os.Args[2]
	args := os.Args[2:]

	fmt.Printf("【容器进程】执行用户命令: %s %v\n", command, args)

	path, err := exec.LookPath(command)
	if err != nil {
		log.Fatalf("找不到命令 %s: %v", command, err)
	}

	// 变身！
	if err := execCommand(path, args); err != nil {
		log.Fatal(err)
	}
}
