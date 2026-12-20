package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"

	"app/actions"
	"app/support/legacyv1"
)

type MigrateV1 struct {
	mysqlDSN      string
	legacyAppKey  string
	hashidsSalt   string
	hashidsLength int
	adminUID      string
	dryRun        bool
	truncate      bool
}

func (*MigrateV1) Name() string { return "migrate-v1" }
func (*MigrateV1) Description() string {
	return "Migrate data from a v1 Laravel MySQL database into Sublist v2 PostgreSQL"
}

func (m *MigrateV1) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.mysqlDSN, "mysql-dsn", "", "v1 MySQL DSN (required)")
	flags.StringVar(&m.legacyAppKey, "legacy-app-key", "", "v1 Laravel APP_KEY for decrypting OAuth tokens")
	flags.StringVar(&m.hashidsSalt, "hashids-salt", "", "v1 Hashids salt for preserving legacy channel links (required)")
	flags.IntVar(&m.hashidsLength, "hashids-length", 0, "v1 Hashids minimum length (default 21)")
	flags.StringVar(&m.adminUID, "admin-uid", "", "Optional Twitch UID to grant global admin role during migration")
	flags.BoolVar(&m.dryRun, "dry-run", false, "Run migration inside a transaction and roll back without committing")
	flags.BoolVar(&m.truncate, "truncate", false, "Truncate target v2 tables before importing")
}

func (m *MigrateV1) Run(ctx context.Context, c *console.Console) error {
	length := m.hashidsLength
	if length <= 0 {
		length = legacyv1.DefaultHashidsLength
	}

	snap, err := actions.LoadLegacyMySQLSnapshot(ctx, m.mysqlDSN)
	if err != nil {
		return err
	}

	report, err := actions.MigrateV1Snapshot(ctx, snap, actions.MigrateV1Options{
		LegacyAppKey:  m.legacyAppKey,
		HashidsSalt:   m.hashidsSalt,
		HashidsLength: length,
		AdminUID:      m.adminUID,
		DryRun:        m.dryRun,
		Truncate:      m.truncate,
	})
	if err != nil {
		return err
	}

	for _, warning := range report.Warnings {
		c.Warnf("warning: %s", warning)
	}

	mode := "COMMITTED"
	if report.DryRun {
		mode = "DRY RUN (rolled back)"
	}
	c.Successf(
		"[%s] twitch_users=%d channels=%d channel_members=%d minecraft_users=%d steam_users=%d patreon_users=%d list_entries=%d request_stats=%d request_stats_hourly=%d warnings=%d",
		mode,
		report.TwitchUsers,
		report.Channels,
		report.ChannelMembers,
		report.MinecraftUsers,
		report.SteamUsers,
		report.PatreonUsers,
		report.ListEntries,
		report.RequestStats,
		report.RequestStatHourly,
		len(report.Warnings),
	)

	if report.DryRun {
		c.Line(fmt.Sprintf("Dry run complete (%d warnings).", len(report.Warnings)))
	}

	return nil
}
