//go:build unix

package state

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/carapace-sh/carapace/internal/env"
)

// shellBenchmark describes how to run a benchmark script in a shell:
// function definitions for a large captured state, a wrapper around
// the state fragment and a loop calling it.
type shellBenchmark struct {
	binary    string
	args      []string
	count     int                          // number of defined functions
	header    string                       // statements required before the fragment
	noops     string                       // function body when no fragment is present
	inner     int                          // fragment invocations per script run
	functions func(names []string) string  // dialect function definitions
	wrapper   func(fragment string) string // wraps the fragment into a callable function
	loop      func(count int) string       // loop calling the wrapped fragment
}

var shellBenchmarks = []struct {
	name  string
	bench shellBenchmark
}{
	{
		name: "bash",
		bench: shellBenchmark{
			binary: "bash",
			count:  2000,
			inner:  300,
			noops:  ":\n",
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "%v() { :; }\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "function _carapace_bench {\n" + fragment + "}\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("for i in $(seq 1 %v); do _carapace_bench; done\n", count)
			},
		},
	},
	{
		name: "zsh",
		bench: shellBenchmark{
			binary: "zsh",
			args:   []string{"-f"},
			count:  2000,
			inner:  300,
			noops:  ":\n",
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "%v() { :; }\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "function _carapace_bench {\n" + fragment + "}\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("repeat %v do _carapace_bench; done\n", count)
			},
		},
	},
	{
		name: "fish",
		bench: shellBenchmark{
			binary: "fish",
			count:  2000,
			inner:  300,
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "function %v; end\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "function _carapace_bench\n" + fragment + "end\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("for i in (seq 1 %v); _carapace_bench; end\n", count)
			},
		},
	},
	{
		name: "nushell",
		bench: shellBenchmark{
			binary: "nu",
			count:  500,
			inner:  300,
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "def %v [] { }\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "def _carapace_bench [] {\nprint 'x' | ignore\n" + fragment + "}\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("for i in 1..%v { _carapace_bench }\n", count)
			},
		},
	},
	{
		name: "elvish",
		bench: shellBenchmark{
			binary: "elvish",
			count:  2000,
			inner:  300,
			header: "use builtin\nuse path\nuse os\nuse runtime\nuse str\n",
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "fn %v { }\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "fn _carapace-bench {\n" + fragment + "}\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("var i = 0\nwhile (< $i %v) { _carapace-bench\nset i = (+ $i 1) }\n", count)
			},
		},
	},
	{
		name: "xonsh",
		bench: shellBenchmark{
			binary: "xonsh",
			args:   []string{"--no-rc"},
			count:  0,
			inner:  10,
			noops:  "pass\n",
			functions: func(names []string) string {
				var b strings.Builder
				for _, name := range names {
					fmt.Fprintf(&b, "def %v():\n    pass\n", name)
				}
				return b.String()
			},
			wrapper: func(fragment string) string {
				return "def _carapace_bench():\n" + indent(fragment, "    ") + "\n"
			},
			loop: func(count int) string {
				return fmt.Sprintf("for i in range(%v):\n    _carapace_bench()\n", count)
			},
		},
	},
}

// indent prefixes every line including the first with the given prefix.
func indent(script, prefix string) string {
	return prefix + strings.ReplaceAll(script, "\n", "\n"+prefix)
}

// BenchmarkFragment measures the per-completion cost of the state
// fragments in a real shell, once without and once with the state
// block, against a shell holding a large captured state. The delta
// between baseline and state is the latency the state mechanism adds
// per completion; numbers assume tmpfs-backed runtime directories.
func BenchmarkFragment(b *testing.B) {
	b.Setenv(env.CARAPACE_STATE, "all")
	b.Setenv(env.CARAPACE_STATE_BASE, b.TempDir())

	for _, item := range shellBenchmarks {
		b.Run(item.name+"/baseline", func(b *testing.B) {
			benchShell(b, item.bench, item.bench.wrapper(item.bench.noops), false)
		})
		b.Run(item.name+"/state", func(b *testing.B) {
			fragment, err := SetupSelected(item.name)
			if err != nil {
				b.Fatal(err)
			}
			benchShell(b, item.bench, item.bench.wrapper(fragment), true)
		})
	}
}

// benchShell writes the script and reports the elapsed time per
// in-process fragment invocation, accumulated over b.N shell runs.
func benchShell(b *testing.B, bench shellBenchmark, script string, verify bool) {
	b.Helper()
	binary, err := exec.LookPath(bench.binary)
	if err != nil {
		b.Skipf("%v not available", bench.binary)
	}

	names := make([]string, 0, bench.count)
	for i := 0; i < bench.count; i++ {
		names = append(names, fmt.Sprintf("carapace_bench_f%04d", i))
	}
	script = bench.header + bench.functions(names) + script + bench.loop(bench.inner)

	path := filepath.Join(b.TempDir(), "script")
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		b.Fatal(err)
	}
	if os.Getenv("CARAPACE_BENCH_KEEP") != "" { // debug: keep the generated script under a unique /tmp path
		if err := os.WriteFile(filepath.Join(os.TempDir(), fmt.Sprintf("fragbench-%v-%d", bench.binary, os.Getpid())), []byte(script), 0o600); err != nil {
			b.Fatal(err)
		}
	}

	var elapsed time.Duration
	for i := 0; i < b.N; i++ {
		start := time.Now()
		cmd := exec.Command(binary, append(bench.args, path)...)
		out, err := cmd.CombinedOutput()
		elapsed += time.Since(start)
		if err != nil {
			b.Fatalf("%v: %v", err, string(out))
		}
		if strings.Contains(string(out), "error") {
			b.Fatalf("script reported an error: %v", string(out))
		}
		b.Log(bench.binary, time.Since(start), string(out))
	}
	base := os.Getenv(env.CARAPACE_STATE_BASE)
	if verify && base != "" && bench.count > 0 {
		matches, _ := filepath.Glob(filepath.Join(base, "carapace", "state", "*", "*", "functions"))
		biggest := 0
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && int(info.Size()) > biggest {
				biggest = int(info.Size())
			}
		}
		if biggest < 1000 {
			b.Fatalf("state files not written (functions=%d bytes)", biggest)
		}
	}
	b.ReportMetric(float64(elapsed.Microseconds())/float64(b.N*bench.inner), "µs/completion")
}
