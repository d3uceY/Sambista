package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"sambista/internal/samba"
	"sambista/internal/version"
	"sambista/internal/web"
)

func cmdStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	common := addCommon(fs)
	_ = fs.Parse(args)
	sys := common.system()
	ov, err := sys.Overview(context.Background())
	if err != nil {
		fatal(err)
	}
	addr := "-"
	if len(ov.Host.Addresses) > 0 {
		addr = ov.Host.Addresses[0]
	}
	cfg := "valid"
	if !ov.Config.Valid {
		cfg = "invalid"
	}
	fmt.Printf("Sambista  %s\n", version.Version)
	fmt.Printf("host      %s (%s)\n", ov.Host.Name, addr)
	fmt.Printf("samba     %s\n", ov.Host.Samba)
	fmt.Printf("smbd      %s\n", stateName(ov.Service.Smbd.State))
	fmt.Printf("nmbd      %s\n", stateName(ov.Service.Nmbd.State))
	fmt.Printf("boot      %s\n", bootState(ov.Service))
	fmt.Printf("config    %s (%s", ov.Config.Path, cfg)
	if len(ov.Config.Warnings) > 0 {
		fmt.Printf(", %d warning", len(ov.Config.Warnings))
		if len(ov.Config.Warnings) > 1 {
			fmt.Print("s")
		}
	}
	fmt.Println(")")
	fmt.Printf("shares    %d\n", ov.Counts.Shares)
	if !ov.Host.Root {
		fmt.Println("users     —")
		fmt.Println("sessions  —")
		return
	}
	fmt.Printf("users     %d\n", ov.Counts.Users)
	fmt.Printf("sessions  %d", ov.Counts.Sessions)
	if ov.Counts.OpenFiles > 0 || ov.Counts.Locks > 0 {
		fmt.Printf(" (%d open files, %d locks)", ov.Counts.OpenFiles, ov.Counts.Locks)
	}
	fmt.Println()
}

func cmdShares(args []string) {
	fs := flag.NewFlagSet("shares", flag.ExitOnError)
	common := addCommon(fs)
	_ = fs.Parse(args)
	sys := common.system()
	shares, err := sys.Shares(context.Background())
	if err != nil {
		fatal(err)
	}
	if len(shares) == 0 {
		fmt.Println("No shares.")
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tPATH\tACCESS\tFLAGS\tFOLDER")
	for _, s := range shares {
		access := s.ValidUsers
		if access == "" {
			access = "all users"
		}
		var flags []string
		if s.ReadOnly {
			flags = append(flags, "read-only")
		} else {
			flags = append(flags, "writable")
		}
		if s.GuestOK {
			flags = append(flags, "guest")
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", s.Name, s.Path, access, strings.Join(flags, ", "), folderLabel(s.Folder))
	}
	w.Flush()
}

func cmdShare(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "sambista share: add or rm")
		os.Exit(2)
	}
	switch args[0] {
	case "add":
		shareAdd(args[1:])
	case "rm", "remove", "delete":
		shareRemove(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "sambista share: unknown action %q\n", args[0])
		os.Exit(2)
	}
}

func shareAdd(args []string) {
	fs := flag.NewFlagSet("share add", flag.ExitOnError)
	common := addCommon(fs)
	path := fs.String("path", "", "directory to share")
	comment := fs.String("comment", "", "share description")
	browseable := fs.Bool("browseable", true, "list in the network browser")
	readOnly := fs.Bool("read-only", false, "deny writes")
	guest := fs.Bool("guest", false, "allow guest access")
	validUsers := fs.String("valid-users", "", "comma or space separated users and groups")
	writeList := fs.String("write-list", "", "users and groups allowed to write")
	createMask := fs.String("create-mask", "", "file mask, e.g. 0664")
	dirMask := fs.String("directory-mask", "", "directory mask, e.g. 0775")
	forceGroup := fs.String("force-group", "", "group for new files")
	createDir := fs.Bool("create-dir", false, "create the path if missing")
	owner := fs.String("owner", "", "folder owner; defaults to the only valid user")
	group := fs.String("group", "", "folder group")
	dirMode := fs.String("dir-mode", "0755", "folder mode")
	applyPerms := fs.Bool("apply-permissions", false, "apply owner and mode to an existing folder")
	name := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
	}
	_ = fs.Parse(args)
	if name == "" && fs.NArg() == 1 {
		name = fs.Arg(0)
	}
	if name == "" || *path == "" {
		fmt.Fprintln(os.Stderr, "usage: sambista share add NAME --path PATH [options]")
		os.Exit(2)
	}
	sys := common.system()
	in := samba.ShareInput{
		Name: name, Path: *path, Comment: *comment, Browseable: *browseable,
		ReadOnly: *readOnly, GuestOK: *guest, ValidUsers: *validUsers, WriteList: *writeList,
		CreateMask: *createMask, DirectoryMask: *dirMask, ForceGroup: *forceGroup, CreateDir: *createDir,
		Owner: *owner, Group: *group, DirMode: *dirMode, ApplyPerms: *applyPerms,
	}
	warnings, err := sys.CreateShare(context.Background(), in)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Share %s saved.\n", in.Name)
	printWarnings(warnings)
}

func shareRemove(args []string) {
	fs := flag.NewFlagSet("share rm", flag.ExitOnError)
	common := addCommon(fs)
	name := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
	}
	_ = fs.Parse(args)
	if name == "" && fs.NArg() == 1 {
		name = fs.Arg(0)
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "usage: sambista share rm NAME")
		os.Exit(2)
	}
	warnings, err := common.system().DeleteShare(context.Background(), name)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Share %s removed.\n", name)
	printWarnings(warnings)
}

func cmdUsers(args []string) {
	fs := flag.NewFlagSet("users", flag.ExitOnError)
	common := addCommon(fs)
	_ = fs.Parse(args)
	v, err := common.system().Users(context.Background())
	if err != nil {
		fatal(err)
	}
	if v.Notice != "" {
		fmt.Println(v.Notice)
		return
	}
	if len(v.Users) == 0 {
		fmt.Println("No Samba users.")
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATUS\tFULL NAME")
	for _, u := range v.Users {
		fmt.Fprintf(w, "%s\t%s\t%s\n", u.Name, u.Status, u.FullName)
	}
	w.Flush()
}

func cmdUser(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "sambista user: add, passwd, disable, enable or rm")
		os.Exit(2)
	}
	action := args[0]
	fs := flag.NewFlagSet("user "+action, flag.ExitOnError)
	common := addCommon(fs)
	passwordStdin := fs.Bool("password-stdin", false, "read the password from stdin")
	noUnix := fs.Bool("no-unix", false, "do not create a Linux account")
	rest := args[1:]
	name := ""
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		name, rest = rest[0], rest[1:]
	}
	_ = fs.Parse(rest)
	if name == "" && fs.NArg() == 1 {
		name = fs.Arg(0)
	}
	ctx := context.Background()
	sys := common.system()
	switch action {
	case "add":
		if name == "" {
			fmt.Fprintln(os.Stderr, "usage: sambista user add NAME [--password-stdin] [--no-unix]")
			os.Exit(2)
		}
		password, err := readPassword(*passwordStdin, true)
		if err != nil {
			fatal(err)
		}
		if err := sys.CreateUser(ctx, name, password, !*noUnix); err != nil {
			fatal(err)
		}
		fmt.Printf("User %s added.\n", name)
	case "passwd", "password":
		if name == "" {
			fmt.Fprintln(os.Stderr, "usage: sambista user passwd NAME [--password-stdin]")
			os.Exit(2)
		}
		password, err := readPassword(*passwordStdin, true)
		if err != nil {
			fatal(err)
		}
		if err := sys.SetPassword(ctx, name, password); err != nil {
			fatal(err)
		}
		fmt.Printf("Password changed for %s.\n", name)
	case "disable", "enable":
		if name == "" {
			fmt.Fprintf(os.Stderr, "usage: sambista user %s NAME\n", action)
			os.Exit(2)
		}
		if err := sys.SetUserEnabled(ctx, name, action == "enable"); err != nil {
			fatal(err)
		}
		fmt.Printf("User %s %sd.\n", name, action)
	case "rm", "remove", "delete":
		if name == "" {
			fmt.Fprintln(os.Stderr, "usage: sambista user rm NAME")
			os.Exit(2)
		}
		if err := sys.DeleteUser(ctx, name); err != nil {
			fatal(err)
		}
		fmt.Printf("Samba access removed for %s. The Linux account stays.\n", name)
	default:
		fmt.Fprintf(os.Stderr, "sambista user: unknown action %q\n", action)
		os.Exit(2)
	}
}

func cmdConfig(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sambista config test|backups|restore NAME")
		os.Exit(2)
	}
	action := args[0]
	fs := flag.NewFlagSet("config "+action, flag.ExitOnError)
	common := addCommon(fs)
	rest := args[1:]
	name := ""
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		name, rest = rest[0], rest[1:]
	}
	_ = fs.Parse(rest)
	if name == "" && fs.NArg() == 1 {
		name = fs.Arg(0)
	}
	sys := common.system()
	switch action {
	case "test":
		check, err := sys.TestConfig(context.Background())
		if err != nil {
			fatal(err)
		}
		if check.Valid {
			fmt.Println("Config valid.")
		} else {
			fmt.Println("Config invalid.")
		}
		for _, w := range check.Warnings {
			fmt.Println("  " + w)
		}
		if !check.Valid {
			os.Exit(1)
		}
	case "backups":
		backups, err := sys.Backups(context.Background())
		if err != nil {
			fatal(err)
		}
		if len(backups) == 0 {
			fmt.Println("No backups.")
			return
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tSIZE\tMODIFIED")
		for _, b := range backups {
			fmt.Fprintf(w, "%s\t%s\t%s\n", b.Name, humanSize(b.Size), b.Modified.Format("2006-01-02 15:04"))
		}
		w.Flush()
	case "restore":
		if name == "" {
			fmt.Fprintln(os.Stderr, "usage: sambista config restore NAME")
			os.Exit(2)
		}
		warnings, err := sys.RestoreBackup(context.Background(), name)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("Config restored from %s.\n", name)
		printWarnings(warnings)
	default:
		fmt.Fprintf(os.Stderr, "sambista config: unknown action %q\n", action)
		os.Exit(2)
	}
}

func cmdService(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sambista service status|reload|restart|enable|disable")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("service", flag.ExitOnError)
	common := addCommon(fs)
	_ = fs.Parse(args[1:])
	sys := common.system()
	switch args[0] {
	case "status":
		svc := sys.ServiceStatus(context.Background())
		fmt.Printf("smbd %s (boot %s)\n", stateName(svc.Smbd.State), enabledName(svc.Smbd.Enabled))
		fmt.Printf("nmbd %s (boot %s)\n", stateName(svc.Nmbd.State), enabledName(svc.Nmbd.Enabled))
		if svc.Version != "" {
			fmt.Printf("samba %s\n", svc.Version)
		}
	case "reload":
		if err := sys.Reload(context.Background()); err != nil {
			fatal(err)
		}
		fmt.Println("Samba reloaded.")
	case "restart":
		if err := sys.Restart(context.Background()); err != nil {
			fatal(err)
		}
		fmt.Println("Samba restarted.")
	case "enable", "disable":
		enabled := args[0] == "enable"
		if err := sys.SetBoot(context.Background(), enabled); err != nil {
			fatal(err)
		}
		if enabled {
			fmt.Println("Samba enabled at boot.")
		} else {
			fmt.Println("Samba disabled at boot.")
		}
	default:
		fmt.Fprintf(os.Stderr, "sambista service: unknown action %q\n", args[0])
		os.Exit(2)
	}
}

func cmdPasswd(args []string) {
	fs := flag.NewFlagSet("passwd", flag.ExitOnError)
	common := addCommon(fs)
	_ = fs.Parse(args)
	dir := *common.stateDir
	if dir == "" {
		dir = defaultStateDir()
	}
	password, err := web.ResetPassword(filepath.Join(dir, "state.json"))
	if err != nil {
		fatal(err)
	}
	fmt.Printf("Admin password: %s\n", password)
}

func stateName(state string) string {
	if state == "" {
		return "unknown"
	}
	return state
}

func enabledName(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

func bootState(svc samba.Service) string {
	if svc.Smbd.Enabled && svc.Nmbd.Enabled {
		return "enabled"
	}
	if svc.Smbd.Enabled || svc.Nmbd.Enabled {
		return "partial"
	}
	return "disabled"
}

func folderLabel(f samba.FolderInfo) string {
	if !f.Exists {
		return "missing"
	}
	switch {
	case f.Owner != "" && f.Group != "":
		return f.Owner + ":" + f.Group + " " + f.Mode
	case f.Owner != "":
		return f.Owner + " " + f.Mode
	case f.Group != "":
		return ":" + f.Group + " " + f.Mode
	default:
		return f.Mode
	}
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
