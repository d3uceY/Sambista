package samba

import "strings"

// defaultOwner returns the only plain user in valid users, if there is exactly one.
// Groups, domain names and multi-user lists are left alone.
func defaultOwner(validUsers string) string {
	parts := strings.FieldsFunc(validUsers, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
	if len(parts) != 1 {
		return ""
	}
	name := parts[0]
	if strings.HasPrefix(name, "@") || strings.HasPrefix(name, "+") || !unixNameRE.MatchString(name) {
		return ""
	}
	return name
}
