package carapace

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/carapace-sh/carapace/internal/env"
	"github.com/carapace-sh/carapace/internal/shell/zsh"
	"github.com/carapace-sh/carapace/pkg/execlog"
	"github.com/carapace-sh/carapace/pkg/util"
	"github.com/carapace-sh/carapace/third_party/github.com/drone/envsubst"
	"github.com/spf13/cobra"
)

// Context provides information during completion.
type Context struct {
	// Value contains the value currently being completed (or part of it during an ActionMultiParts).
	Value string
	// Args contains the positional arguments of current (sub)command (exclusive the one currently being completed).
	Args []string
	// Parts contains the splitted Value during an ActionMultiParts (exclusive the part currently being completed).
	Parts []string
	// Env contains environment variables for current context.
	Env []string
	// Dir contains the working directory for current context.
	Dir string

	mockedReplies map[string]string
	cmd           *cobra.Command // needed for ActionCobra
}

// NewContext creates a new context for given arguments.
func NewContext(args ...string) Context {
	if len(args) == 0 {
		args = append(args, "")
	}

	context := Context{
		Value: args[len(args)-1],
		Args:  args[:len(args)-1],
		Env:   os.Environ(),
	}

	if wd, err := os.Getwd(); err == nil {
		context.Dir = wd
	}

	if m, err := env.Sandbox(); err == nil {
		context.Dir = m.WorkDir()
		context.mockedReplies = m.Replies
	}
	return context
}

// LookupEnv retrieves the value of the environment variable named by the key.
func (c Context) LookupEnv(key string) (string, bool) {
	prefix := key + "="
	for i := len(c.Env) - 1; i >= 0; i-- {
		if env := c.Env[i]; strings.HasPrefix(env, prefix) {
			return strings.SplitN(env, "=", 2)[1], true
		}
	}
	return "", false
}

// Getenv retrieves the value of the environment variable named by the key.
func (c Context) Getenv(key string) string {
	v, _ := c.LookupEnv(key)
	return v
}

// Setenv sets the value of the environment variable named by the key.
func (c *Context) Setenv(key, value string) {
	if c.Env == nil {
		c.Env = []string{}
	}
	c.Env = append(c.Env, fmt.Sprintf("%v=%v", key, value))
}

// Envsubst replaces ${var} in the string based on environment variables in current context.
func (c Context) Envsubst(s string) (string, error) {
	return envsubst.Eval(s, c.Getenv)
}

// LookPath searches for an executable named file in the directories listed by
// the PATH environment variable as set in the context, following the
// semantics of exec.LookPath. If file is an explicit path (contains a path
// separator, or a drive name on Windows), it is tried directly and PATH is
// not consulted. On Windows, the file must have an extension named by the
// PATHEXT environment variable (.com, .exe, .bat or .cmd when unset), as with
// exec.LookPath, also for explicit paths. Relative PATH entries and explicit
// paths are resolved against the context's Dir and the result is made
// absolute where possible. If Dir is empty, relative paths are left as is and
// are thus resolved against the current directory of the process.
// Unlike exec.LookPath, the current directory is not probed implicitly (no
// ErrDot is reported).
// On Unix, executability is determined from permission bits rather than the
// effective access check performed by exec.LookPath.
func (c Context) LookPath(file string) (string, error) {
	if isExplicitPath(file) {
		path, err := c.findExecutable(file, c.pathExts())
		if err != nil {
			return "", &exec.Error{Name: file, Err: err}
		}
		return path, nil
	}

	exts := c.pathExts()
	for _, dir := range filepath.SplitList(c.Getenv("PATH")) {
		if dir == "" {
			if runtime.GOOS == "windows" { // consistent with PowerShell
				continue
			}
			dir = "." // Unix shell semantics: path element "" means "."
		}
		if !filepath.IsAbs(dir) {
			dir = c.absPath(dir)
		}
		if path, err := c.findExecutable(filepath.Join(dir, file), exts); err == nil {
			return path, nil
		}
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}

// isExplicitPath reports whether file is an explicit path that should be
// tried directly without consulting PATH. On Windows this also includes
// drive-relative names like "C:myapp".
func isExplicitPath(file string) bool {
	if runtime.GOOS == "windows" {
		return strings.ContainsAny(file, `:\/`)
	}
	return strings.Contains(file, "/")
}

// expandPathExts returns the candidates to check for file, expanding it with
// the extensions of PATHEXT on Windows, matching the behavior of exec.LookPath.
func expandPathExts(file string, exts []string) []string {
	if len(exts) == 0 {
		return []string{file}
	}
	candidates := make([]string, 0, len(exts)+1)
	if hasExt(file) {
		candidates = append(candidates, file)
	}
	for _, ext := range exts {
		candidates = append(candidates, file+ext)
	}
	return candidates
}

func hasExt(file string) bool {
	i := strings.LastIndex(file, ".")
	return i >= 0 && strings.LastIndexAny(file, `/\:`) < i
}

// checkExecutable reports whether the given path exists and is executable.
// Relative paths are resolved against the context's Dir.
func (c Context) checkExecutable(file string) error {
	d, err := os.Stat(c.absPath(file))
	if err != nil {
		return err
	}
	switch m := d.Mode(); {
	case m.IsDir():
		if runtime.GOOS == "windows" {
			return os.ErrPermission
		}
		return syscall.EISDIR
	case runtime.GOOS == "windows":
		return nil
	case m&0o111 != 0:
		return nil
	default:
		return os.ErrPermission
	}
}

// absPath resolves path against the context's Dir when it is relative.
// Windows drive-relative paths like "C:myapp" are resolved against the
// context's Dir when it is on the same volume, as they would otherwise be
// mangled by the join.
func (c Context) absPath(path string) string {
	if c.Dir == "" || filepath.IsAbs(path) {
		return path
	}
	if vol := filepath.VolumeName(path); vol != "" {
		if filepath.VolumeName(c.Dir) == vol {
			return filepath.Join(c.Dir, strings.TrimPrefix(path, vol))
		}
		return path
	}
	return filepath.Join(c.Dir, path)
}

// pathExts returns the Windows extensions to probe for executables,
// mirroring the PATHEXT handling of exec.LookPath.
func (c Context) pathExts() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	if v := c.Getenv("PATHEXT"); v != "" {
		var exts []string
		for _, ext := range strings.Split(strings.ToLower(v), ";") {
			if ext == "" {
				continue
			}
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			exts = append(exts, ext)
		}
		return exts
	}
	return []string{".com", ".exe", ".bat", ".cmd"}
}

// findExecutable returns the first candidate for file (expanded with the
// Windows PATHEXT extensions, as with exec.LookPath) that exists and is
// executable, resolved against the context's Dir.
func (c Context) findExecutable(file string, exts []string) (string, error) {
	var err error
	for _, candidate := range expandPathExts(file, exts) {
		if err = c.checkExecutable(candidate); err == nil {
			return c.absPath(candidate), nil
		}
	}
	if len(exts) > 0 {
		if hasExt(file) {
			// Match exec.LookPath: a name with an extension failing to resolve
			// reports a missing file rather than a failed search.
			return "", os.ErrNotExist
		}
		return "", exec.ErrNotFound
	}
	return "", err
}

// Command returns the Cmd struct to execute the named program with the given arguments.
// Env and Dir are set using the Context.
// See exec.Command for most details.
func (c Context) Command(name string, arg ...string) *execlog.Cmd {
	if c.mockedReplies != nil {
		if m, err := json.Marshal(append([]string{name}, arg...)); err == nil {
			if reply, exists := c.mockedReplies[string(m)]; exists {
				return execlog.Mock(reply)
			}
		}
	}

	cmd := execlog.Command(name, arg...)
	cmd.Env = c.Env
	cmd.Dir = c.Dir
	return cmd
}

func expandHome(s string) (string, error) {
	if strings.HasPrefix(s, "~") {
		if zsh.NamedDirectories.Matches(s) {
			return zsh.NamedDirectories.Replace(s), nil
		}

		name, rest, found := strings.Cut(s, "/") // name is "~" or "~user"
		switch {
		case name == "~": // current user's home
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			return filepath.ToSlash(home) + strings.TrimPrefix(s, name), nil

		case runtime.GOOS != "windows": // other user's home (~user, ~user/rest)
			if u, err := user.Lookup(strings.TrimPrefix(name, "~")); err == nil && u.HomeDir != "" {
				home := filepath.ToSlash(strings.TrimSuffix(u.HomeDir, "/"))
				if !found {
					return home, nil
				}
				return home + "/" + rest, nil
			}
		}
	}
	return s, nil
}

// Abs returns an absolute representation of path.
func (c Context) Abs(path string) (string, error) {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "~") && !util.HasVolumePrefix(path) { // path is relative
		switch c.Dir {
		case "":
			path = "./" + path
		default:
			path = c.Dir + "/" + path
		}
	}

	path, err := expandHome(path)
	if err != nil {
		return "", err
	}

	if len(path) == 2 && util.HasVolumePrefix(path) {
		path += "/" // prevent `C:` -> `C:./current/working/directory`
	}
	result, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	result = filepath.ToSlash(result)

	if strings.HasSuffix(path, "/") && !strings.HasSuffix(result, "/") {
		result += "/"
	} else if strings.HasSuffix(path, "/.") && !strings.HasSuffix(result, "/.") {
		result += "/."
	}
	return result, nil
}
