package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"sambista/internal/samba"
	"sambista/internal/version"
)

const defaultConfig = "/etc/samba/smb.conf"

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) == 0 {
		serve(nil)
		return
	}
	switch args[0] {
	case "serve":
		serve(args[1:])
	case "status":
		cmdStatus(args[1:])
	case "shares":
		cmdShares(args[1:])
	case "share":
		cmdShare(args[1:])
	case "users":
		cmdUsers(args[1:])
	case "user":
		cmdUser(args[1:])
	case "config":
		cmdConfig(args[1:])
	case "service":
		cmdService(args[1:])
	case "passwd":
		cmdPasswd(args[1:])
	case "version", "-v", "--version":
		fmt.Println("sambista " + version.Version)
	case "help", "-h", "--help":
		usage()
	default:
		if len(args[0]) > 0 && args[0][0] == '-' {
			serve(args)
			return
		}
		fmt.Fprintf(os.Stderr, "sambista: unknown command %q\n", args[0])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print("sambista - Samba control for one Linux server\n\n" +
		"Usage:\n" +
		"  sambista [serve] [--listen :8080] [--config PATH] [--state-dir DIR] [--demo]\n" +
		"  sambista status\n" +
		"  sambista shares\n" +
		"  sambista share add NAME --path PATH [options]\n" +
		"  sambista share rm NAME\n" +
		"  sambista users\n" +
		"  sambista user add NAME [--password-stdin] [--no-unix]\n" +
		"  sambista user passwd NAME\n" +
		"  sambista user disable|enable NAME\n" +
		"  sambista user rm NAME\n" +
		"  sambista config test\n" +
		"  sambista config backups\n" +
		"  sambista config restore NAME\n" +
		"  sambista service status|reload|restart|enable|disable\n" +
		"  sambista passwd\n" +
		"  sambista version\n")
}

func defaultStateDir() string {
	if os.Geteuid() == 0 {
		return "/var/lib/sambista"
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "sambista")
	}
	return ".sambista"
}

type commonFlags struct {
	config   *string
	stateDir *string
}

func addCommon(fs *flag.FlagSet) commonFlags {
	return commonFlags{
		config:   fs.String("config", defaultConfig, "smb.conf path"),
		stateDir: fs.String("state-dir", "", "state and backup directory"),
	}
}

func (c commonFlags) system() *samba.System {
	dir := *c.stateDir
	if dir == "" {
		dir = defaultStateDir()
	}
	return samba.NewSystem(*c.config, dir)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "sambista: "+err.Error())
	os.Exit(1)
}

func printWarnings(warnings []string) {
	for _, w := range warnings {
		switch {
		case strings.HasPrefix(w, "WARNING:"), strings.HasPrefix(w, "warning:"),
			strings.HasPrefix(w, "ERROR:"), strings.HasPrefix(w, "error:"):
			fmt.Fprintln(os.Stderr, w)
		default:
			fmt.Fprintln(os.Stderr, "warning: "+w)
		}
	}
}
