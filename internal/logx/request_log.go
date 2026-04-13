package logx

import "log"

func Requestf(format string, args ...any) {
	log.Printf(format, args...)
}
