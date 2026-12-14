package samba

import (
	"os"
	"strings"
	"unicode"
)

// osRelease is the small subset of /etc/os-release that the UI needs.
type osRelease struct {
	ID         string
	Name       string
	PrettyName string
	VersionID  string
	Variant    string
	VariantID  string
	IDLike     string
}

func readOSRelease() osRelease {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		if b, err := os.ReadFile(path); err == nil {
			return parseOSRelease(string(b))
		}
	}
	if b, err := os.ReadFile("/etc/lsb-release"); err == nil {
		return parseLSBRelease(string(b))
	}
	return osRelease{}
}

func parseOSRelease(text string) osRelease {
	values := parseReleaseValues(text)
	return osRelease{
		ID:         strings.TrimSpace(values["ID"]),
		Name:       strings.TrimSpace(values["NAME"]),
		PrettyName: strings.TrimSpace(values["PRETTY_NAME"]),
		VersionID:  strings.TrimSpace(values["VERSION_ID"]),
		Variant:    strings.TrimSpace(values["VARIANT"]),
		VariantID:  strings.TrimSpace(values["VARIANT_ID"]),
		IDLike:     strings.TrimSpace(values["ID_LIKE"]),
	}
}

func parseLSBRelease(text string) osRelease {
	values := parseReleaseValues(text)
	return osRelease{
		ID:         strings.TrimSpace(values["DISTRIB_ID"]),
		Name:       strings.TrimSpace(values["DISTRIB_ID"]),
		PrettyName: strings.TrimSpace(values["DISTRIB_DESCRIPTION"]),
		VersionID:  strings.TrimSpace(values["DISTRIB_RELEASE"]),
	}
}

func parseReleaseValues(text string) map[string]string {
	values := make(map[string]string)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
				value = strings.ReplaceAll(value, "\\\"", "\"")
				value = strings.ReplaceAll(value, "\\\\", "\\")
			}
		}
		values[key] = value
	}
	return values
}

func osDisplayName(info osRelease) string {
	if info.PrettyName != "" {
		return info.PrettyName
	}
	name := info.Name
	if name == "" {
		name = info.ID
	}
	if name == "" {
		return "Linux"
	}
	if info.VersionID != "" && !strings.Contains(name, info.VersionID) {
		return name + " " + info.VersionID
	}
	return name
}

// distroLogos are the marks embedded under web/distros. The default linux mark
// is used whenever the release cannot be matched.
var distroLogos = []string{
	"almalinux", "alpinelinux", "archlinux", "artixlinux", "asahilinux",
	"cachyos", "centos", "debian", "deepin", "devuan", "elementary",
	"endeavouros", "fedora", "garudalinux", "gentoo", "kalilinux", "kdeneon",
	"kubuntu", "linux", "linuxmint", "lubuntu", "manjaro", "mxlinux", "nixos",
	"nobaralinux", "opensuse", "openwrt", "parrotsecurity", "popos", "qubesos",
	"raspberrypi", "redhat", "rockylinux", "slackware", "solus", "suse",
	"tails", "ubuntu", "ubuntumate", "voidlinux", "xubuntu", "zorin",
}

var distroLogoByID = map[string]string{
	"alma":                "almalinux",
	"almalinux":           "almalinux",
	"alpine":              "alpinelinux",
	"alpinelinux":         "alpinelinux",
	"arch":                "archlinux",
	"archlinux":           "archlinux",
	"artix":               "artixlinux",
	"artixlinux":          "artixlinux",
	"asahi":               "asahilinux",
	"asahilinux":          "asahilinux",
	"cachyos":             "cachyos",
	"centos":              "centos",
	"debian":              "debian",
	"deepin":              "deepin",
	"devuan":              "devuan",
	"elementary":          "elementary",
	"endeavouros":         "endeavouros",
	"fedora":              "fedora",
	"garuda":              "garudalinux",
	"garudalinux":         "garudalinux",
	"gentoo":              "gentoo",
	"kali":                "kalilinux",
	"kalilinux":           "kalilinux",
	"kde-neon":            "kdeneon",
	"kdeneon":             "kdeneon",
	"neon":                "kdeneon",
	"kubuntu":             "kubuntu",
	"linux":               "linux",
	"linuxmint":           "linuxmint",
	"lubuntu":             "lubuntu",
	"manjaro":             "manjaro",
	"mx":                  "mxlinux",
	"mxlinux":             "mxlinux",
	"nixos":               "nixos",
	"nobara":              "nobaralinux",
	"nobaralinux":         "nobaralinux",
	"opensuse":            "opensuse",
	"opensuse-leap":       "opensuse",
	"opensuse-tumbleweed": "opensuse",
	"opensuse-microos":    "opensuse",
	"openwrt":             "openwrt",
	"parrot":              "parrotsecurity",
	"parrotsecurity":      "parrotsecurity",
	"pop":                 "popos",
	"popos":               "popos",
	"qubes":               "qubesos",
	"qubesos":             "qubesos",
	"raspbian":            "raspberrypi",
	"raspberrypi":         "raspberrypi",
	"raspberrypios":       "raspberrypi",
	"redhat":              "redhat",
	"rhel":                "redhat",
	"rocky":               "rockylinux",
	"rockylinux":          "rockylinux",
	"slackware":           "slackware",
	"solus":               "solus",
	"sles":                "suse",
	"suse":                "suse",
	"tails":               "tails",
	"ubuntu":              "ubuntu",
	"ubuntu-mate":         "ubuntumate",
	"ubuntumate":          "ubuntumate",
	"void":                "voidlinux",
	"voidlinux":           "voidlinux",
	"xubuntu":             "xubuntu",
	"zorin":               "zorin",
}

// distroLogoAliases cover names that do not contain the Simple Icons slug.
var distroLogoAliases = []struct {
	needle string
	slug   string
}{
	{"kali", "kalilinux"},
	{"parrot", "parrotsecurity"},
	{"raspbian", "raspberrypi"},
}

func normalizeDistroText(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case unicode.IsLetter(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// distroLogo matches the release display fields first, which is how Ubuntu
// flavours are told apart, then falls back to the machine-readable ID. An
// unknown distribution gets the default Linux mark.
func distroLogo(info osRelease) string {
	display := normalizeDistroText(strings.Join([]string{
		info.Name, info.PrettyName, info.Variant, info.VariantID,
	}, " "))
	best, bestLen := "", 0
	for _, slug := range distroLogos {
		if slug == "linux" {
			continue
		}
		if len(slug) > bestLen && strings.Contains(display, slug) {
			best, bestLen = slug, len(slug)
		}
	}
	for _, alias := range distroLogoAliases {
		if len(alias.needle) > bestLen && strings.Contains(display, alias.needle) {
			best, bestLen = alias.slug, len(alias.needle)
		}
	}
	if best != "" {
		return best
	}
	if slug, ok := distroLogoByID[normalizeDistroText(info.ID)]; ok {
		return slug
	}
	return "linux"
}
