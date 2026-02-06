package app

import (
	"errors"
	"fmt"
	"io"

	"gocker/internal/runtime"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	streams := runtime.IOStreams{
		In:  stdin,
		Out: stdout,
		Err: stderr,
	}

	if err := runCLI(args, streams); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	return 0
}
//runCLI真正的代码入口
func runCLI(args []string, streams runtime.IOStreams) error {
	if len(args) == 0 {
		printHelp(streams.Out)
		return nil
	}

	switch args[0] {
	case "run":
		if len(args) < 2 {
			return errors.New("gocker run requires a command")
		}
		return runtime.Run(args[1:], streams)
	case "init":
		if !runtime.IsInternalInit() {
			return errors.New("gocker init is internal only (仅内部使用)")
		}
		return runtime.Init(args[1:], streams)
	default:
		printHelp(streams.Out)
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printHelp(out io.Writer) {
	fmt.Fprintln(out, "Usage: gocker run <command> [args...]")
}