package commands

import (
	"cmp"
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"

	"app/actions"
	"app/services"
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
	flags.StringVar(&m.mysqlDSN, "mysql-dsn", "", "v1 MySQL DSN (falls back to LEGACY_MYSQL_DSN)")
	flags.StringVar(&m.legacyAppKey, "legacy-app-key", "", "v1 Laravel APP_KEY (falls back to LEGACY_APP_KEY)")
	flags.StringVar(&m.hashidsSalt, "hashids-salt", "", "v1 HASHIDS_SALT (falls back to HASHIDS_SALT)")
	flags.IntVar(&m.hashidsLength, "hashids-length", 0, "v1 HASHIDS_LENGTH (falls back to HASHIDS_LENGTH or 21)")
	flags.StringVar(&m.adminUID, "admin-uid", "", "Initial global admin Twitch UID (falls back to ADMIN_UID)")
	flags.BoolVar(&m.dryRun, "dry-run", false, "Run migration inside a transaction and roll back without committing")
	flags.BoolVar(&m.truncate, "truncate", false, "Truncate target v2 tables before importing")
}

func (m *MigrateV1) Run(ctx context.Context, c *console.Console) error {
	cfg := services.From(ctx).Config

	dsn := cmp.Or(m.mysqlDSN, cfg.LegacyMySQLDSN)
	legacyKey := cmp.Or(m.legacyAppKey, cfg.LegacyAppKey)
	salt := cmp.Or(m.hashidsSalt, cfg.HashidsSalt)
	length := m.hashidsLength
	if length <= 0 {
		length = cfg.HashidsLength
	}
	if length <= 0 {
		length = legacyv1.DefaultHashidsLength
	}
	adminUID := cmp.Or(m.adminUID, cfg.AdminUID)

	snap, err := actions.LoadLegacyMySQLSnapshot(ctx, dsn)
	if err != nil {
		return err
	}

	report, err := actions.MigrateV1Snapshot(ctx, snap, actions.MigrateV1Options{
		LegacyAppKey:  legacyKey,
		HashidsSalt:   salt,
		HashidsLength: length,
		AdminUID:      adminUID,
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
