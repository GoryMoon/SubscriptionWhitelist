package feature_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/support/legacyv1"
	"app/tests"
)

const (
	migrateTestLegacyKey   = "base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s="
	migrateTestHashidsSalt = "sublist-test-salt"
	migrateTestHashidsLen  = 21

	migrateGoldenEncTwitchAccess  = "eyJpdiI6IkZqSldyMW1GSUlkMlZtWGVrWUVFMkE9PSIsInZhbHVlIjoiYUZVeUtMY0dYeXgyLzhKTUt1Nm40YkZrWnliL0UzTXhlUFRNWE9MRjZmYz0iLCJtYWMiOiJmZTIzYzM5NDI2YTNhNjczNzExMTg2ZmVjMmE0YTY3ZmI1YjZlMzU4YjRjOWJlNDE3YmQ3MjRkNzM4MTM5M2VjIiwidGFnIjoiIn0="
	migrateGoldenEncPatreonAccess = "eyJpdiI6ImoxVm04aDJFVy9saERHcVJkMkgxOWc9PSIsInZhbHVlIjoiSEN6cXpPb1NaNTNvMXF4UTljLzZza0NJWW84Y1JiUzVWb1VFclVmL3IxRT0iLCJtYWMiOiJiZGJjMTMxZDkxZTEyNzcxZmEzNDk2Y2IwZjc4NDM5OGI1NGY2ZjgzOWUwNTQ1NGU1NjRiMDk0YzM4NjgyZWQwIiwidGFnIjoiIn0="
)

func sampleLegacySnapshot() *actions.LegacySnapshot {
	t1 := time.Date(2026, 12, 18, 10, 15, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 18, 10, 45, 0, 0, time.UTC)

	return &actions.LegacySnapshot{
		Channels: []actions.LegacyChannel{
			{
				ID:             42,
				Enabled:        true,
				ValidPlans:     sql.NullString{String: `["Prime","1000","2000"]`, Valid: true},
				Sync:           true,
				SyncOption:     "1day",
				WhitelistDirty: false,
				Requests:       123,
				CreatedAt:      sql.NullTime{Time: t1, Valid: true},
				UpdatedAt:      sql.NullTime{Time: t2, Valid: true},
			},
		},
		TwitchUsers: []actions.LegacyTwitchUser{
			{
				ID:              10,
				UID:             "999001",
				Name:            "streamer",
				DisplayName:     "Streamer",
				BroadcasterType: "partner",
				AccessToken:     sql.NullString{String: migrateGoldenEncTwitchAccess, Valid: true},
				RefreshToken:    sql.NullString{String: "corrupted-legacy-token", Valid: true},
				ChannelID:       sql.NullInt64{Int64: 42, Valid: true},
				CreatedAt:       sql.NullTime{Time: t1, Valid: true},
				UpdatedAt:       sql.NullTime{Time: t2, Valid: true},
			},
			{
				ID:              11,
				UID:             "999002",
				Name:            "viewer",
				DisplayName:     "Viewer",
				BroadcasterType: "",
				AccessToken:     sql.NullString{String: migrateGoldenEncTwitchAccess, Valid: true},
				CreatedAt:       sql.NullTime{Time: t1, Valid: true},
				UpdatedAt:       sql.NullTime{Time: t2, Valid: true},
			},
		},
		MinecraftUsers: []actions.LegacyMinecraftUser{
			{ID: 50, UUID: "069a79f444e94726a5befca90e38aaf5", Username: "OldName", CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t1, Valid: true}},
			{ID: 51, UUID: "069A79F444E94726A5BEFCA90E38AAF5", Username: "Notch", CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t2, Valid: true}},
		},
		SteamUsers: []actions.LegacySteamUser{
			{ID: 60, SteamID: "76561198000000001", Name: "ViewerSteam", ProfileURL: "https://steamcommunity.com/id/viewer/", UserID: 11, CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t2, Valid: true}},
		},
		PatreonUsers: []actions.LegacyPatreonUser{
			{
				ID:           70,
				PatreonID:    "pat-123",
				Vanity:       sql.NullString{String: "streamer", Valid: true},
				AccessToken:  sql.NullString{String: migrateGoldenEncPatreonAccess, Valid: true},
				RefreshToken: sql.NullString{String: migrateGoldenEncPatreonAccess, Valid: true},
				UserID:       10,
				CreatedAt:    sql.NullTime{Time: t1, Valid: true},
				UpdatedAt:    sql.NullTime{Time: t2, Valid: true},
			},
		},
		Whitelists: []actions.LegacyWhitelist{
			{ID: 100, Username: "dup_user", Valid: false, ChannelID: 42, CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t1, Valid: true}},
			{ID: 101, Username: "dup_user", Valid: true, UserID: sql.NullInt64{Int64: 11, Valid: true}, ChannelID: 42, MinecraftID: sql.NullInt64{Int64: 50, Valid: true}, SteamID: sql.NullInt64{Int64: 60, Valid: true}, CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t2, Valid: true}},
		},
		RequestStats: []actions.LegacyRequestStat{
			{ID: 200, ChannelID: 42, Agent: sql.NullString{String: "Minecraft/1.21", Valid: true}, IP: sql.NullString{String: "198.51.100.1", Valid: true}, CreatedAt: sql.NullTime{Time: t1, Valid: true}, UpdatedAt: sql.NullTime{Time: t1, Valid: true}},
			{ID: 201, ChannelID: 42, Agent: sql.NullString{String: "Minecraft/1.21", Valid: true}, IP: sql.NullString{String: "198.51.100.2", Valid: true}, CreatedAt: sql.NullTime{Time: t2, Valid: true}, UpdatedAt: sql.NullTime{Time: t2, Valid: true}},
		},
	}
}

func TestMigrateV1SnapshotPreservesIDsDecryptsTokensAndDeduplicates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	snap := sampleLegacySnapshot()
	opts := actions.MigrateV1Options{
		LegacyAppKey:  migrateTestLegacyKey,
		HashidsSalt:   migrateTestHashidsSalt,
		HashidsLength: migrateTestHashidsLen,
		AdminUID:      "999001",
	}

	// Dry run must leave target tables empty.
	dryOpts := opts
	dryOpts.DryRun = true
	dryReport, err := actions.MigrateV1Snapshot(ctx, snap, dryOpts)
	if err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	if !dryReport.DryRun || dryReport.Channels != 1 || dryReport.ListEntries != 1 {
		t.Fatalf("unexpected dry run report: %+v", dryReport)
	}
	client.AssertDatabaseEmpty("channels")
	client.AssertDatabaseEmpty("twitch_users")

	// Commit migration.
	report, err := actions.MigrateV1Snapshot(ctx, snap, opts)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}
	if report.MinecraftUsers != 1 || report.ListEntries != 1 || report.RequestStatHourly != 1 {
		t.Errorf("unexpected report counts: %+v", report)
	}
	if len(report.Warnings) == 0 {
		t.Error("expected warnings for corrupted token and deduplicated rows")
	}

	// Non-empty DB must refuse re-run without --truncate.
	if _, err := actions.MigrateV1Snapshot(ctx, snap, opts); err == nil {
		t.Error("expected error when migrating into non-empty DB without --truncate")
	}

	// Verify preserved IDs, admin bootstrap, decrypted tokens, and token_valid fallback.
	streamer, err := model.Find[models.TwitchUser](ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !streamer.IsAdmin() {
		t.Error("expected ADMIN_UID user to be promoted to admin")
	}
	if streamer.AccessToken == nil || streamer.AccessToken.Value != "oauth_tok_123" {
		t.Errorf("streamer access token = %v, want oauth_tok_123", streamer.AccessToken)
	}
	if streamer.RefreshToken != nil {
		t.Errorf("expected corrupted refresh token to be cleared, got %v", streamer.RefreshToken)
	}

	ch, err := model.Find[models.Channel](ctx, 42)
	if err != nil {
		t.Fatal(err)
	}
	wantHash, _ := legacyv1.EncodeHashId(migrateTestHashidsSalt, migrateTestHashidsLen, 42)
	if ch.LegacyHashid == nil || *ch.LegacyHashid != wantHash {
		t.Errorf("channel legacy_hashid = %v, want %q", ch.LegacyHashid, wantHash)
	}
	if ch.TokenValid {
		t.Error("expected channel token_valid=false because owner's refresh token failed decryption")
	}
	if ch.OwnerUserID == nil || *ch.OwnerUserID != 10 {
		t.Errorf("channel owner_user_id = %v, want 10", ch.OwnerUserID)
	}
	if ch.SyncOption != models.SyncOptionDaily {
		t.Errorf("channel sync_option = %q, want %q", ch.SyncOption, models.SyncOptionDaily)
	}
	if ch.ValidPlans == nil || len(ch.ValidPlans.V) != 2 || ch.ValidPlans.V[0] != models.SubTier1 || ch.ValidPlans.V[1] != models.SubTier2 {
		t.Errorf("channel valid_plans = %+v, want [1000 2000]", ch.ValidPlans)
	}

	client.AssertDatabaseHas("channel_members", db.Values{"channel_id": 42, "user_id": 10, "role": "owner"})

	entry, err := model.Find[models.ListEntry](ctx, 101)
	if err != nil {
		t.Fatal(err)
	}
	if entry.MinecraftID == nil || *entry.MinecraftID != 51 {
		t.Errorf("expected deduplicated minecraft_id remapped to 51, got %v", entry.MinecraftID)
	}
	mc, err := model.Find[models.MinecraftUser](ctx, 51)
	if err != nil {
		t.Fatal(err)
	}
	if mc.UUID != "069a79f4-44e9-4726-a5be-fca90e38aaf5" {
		t.Errorf("minecraft_user 51 uuid = %q, want hyphenated UUID", mc.UUID)
	}
	if entry.SteamID == nil || *entry.SteamID != 60 {
		t.Errorf("expected steam_id 60, got %v", entry.SteamID)
	}

	patreon, err := model.Find[models.PatreonUser](ctx, 70)
	if err != nil {
		t.Fatal(err)
	}
	if patreon.AccessToken == nil || patreon.AccessToken.Value != "tok;\"s:5:\"fake\";ü" {
		t.Errorf("patreon access token = %v", patreon.AccessToken)
	}

	client.AssertDatabaseHas("request_stats_hourly", db.Values{"channel_id": 42, "endpoint_group": "legacy", "hits": 2})

	// Sequence must be reset past max(id) so subsequent inserts succeed.
	nextUser := models.TwitchUser{UID: "999999", Name: "newuser", DisplayName: "NewUser", Role: models.GlobalRoleUser, Scopes: db.NewJSON([]string{})}
	if err := model.Create(ctx, &nextUser); err != nil {
		t.Fatalf("create after migration failed (sequence reset?): %v", err)
	}
	if nextUser.ID <= 11 {
		t.Errorf("expected next twitch_user id > 11, got %d", nextUser.ID)
	}

	// Re-run with --truncate must succeed cleanly.
	truncOpts := opts
	truncOpts.Truncate = true
	if _, err := actions.MigrateV1Snapshot(ctx, snap, truncOpts); err != nil {
		t.Fatalf("truncate re-migration failed: %v", err)
	}
}

func TestMigrateV1CommandFromMySQL8(t *testing.T) {
	dsn := os.Getenv("TEST_LEGACY_MYSQL_DSN")
	if dsn == "" {
		dsn = "whitelist:secret@tcp(127.0.0.1:33060)/whitelist_v1?parseTime=true&multiStatements=true"
	}

	mysqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Skipf("mysql unavailable: %v", err)
	}
	defer mysqlDB.Close()

	pingCtx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := mysqlDB.PingContext(pingCtx); err != nil {
		t.Skipf("legacy mysql container not running (%s): %v", dsn, err)
	}

	setupSQL := `
		DROP TABLE IF EXISTS request_stats, whitelists, patreon_users, steam_users, minecraft_users, twitch_users, channels;
		CREATE TABLE channels (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			enabled TINYINT(1) NOT NULL DEFAULT 0,
			valid_plans JSON NULL,
			sync TINYINT(1) NOT NULL DEFAULT 0,
			sync_option VARCHAR(255) NOT NULL DEFAULT '7day',
			whitelist_dirty TINYINT(1) NOT NULL DEFAULT 1,
			requests BIGINT UNSIGNED NOT NULL DEFAULT 0,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE twitch_users (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			uid VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			display_name VARCHAR(255) NOT NULL,
			broadcaster_type VARCHAR(255) NOT NULL,
			access_token VARCHAR(500) NULL,
			refresh_token VARCHAR(500) NULL,
			channel_id BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE minecraft_users (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			uuid CHAR(36) NOT NULL,
			username VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE steam_users (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			steam_id VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			profile_url VARCHAR(255) NOT NULL,
			user_id BIGINT UNSIGNED NOT NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE patreon_users (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			patreon_id VARCHAR(255) NOT NULL,
			vanity VARCHAR(255) NULL,
			url VARCHAR(255) NULL,
			campaign_id VARCHAR(255) NULL,
			access_token VARCHAR(500) NOT NULL,
			refresh_token VARCHAR(500) NOT NULL,
			user_id BIGINT UNSIGNED NOT NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE whitelists (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(255) NOT NULL,
			valid TINYINT(1) NOT NULL DEFAULT 1,
			user_id BIGINT UNSIGNED NULL,
			channel_id BIGINT UNSIGNED NOT NULL,
			minecraft_id BIGINT UNSIGNED NULL,
			steam_id BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
		CREATE TABLE request_stats (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			channel_id BIGINT UNSIGNED NOT NULL,
			agent TEXT NULL,
			ip VARCHAR(64) NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL
		);
	`
	if _, err := mysqlDB.ExecContext(t.Context(), setupSQL); err != nil {
		t.Fatalf("setup legacy mysql schema: %v", err)
	}

	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	if _, err := mysqlDB.ExecContext(t.Context(), `INSERT INTO channels (id, enabled, valid_plans, sync, sync_option, whitelist_dirty, requests, created_at, updated_at) VALUES (42, 1, '["1000","Prime"]', 1, '1day', 0, 55, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := mysqlDB.ExecContext(t.Context(), `INSERT INTO twitch_users (id, uid, name, display_name, broadcaster_type, access_token, refresh_token, channel_id, created_at, updated_at) VALUES (1, '777', 'gorymoon', 'GoryMoon', 'partner', ?, ?, 42, ?, ?)`, migrateGoldenEncTwitchAccess, migrateGoldenEncTwitchAccess, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := mysqlDB.ExecContext(t.Context(), `INSERT INTO minecraft_users (id, uuid, username, created_at, updated_at) VALUES (5, '069a79f444e94726a5befca90e38aaf5', 'Notch', ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := mysqlDB.ExecContext(t.Context(), `INSERT INTO whitelists (id, username, valid, user_id, channel_id, minecraft_id, steam_id, created_at, updated_at) VALUES (9, 'Notch', 1, 1, 42, 5, NULL, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := mysqlDB.ExecContext(t.Context(), `INSERT INTO request_stats (id, channel_id, agent, ip, created_at, updated_at) VALUES (3, 42, 'TestAgent', '203.0.113.5', ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t)
	client.CommandArgs([]string{
		"migrate-v1",
		"--mysql-dsn", dsn,
		"--legacy-app-key", migrateTestLegacyKey,
		"--hashids-salt", migrateTestHashidsSalt,
		"--hashids-length", "21",
		"--admin-uid", "777",
	}).AssertSuccessful().AssertErrorOutputContains("[COMMITTED]")

	client.AssertDatabaseHas("twitch_users", db.Values{"id": 1, "name": "gorymoon", "role": "admin"})
	client.AssertDatabaseHas("channels", db.Values{"id": 42, "owner_user_id": 1, "token_valid": true})
	client.AssertDatabaseHas("channel_members", db.Values{"channel_id": 42, "user_id": 1, "role": "owner"})
	client.AssertDatabaseHas("list_entries", db.Values{"id": 9, "channel_id": 42, "username": "Notch", "minecraft_id": 5})
	client.AssertDatabaseHas("request_stats_hourly", db.Values{"channel_id": 42, "hits": 1})
}
