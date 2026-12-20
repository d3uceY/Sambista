package samba

import "context"

// Manager is the host-facing surface shared by the real server and demo data.
type Manager interface {
	Overview(context.Context) (Overview, error)
	Shares(context.Context) ([]Share, error)
	CreateShare(context.Context, ShareInput) ([]string, error)
	UpdateShare(context.Context, string, ShareInput) ([]string, error)
	DeleteShare(context.Context, string) ([]string, error)
	Users(context.Context) (UsersView, error)
	Groups(context.Context) ([]string, error)
	CreateUser(context.Context, string, string, bool) error
	SetPassword(context.Context, string, string) error
	SetUserEnabled(context.Context, string, bool) error
	DeleteUser(context.Context, string) error
	Activity(context.Context) (ActivityView, error)
	Resources(context.Context) (ResourceView, error)
	ResourcesSummary(context.Context) (ResourceView, error)
	DiskUsage(context.Context) (DiskView, error)
	MountedDisks(context.Context) (MountedDisksView, error)
	Browse(context.Context, string) (DirectoryView, error)
	MakeDirectory(context.Context, string, string) (string, error)
	StartBackup(context.Context, string, string) (BackupJob, error)
	BackupStatus(context.Context) (BackupStatusView, error)
	CancelBackup(context.Context) error
	TestConfig(context.Context) (ConfigCheck, error)
	Reload(context.Context) error
	Restart(context.Context) error
	SetBoot(context.Context, bool) error
	RestoreBackup(context.Context, string) ([]string, error)
}
