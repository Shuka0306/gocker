package app

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"gocker/internal/runtime"
)

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	streams := runtime.IOStreams{
		Out: &out,
		Err: &out,
	}

	err := runCLI(nil, streams)
	if err != nil {
		t.Fatalf("runCLI(nil) returned error: %v", err)
	}

	if !strings.Contains(out.String(), "Usage: gocker run <command> [args...]") {
		t.Fatalf("unexpected help output: %q", out.String())
	}
}

func TestRunWithoutArgs(t *testing.T) {
	var out bytes.Buffer
	streams := runtime.IOStreams{
		Out: &out,
		Err: &out,
	}

	err := runCLI([]string{"run"}, streams)
	if err == nil {
		t.Fatal("expected error for missing run command args")
	}

	if !strings.Contains(err.Error(), "requires a command") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func BenchmarkInit(b *testing.B) {
	oldValue, existed := os.LookupEnv(runtime.InternalInitEnv)
	_ = os.Unsetenv(runtime.InternalInitEnv)
	b.Cleanup(func() {
		if existed {
			_ = os.Setenv(runtime.InternalInitEnv, oldValue)
			return
		}
		_ = os.Unsetenv(runtime.InternalInitEnv)
	})

	var out bytes.Buffer
	streams := runtime.IOStreams{
		Out: &out,
		Err: &out,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		_ = runCLI([]string{"init"}, streams)
	}
}
