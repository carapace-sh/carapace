package env

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace/internal/mock"
)

const (
	CARAPACE_COLOR              = "CARAPACE_COLOR"              // enable color
	CARAPACE_COMPLINE           = "CARAPACE_COMPLINE"           // command line (words up to the cursor) passed by the shell
	CARAPACE_COVERDIR           = "CARAPACE_COVERDIR"           // coverage directory for sandbox tests
	CARAPACE_DESCRIPTION_LENGTH = "CARAPACE_DESCRIPTION_LENGTH" // maximum description length
	CARAPACE_EXPERIMENTAL       = "CARAPACE_EXPERIMENTAL"       // enable experimental features
	CARAPACE_HIDDEN             = "CARAPACE_HIDDEN"             // show hidden commands/flags
	CARAPACE_LENIENT            = "CARAPACE_LENIENT"            // allow unknown flags
	CARAPACE_LOG                = "CARAPACE_LOG"                // enable logging
	CARAPACE_MATCH              = "CARAPACE_MATCH"              // match case insensitive
	CARAPACE_MERGEFLAGS         = "CARAPACE_MERGEFLAGS"         // merge flags to single tag group
	CARAPACE_NOSPACE            = "CARAPACE_NOSPACE"            // nospace suffixes
	CARAPACE_SANDBOX            = "CARAPACE_SANDBOX"            // mock context for sandbox tests
	CARAPACE_SHELL              = "CARAPACE_SHELL"              // overrides the assumed calling shell for its consumers (compline patching, shell state actions)
	CARAPACE_STATE              = "CARAPACE_STATE"              // state items to capture in the generated snippets
	CARAPACE_STATE_BASE         = "CARAPACE_STATE_BASE"         // overrides the state directory runtime base for tests
	CARAPACE_STATE_DIR          = "CARAPACE_STATE_DIR"          // directory provided by the calling shell for passing state files
	CARAPACE_STATE_UID          = "CARAPACE_STATE_UID"          // overrides the state directory uid for tests
	CARAPACE_TOOLTIP            = "CARAPACE_TOOLTIP"            // enable tooltip style
	CARAPACE_UNFILTERED         = "CARAPACE_UNFILTERED"         // skip the final filtering step
	CARAPACE_ZSH_STYLE_LIMIT    = "CARAPACE_ZSH_STYLE_LIMIT"    // max values to style in zsh
	CLICOLOR                    = "CLICOLOR"                    // disable color
	NO_COLOR                    = "NO_COLOR"                    // disable color
)

func ColorDisabled() bool {
	if v, ok := os.LookupEnv(CARAPACE_COLOR); ok { // TODO multiple modes
		return v == "0"
	}
	return getBool(NO_COLOR) || os.Getenv(CLICOLOR) == "0"
}

func Experimental() bool {
	return getBool(CARAPACE_EXPERIMENTAL)
}

func Lenient() bool {
	return getBool(CARAPACE_LENIENT)
}

func ZshStyleLimit() int {
	v := os.Getenv(CARAPACE_ZSH_STYLE_LIMIT)
	limit, err := strconv.Atoi(v)
	if err != nil {
		return 300
	}
	return limit
}

func Sandbox() (m *mock.Mock, err error) {
	sandbox := os.Getenv(CARAPACE_SANDBOX)
	if sandbox == "" || !isGoRun() {
		return nil, errors.New("no sandbox")
	}

	err = json.Unmarshal([]byte(sandbox), &m)
	return
}

func Log() bool {
	return getBool(CARAPACE_LOG)
}

// hiddenKeywords parses CARAPACE_HIDDEN as a comma-separated set of keywords
// (`hidden`, `carapace`, `dotfiles`).
func hiddenKeywords() map[string]bool {
	keywords := map[string]bool{}
	for keyword := range strings.SplitSeq(os.Getenv(CARAPACE_HIDDEN), ",") {
		switch keyword = strings.ToLower(strings.TrimSpace(keyword)); keyword {
		case "hidden", "carapace", "dotfiles":
			keywords[keyword] = true
		}
	}
	return keywords
}

// Hidden reports whether the given CARAPACE_HIDDEN keyword is enabled.
func Hidden(keyword string) bool {
	return hiddenKeywords()[keyword]
}

func CoverDir() string {
	return os.Getenv(CARAPACE_COVERDIR) // custom env for GOCOVERDIR so that it works together with `-coverprofile`
}

func isGoRun() bool {
	// go 1.24+: /home/rsteube/.cache/go-build/a7/a7883331b606dc3250005f1abdf4d17dea05c9eccf4ece0df5518311a118d211-d/example
	// go 1.23-: /tmp/go-build1035720725/b001/exe/example
	// windows:  C:\Users\<user>\AppData\Local\Temp\go-build...\b001\exe\example.exe
	return strings.Contains(filepath.ToSlash(os.Args[0]), "/go-build")
}

func Match() string { // see match.Match
	return os.Getenv(CARAPACE_MATCH)
}

func MergeFlags() (bool, bool) {
	if _, ok := os.LookupEnv(CARAPACE_MERGEFLAGS); !ok {
		return false, false
	}
	return getBool(CARAPACE_MERGEFLAGS), true
}

func Nospace() string {
	return os.Getenv(CARAPACE_NOSPACE)
}

func Tooltip() bool {
	return getBool(CARAPACE_TOOLTIP)
}

// Compline returns the command line passed by the calling shell.
func Compline() string {
	return os.Getenv(CARAPACE_COMPLINE)
}

// LookupCompline returns the command line passed by the calling shell,
// reporting whether it was set at all (even an empty one).
func LookupCompline() (string, bool) {
	return os.LookupEnv(CARAPACE_COMPLINE)
}

// Shell returns the calling shell for its consumers (compline
// patching, shell state actions).
func Shell() string {
	return os.Getenv(CARAPACE_SHELL)
}

// AssumeShell sets CARAPACE_SHELL to the given calling shell unless the
// override is already set. The completion entry point calls it with the
// shell the snippet invoked the command as, so consumers (compline
// patching, shell state actions) see the calling shell while an
// explicit CARAPACE_SHELL still takes precedence.
func AssumeShell(shell string) {
	if os.Getenv(CARAPACE_SHELL) == "" && shell != "" {
		_ = os.Setenv(CARAPACE_SHELL, shell)
	}
}

func Unfiltered() bool {
	return getBool(CARAPACE_UNFILTERED)
}

func getBool(s string) bool {
	switch os.Getenv(s) {
	case "true", "1":
		return true
	default:
		return false
	}
}

func DescriptionLength() int {
	if parsed, err := strconv.Atoi(os.Getenv(CARAPACE_DESCRIPTION_LENGTH)); err == nil && parsed > 0 {
		return parsed
	}
	return 80
}
