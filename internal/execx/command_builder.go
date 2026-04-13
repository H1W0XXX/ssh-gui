package execx

import "strings"

func JoinCommand(parts ...string) string {
	return strings.Join(parts, " ")
}
