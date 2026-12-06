package cli

import "runtime"

// shellArgs returns the command and arguments used to run a shell command on
// the given operating system. Windows uses cmd /C; the other targets use a
// POSIX shell.
func shellArgs(goos, command string) []string {
	if goos == "windows" {
		return []string{"cmd", "/C", command}
	}
	return []string{"sh", "-c", command}
}

// shellArgsForCurrentOS is the runtime-bound form used by CLI commands.
func shellArgsForCurrentOS(command string) []string {
	return shellArgs(runtime.GOOS, command)
}
