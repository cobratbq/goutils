// SPDX-License-Identifier: LGPL-3.0-only

// TODO consider providing option for adding terminal coloring. It would be nice to de-emphasize timestamp, emphasize log-level, and normalize at logged content. (os.Stdout.Fd() == 1, etc. Makes for easy testing if output is Std{Err,Out})
package log

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const defaultFlags = log.Ltime | log.LUTC | log.Lmicroseconds

const DebugLabel = "[debug] "
const DebugLabelColored = "\033[1;34m[debug]\033[0m "
const InfoLabel = " [info] "
const InfoLabelColored = " \033[1;37m[info]\033[0m "
const WarnLabel = " [warn] "
const WarnLabelColored = " \033[1;33m[warn]\033[0m "
const ErrorLabel = "[ERROR]"
const ErrorLabelColored = "\033[1;31m[ERROR]\033[0m "

var debuglog = log.New(os.Stderr, DebugLabelColored, defaultFlags)

const calldepth = 2

// Debug writes output to os.Stderr with prefix 'debug'.
func Debug(line string) {
	debuglog.Output(calldepth, line)
}

// Debugln writes a line to os.Stderr with prefix `debug`, then ends with newline.
func Debugln(args ...any) {
	debuglog.Output(calldepth, fmt.Sprintln(args...))
}

// numDigits returns number of digits in a uint decimal value.
// (NOTE: this is copied from builtin, to avoid import-cycle.)
func numDigits(v int) int {
	switch {
	case v < 10:
		return 1
	case v < 100:
		return 2
	case v < 1000:
		return 3
	case v < 10000:
		return 4
	case v < 100000:
		return 5
	case v < 1000000:
		return 6
	case v < 10000000:
		return 7
	case v < 100000000:
		return 8
	case v < 1000000000:
		return 9
	case v < 10000000000:
		return 10
	case v < 100000000000:
		return 11
	case v < 1000000000000:
		return 12
	case v < 10000000000000:
		return 13
	case v < 100000000000000:
		return 14
	case v < 1000000000000000:
		return 15
	case v < 10000000000000000:
		return 16
	case v < 100000000000000000:
		return 17
	case v < 1000000000000000000:
		return 18
	default:
		return 19
	}
}

// DebuglnSlice prints each entry in `data` on a new line. Every debug-line is prefixed with `prefix`.
func DebuglnSlice[T any](prefix string, data []T) {
	size := numDigits(len(data))
	for i, e := range data {
		debuglog.Output(calldepth, fmt.Sprintln(prefix, strings.Repeat(" ", size-numDigits(i)), i, "->", e))
	}
}

// DebuglnSliceAsString prints each entry in `data` on a new line. Every debug-line is prefixed with `prefix`.
// Each line of data (bytes), are printed as ANSI characters, thus converted to a string.
func DebuglnSliceAsString(prefix string, data [][]byte) {
	size := numDigits(len(data))
	for i, e := range data {
		debuglog.Output(calldepth, fmt.Sprintln(prefix, strings.Repeat(" ", size-numDigits(i)), i, "->", string(e)))
	}
}

// DebuglnMap prints each entry in `data` (every key in the map) on a new line. Every debug-line is prefixed
// with `prefix`.
func DebuglnMap[K comparable, V any](prefix string, data map[K]V) {
	for k, v := range data {
		debuglog.Output(calldepth, fmt.Sprintf("%v: %+v -> %+v", prefix, k, v))
	}
}

// Debugf writes a line to os.Stderr with prefix 'debug', using fmt formatting options.
func Debugf(format string, args ...any) {
	debuglog.Output(calldepth, fmt.Sprintf(format, args...))
}

// DebugReport logs a debug-level message in case the assertion does not hold.
func DebugReport(assert bool, format string, args ...any) {
	if !assert {
		debuglog.Output(calldepth, fmt.Sprintf("Failed assertion: "+format, args...))
	}
}

var infolog = log.New(os.Stderr, InfoLabelColored, defaultFlags)

// Info writes a line to os.Stderr with prefix 'info'.
func Info(line string) {
	infolog.Output(calldepth, line)
}

// Infoln writes a line to os.Stderr with prefix 'info', closing with newline.
func Infoln(args ...any) {
	infolog.Output(calldepth, fmt.Sprintln(args...))
}

// Info writes a line to os.Stderr with prefix 'info'.
func Infof(format string, args ...any) {
	infolog.Output(calldepth, fmt.Sprintf(format, args...))
}

var warnlog = log.New(os.Stderr, WarnLabelColored, defaultFlags)

// Warn writes a line to os.Stderr with prefix 'warn'.
func Warn(line string) {
	warnlog.Output(calldepth, line)
}

// Warnln writes a line to os.Stderr with prefix 'warn', closing with newline.
func Warnln(args ...any) {
	warnlog.Output(calldepth, fmt.Sprintln(args...))
}

// Warn writes a line to os.Stderr with prefix 'warn'.
func Warnf(format string, args ...any) {
	warnlog.Output(calldepth, fmt.Sprintf(format, args...))
}

// WarnOnError checks for non-nil error, then prints warning message followed by error-message.
func WarnOnError(err error, line string) {
	if err != nil {
		warnlog.Output(calldepth, line+" "+err.Error())
	}
}

var errorlog = log.New(os.Stderr, ErrorLabelColored, defaultFlags)

// Error writes a line to os.Stderr with prefix 'ERROR'.
func Error(line string) {
	errorlog.Output(calldepth, line)
}

// Errorln writes a line to os.Stderr with prefix 'ERROR', closing with newline.
func Errorln(args ...any) {
	errorlog.Output(calldepth, fmt.Sprintln(args...))
}

// Errorf writes a line to os.Stderr with prefix 'ERROR', using fmt formatting options.
func Errorf(format string, args ...any) {
	errorlog.Output(calldepth, fmt.Sprintf(format, args...))
}

func Flags() int {
	return debuglog.Flags()
}

func SetFlags(flags int) {
	debuglog.SetFlags(flags)
	infolog.SetFlags(flags)
	warnlog.SetFlags(flags)
	errorlog.SetFlags(flags)
}

func SetOutput(output io.Writer) {
	debuglog.SetOutput(output)
	infolog.SetOutput(output)
	warnlog.SetOutput(output)
	errorlog.SetOutput(output)
}
