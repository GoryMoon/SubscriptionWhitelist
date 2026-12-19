package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/legacyv1"
)

var errDryRunRollback = errors.New("migrate-v1: dry run rollback")

type MigrateV1Options struct {
	LegacyAppKey  string
	HashidsSalt   string
	HashidsLength int
	AdminUID      string
	DryRun        bool
	Truncate      bool
}

type MigrateV1Report struct {
	DryRun            bool
	TwitchUsers       int
	Channels          int
	ChannelMembers    int
	MinecraftUsers    int
	SteamUsers        int
	PatreonUsers      int
	ListEntries       int
	RequestStats      int
	RequestStatHourly int
	Warnings          []string
}

type LegacySnapshot struct {
	Channels       []LegacyChannel
	TwitchUsers    []LegacyTwitchUser
	MinecraftUsers []LegacyMinecraftUser
	SteamUsers     []LegacySteamUser
	PatreonUsers   []LegacyPatreonUser
	Whitelists     []LegacyWhitelist
	RequestStats   []LegacyRequestStat
}

type LegacyChannel struct {
	ID             int64
	Enabled        bool
	ValidPlans     sql.NullString
	Sync           bool
	SyncOption     string
	WhitelistDirty bool
	Requests       int64
	CreatedAt      sql.NullTime
	UpdatedAt      sql.NullTime
}

type LegacyTwitchUser struct {
	ID              int64
	UID             string
	Name            string
	DisplayName     string
	BroadcasterType string
	AccessToken     sql.NullString
	RefreshToken    sql.NullString
	ChannelID       sql.NullInt64
	CreatedAt       sql.NullTime
	UpdatedAt       sql.NullTime
}

type LegacyMinecraftUser struct {
	ID        int64
	UUID      string
	Username  string
	CreatedAt sql.NullTime
	UpdatedAt sql.NullTime
}

type LegacySteamUser struct {
	ID         int64
	SteamID    string
	Name       string
	ProfileURL string
	UserID     int64
	CreatedAt  sql.NullTime
	UpdatedAt  sql.NullTime
}

type LegacyPatreonUser struct {
	ID           int64
	PatreonID    string
	Vanity       sql.NullString
	URL          sql.NullString
	CampaignID   sql.NullString
	AccessToken  sql.NullString
	RefreshToken sql.NullString
	UserID       int64
	CreatedAt    sql.NullTime
	UpdatedAt    sql.NullTime
}

type LegacyWhitelist struct {
	ID          int64
	Username    string
	Valid       bool
	UserID      sql.NullInt64
	ChannelID   int64
	MinecraftID sql.NullInt64
	SteamID     sql.NullInt64
	CreatedAt   sql.NullTime
	UpdatedAt   sql.NullTime
}

type LegacyRequestStat struct {
	ID        int64
	ChannelID int64
	Agent     sql.NullString
	IP        sql.NullString
	CreatedAt sql.NullTime
	UpdatedAt sql.NullTime
}

func LoadLegacyMySQLSnapshot(ctx context.Context, mysqlDSN string) (*LegacySnapshot, error) {
	if strings.TrimSpace(mysqlDSN) == "" {
		return nil, errors.New("migrate-v1: mysql DSN is required")
	}

	conn, err := sql.Open("mysql", mysqlDSN)
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: open mysql: %w", err)
	}
	defer conn.Close()

	if err := conn.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("migrate-v1: ping mysql: %w", err)
	}

	snap := &LegacySnapshot{}
	if snap.Channels, err = queryLegacyChannels(ctx, conn); err != nil {
		return nil, err
	}
	if snap.TwitchUsers, err = queryLegacyTwitchUsers(ctx, conn); err != nil {
		return nil, err
	}
	if snap.MinecraftUsers, err = queryLegacyMinecraftUsers(ctx, conn); err != nil {
		return nil, err
	}
	if snap.SteamUsers, err = queryLegacySteamUsers(ctx, conn); err != nil {
		return nil, err
	}
	if snap.PatreonUsers, err = queryLegacyPatreonUsers(ctx, conn); err != nil {
		return nil, err
	}
	if snap.Whitelists, err = queryLegacyWhitelists(ctx, conn); err != nil {
		return nil, err
	}
	if snap.RequestStats, err = queryLegacyRequestStats(ctx, conn); err != nil {
		return nil, err
	}

	return snap, nil
}

func MigrateV1Snapshot(ctx context.Context, snap *LegacySnapshot, opts MigrateV1Options) (*MigrateV1Report, error) {
	if opts.HashidsSalt == "" {
		return nil, errors.New("migrate-v1: HASHIDS_SALT is required to preserve legacy channel links")
	}
	if opts.HashidsLength <= 0 {
		opts.HashidsLength = legacyv1.DefaultHashidsLength
	}

	if !opts.Truncate {
		existingUsers, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM twitch_users")
		if err != nil {
			return nil, fmt.Errorf("migrate-v1: check twitch_users: %w", err)
		}
		existingChannels, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM channels")
		if err != nil {
			return nil, fmt.Errorf("migrate-v1: check channels: %w", err)
		}
		if existingUsers > 0 || existingChannels > 0 {
			return nil, errors.New("migrate-v1: target database is not empty; re-run with --truncate to replace existing data")
		}
	}

	report := &MigrateV1Report{DryRun: opts.DryRun}
	now := date.Now(ctx).UTC()

	err := db.Transaction(ctx, func(tx context.Context) error {
		if opts.Truncate {
			if _, err := db.Exec(tx, "TRUNCATE TABLE request_stats_hourly, request_stats, audit_logs, sync_runs, list_entries, channel_members, patreon_users, steam_users, minecraft_users, channels, twitch_users RESTART IDENTITY CASCADE"); err != nil {
				return fmt.Errorf("migrate-v1: truncate target tables: %w", err)
			}
		}

		userIDs := make(map[int64]struct{}, len(snap.TwitchUsers))
		channelOwner := make(map[int64]int64, len(snap.Channels))
		channelTokenInvalid := make(map[int64]bool)

		for _, u := range snap.TwitchUsers {
			accessEnc, accessOK := reencryptLegacyToken(tx, opts.LegacyAppKey, u.AccessToken, "twitch_user", u.ID, "access_token", report)
			refreshEnc, refreshOK := reencryptLegacyToken(tx, opts.LegacyAppKey, u.RefreshToken, "twitch_user", u.ID, "refresh_token", report)

			role := models.GlobalRoleUser
			if models.ShouldBootstrapAdmin(u.UID, opts.AdminUID) {
				role = models.GlobalRoleAdmin
			}

			scopesJSON := `["channel:read:subscriptions","user:read:subscriptions"]`
			createdAt, updatedAt := nullTimes(u.CreatedAt, u.UpdatedAt, now)

			if _, err := db.Exec(tx,
				`INSERT INTO twitch_users (id, uid, name, display_name, broadcaster_type, role, scopes, access_token, refresh_token, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?)`,
				u.ID, u.UID, strings.ToLower(strings.TrimSpace(u.Name)), u.DisplayName, u.BroadcasterType, string(role), scopesJSON, accessEnc, refreshEnc, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert twitch_user %d: %w", u.ID, err)
			}

			userIDs[u.ID] = struct{}{}
			if u.ChannelID.Valid && u.ChannelID.Int64 > 0 {
				if existingOwner, taken := channelOwner[u.ChannelID.Int64]; taken {
					report.Warnings = append(report.Warnings, fmt.Sprintf("channel %d claimed by both twitch_user %d and %d; keeping %d", u.ChannelID.Int64, existingOwner, u.ID, existingOwner))
				} else {
					channelOwner[u.ChannelID.Int64] = u.ID
					if !accessOK || !refreshOK {
						channelTokenInvalid[u.ChannelID.Int64] = true
					}
				}
			}
			report.TwitchUsers++
		}

		channelIDs := make(map[int64]struct{}, len(snap.Channels))
		for _, ch := range snap.Channels {
			legacyHashid, err := legacyv1.EncodeHashId(opts.HashidsSalt, opts.HashidsLength, ch.ID)
			if err != nil {
				return err
			}

			var ownerID *int64
			if uid, ok := channelOwner[ch.ID]; ok {
				ownerCopy := uid
				ownerID = &ownerCopy
			} else {
				report.Warnings = append(report.Warnings, fmt.Sprintf("channel %d has no owning twitch_user", ch.ID))
			}

			validPlans, warn := normalizeValidPlans(ch.ValidPlans, ch.ID)
			if warn != "" {
				report.Warnings = append(report.Warnings, warn)
			}

			syncOption := string(models.ParseLegacySyncOption(ch.SyncOption))

			tokenValid := !channelTokenInvalid[ch.ID]
			createdAt, updatedAt := nullTimes(ch.CreatedAt, ch.UpdatedAt, now)

			if _, err := db.Exec(tx,
				`INSERT INTO channels (id, owner_user_id, legacy_hashid, enabled, valid_plans, auto_sync, sync_option, grace_period_hours, list_dirty, requests, token_valid, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?::jsonb, ?, ?, 0, ?, ?, ?, ?, ?)`,
				ch.ID, ownerID, legacyHashid, ch.Enabled, validPlans, ch.Sync, syncOption, ch.WhitelistDirty, ch.Requests, tokenValid, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert channel %d: %w", ch.ID, err)
			}

			channelIDs[ch.ID] = struct{}{}
			report.Channels++

			if ownerID != nil {
				if _, err := db.Exec(tx,
					`INSERT INTO channel_members (channel_id, user_id, role, created_at, updated_at)
					 VALUES (?, ?, ?, ?, ?)`,
					ch.ID, *ownerID, string(models.ChannelRoleOwner), createdAt, updatedAt,
				); err != nil {
					return fmt.Errorf("migrate-v1: insert channel_member owner for channel %d: %w", ch.ID, err)
				}
				report.ChannelMembers++
			}
		}

		canonicalMC, mcIDMap := deduplicateMinecraftUsers(snap.MinecraftUsers, report)
		for _, mc := range canonicalMC {
			createdAt, updatedAt := nullTimes(mc.CreatedAt, mc.UpdatedAt, now)
			if _, err := db.Exec(tx,
				`INSERT INTO minecraft_users (id, uuid, username, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?)`,
				mc.ID, mc.UUID, mc.Username, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert minecraft_user %d: %w", mc.ID, err)
			}
			report.MinecraftUsers++
		}

		canonicalSteam, steamIDMap := deduplicateSteamUsers(snap.SteamUsers, userIDs, report)
		for _, st := range canonicalSteam {
			createdAt, updatedAt := nullTimes(st.CreatedAt, st.UpdatedAt, now)
			if _, err := db.Exec(tx,
				`INSERT INTO steam_users (id, user_id, steam_id, name, profile_url, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?)`,
				st.ID, st.UserID, st.SteamID, st.Name, st.ProfileURL, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert steam_user %d: %w", st.ID, err)
			}
			report.SteamUsers++
		}

		canonicalPatreon := deduplicatePatreonUsers(snap.PatreonUsers, userIDs, report)
		for _, pt := range canonicalPatreon {
			accessEnc, accessOK := reencryptLegacyToken(tx, opts.LegacyAppKey, pt.AccessToken, "patreon_user", pt.ID, "access_token", report)
			refreshEnc, refreshOK := reencryptLegacyToken(tx, opts.LegacyAppKey, pt.RefreshToken, "patreon_user", pt.ID, "refresh_token", report)
			tokenValid := accessOK && refreshOK && accessEnc != nil && refreshEnc != nil
			createdAt, updatedAt := nullTimes(pt.CreatedAt, pt.UpdatedAt, now)

			if _, err := db.Exec(tx,
				`INSERT INTO patreon_users (id, user_id, patreon_id, vanity, url, campaign_id, token_valid, access_token, refresh_token, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				pt.ID, pt.UserID, pt.PatreonID, nullStringPtr(pt.Vanity), nullStringPtr(pt.URL), nullStringPtr(pt.CampaignID), tokenValid, accessEnc, refreshEnc, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert patreon_user %d: %w", pt.ID, err)
			}
			report.PatreonUsers++
		}

		canonicalEntries := deduplicateWhitelists(snap.Whitelists, channelIDs, userIDs, report)
		for _, entry := range canonicalEntries {
			var userID *int64
			if entry.UserID.Valid {
				if _, ok := userIDs[entry.UserID.Int64]; !ok {
					report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d references missing twitch_user %d; skipped", entry.ID, entry.UserID.Int64))
					continue
				}
				uid := entry.UserID.Int64
				userID = &uid
			}

			var mcID *int64
			if entry.MinecraftID.Valid {
				if mapped, ok := mcIDMap[entry.MinecraftID.Int64]; ok {
					mcID = &mapped
				} else {
					report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d references missing minecraft_user %d; cleared", entry.ID, entry.MinecraftID.Int64))
				}
			}

			var steamID *int64
			if entry.SteamID.Valid {
				if mapped, ok := steamIDMap[entry.SteamID.Int64]; ok {
					steamID = &mapped
				} else {
					report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d references missing steam_user %d; cleared", entry.ID, entry.SteamID.Int64))
				}
			}

			createdAt, updatedAt := nullTimes(entry.CreatedAt, entry.UpdatedAt, now)
			if _, err := db.Exec(tx,
				`INSERT INTO list_entries (id, channel_id, user_id, minecraft_id, steam_id, username, valid, invalidated_at, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)`,
				entry.ID, entry.ChannelID, userID, mcID, steamID, entry.Username, entry.Valid, createdAt, updatedAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert list_entry %d: %w", entry.ID, err)
			}
			report.ListEntries++
		}

		type hourlyKey struct {
			channelID int64
			hour      time.Time
		}
		hourlyCounts := make(map[hourlyKey]int64)

		for _, st := range snap.RequestStats {
			if _, ok := channelIDs[st.ChannelID]; !ok {
				report.Warnings = append(report.Warnings, fmt.Sprintf("request_stat %d references missing channel %d; skipped", st.ID, st.ChannelID))
				continue
			}

			createdAt, _ := nullTimes(st.CreatedAt, st.UpdatedAt, now)
			if _, err := db.Exec(tx,
				`INSERT INTO request_stats (id, channel_id, endpoint, cache_hit, agent, ip, created_at)
				 VALUES (?, ?, NULL, false, ?, ?, ?)`,
				st.ID, st.ChannelID, nullStringPtr(st.Agent), nullStringPtr(st.IP), createdAt,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert request_stat %d: %w", st.ID, err)
			}
			report.RequestStats++

			bucket := createdAt.UTC().Truncate(time.Hour)
			hourlyCounts[hourlyKey{channelID: st.ChannelID, hour: bucket}]++
		}

		for key, hits := range hourlyCounts {
			if _, err := db.Exec(tx,
				`INSERT INTO request_stats_hourly (channel_id, bucket_hour, endpoint_group, hits, cache_hits, rate_limited)
				 VALUES (?, ?, 'legacy', ?, 0, 0)`,
				key.channelID, key.hour, hits,
			); err != nil {
				return fmt.Errorf("migrate-v1: insert request_stats_hourly for channel %d: %w", key.channelID, err)
			}
			report.RequestStatHourly++
		}

		tables := []string{
			"twitch_users",
			"channels",
			"channel_members",
			"minecraft_users",
			"steam_users",
			"patreon_users",
			"list_entries",
			"request_stats",
			"request_stats_hourly",
		}
		for _, table := range tables {
			if _, err := db.Exec(tx,
				`SELECT setval(pg_get_serial_sequence(?, 'id'), COALESCE((SELECT MAX(id) FROM `+table+`), 1), EXISTS (SELECT 1 FROM `+table+`))`,
				table,
			); err != nil {
				return fmt.Errorf("migrate-v1: reset sequence for %s: %w", table, err)
			}
		}

		if opts.DryRun {
			return errDryRunRollback
		}

		return nil
	})
	if err != nil && !errors.Is(err, errDryRunRollback) {
		return nil, err
	}

	return report, nil
}

func reencryptLegacyToken(ctx context.Context, legacyAppKey string, raw sql.NullString, entity string, id int64, field string, report *MigrateV1Report) (*string, bool) {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return nil, true
	}

	if legacyAppKey == "" {
		report.Warnings = append(report.Warnings, fmt.Sprintf("%s %d %s skipped: LEGACY_APP_KEY is empty", entity, id, field))
		return nil, false
	}

	plain, isNull, err := legacyv1.DecryptSerializedString(legacyAppKey, raw.String)
	if err != nil {
		report.Warnings = append(report.Warnings, fmt.Sprintf("%s %d %s failed legacy decrypt: %v", entity, id, field, err))
		return nil, false
	}
	if isNull || plain == "" {
		return nil, true
	}

	encrypted, err := crypt.EncryptString(ctx, plain)
	if err != nil {
		report.Warnings = append(report.Warnings, fmt.Sprintf("%s %d %s failed v2 encrypt: %v", entity, id, field, err))
		return nil, false
	}

	return &encrypted, true
}

func normalizeValidPlans(raw sql.NullString, channelID int64) (*string, string) {
	if !raw.Valid || strings.TrimSpace(raw.String) == "" || strings.TrimSpace(raw.String) == "null" {
		return nil, ""
	}

	var plans []string
	if err := json.Unmarshal([]byte(raw.String), &plans); err != nil {
		var inner string
		if err2 := json.Unmarshal([]byte(raw.String), &inner); err2 != nil || json.Unmarshal([]byte(inner), &plans) != nil {
			return nil, fmt.Sprintf("channel %d has invalid valid_plans JSON %q; reset to default (all plans)", channelID, raw.String)
		}
	}

	seen := make(map[models.SubTier]struct{}, len(plans))
	normalized := make([]models.SubTier, 0, len(plans))
	var unknown []string
	for _, p := range plans {
		tier, ok := models.NormalizeSubTier(p)
		if !ok {
			unknown = append(unknown, p)
			continue
		}
		if _, dup := seen[tier]; !dup {
			seen[tier] = struct{}{}
			normalized = append(normalized, tier)
		}
	}

	warn := ""
	if len(unknown) > 0 {
		warn = fmt.Sprintf("channel %d had unknown valid_plans entries %v; dropped", channelID, unknown)
	}
	if len(normalized) == 0 {
		return nil, warn
	}

	b, _ := json.Marshal(normalized)
	s := string(b)
	return &s, warn
}

func deduplicateMinecraftUsers(rows []LegacyMinecraftUser, report *MigrateV1Report) ([]LegacyMinecraftUser, map[int64]int64) {
	byUUID := make(map[string]LegacyMinecraftUser, len(rows))
	for _, mc := range rows {
		key := strings.ToLower(strings.TrimSpace(mc.UUID))
		existing, exists := byUUID[key]
		if !exists {
			mc.UUID = key
			byUUID[key] = mc
			continue
		}

		mc.UUID = key
		if isNewerTime(mc.UpdatedAt, existing.UpdatedAt, mc.ID, existing.ID) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("minecraft_user %d duplicates uuid %s (kept %d)", existing.ID, key, mc.ID))
			byUUID[key] = mc
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("minecraft_user %d duplicates uuid %s (kept %d)", mc.ID, key, existing.ID))
		}
	}

	idMap := make(map[int64]int64, len(rows))
	for _, mc := range rows {
		key := strings.ToLower(strings.TrimSpace(mc.UUID))
		idMap[mc.ID] = byUUID[key].ID
	}

	out := make([]LegacyMinecraftUser, 0, len(byUUID))
	for _, mc := range rows {
		key := strings.ToLower(strings.TrimSpace(mc.UUID))
		if byUUID[key].ID == mc.ID {
			out = append(out, byUUID[key])
		}
	}

	return out, idMap
}

func deduplicateSteamUsers(rows []LegacySteamUser, userIDs map[int64]struct{}, report *MigrateV1Report) ([]LegacySteamUser, map[int64]int64) {
	byUser := make(map[int64]LegacySteamUser, len(rows))
	for _, st := range rows {
		if _, ok := userIDs[st.UserID]; !ok {
			report.Warnings = append(report.Warnings, fmt.Sprintf("steam_user %d references missing twitch_user %d; skipped", st.ID, st.UserID))
			continue
		}

		existing, exists := byUser[st.UserID]
		if !exists {
			byUser[st.UserID] = st
			continue
		}

		if isNewerTime(st.UpdatedAt, existing.UpdatedAt, st.ID, existing.ID) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("steam_user %d duplicates user_id %d (kept %d)", existing.ID, st.UserID, st.ID))
			byUser[st.UserID] = st
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("steam_user %d duplicates user_id %d (kept %d)", st.ID, st.UserID, existing.ID))
		}
	}

	idMap := make(map[int64]int64, len(rows))
	for _, st := range rows {
		if canon, ok := byUser[st.UserID]; ok {
			idMap[st.ID] = canon.ID
		}
	}

	out := make([]LegacySteamUser, 0, len(byUser))
	for _, st := range rows {
		if canon, ok := byUser[st.UserID]; ok && canon.ID == st.ID {
			out = append(out, canon)
		}
	}

	return out, idMap
}

func deduplicatePatreonUsers(rows []LegacyPatreonUser, userIDs map[int64]struct{}, report *MigrateV1Report) []LegacyPatreonUser {
	byUser := make(map[int64]LegacyPatreonUser, len(rows))
	for _, pt := range rows {
		if _, ok := userIDs[pt.UserID]; !ok {
			report.Warnings = append(report.Warnings, fmt.Sprintf("patreon_user %d references missing twitch_user %d; skipped", pt.ID, pt.UserID))
			continue
		}

		existing, exists := byUser[pt.UserID]
		if !exists {
			byUser[pt.UserID] = pt
			continue
		}

		if isNewerTime(pt.UpdatedAt, existing.UpdatedAt, pt.ID, existing.ID) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("patreon_user %d duplicates user_id %d (kept %d)", existing.ID, pt.UserID, pt.ID))
			byUser[pt.UserID] = pt
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("patreon_user %d duplicates user_id %d (kept %d)", pt.ID, pt.UserID, existing.ID))
		}
	}

	out := make([]LegacyPatreonUser, 0, len(byUser))
	for _, pt := range rows {
		if canon, ok := byUser[pt.UserID]; ok && canon.ID == pt.ID {
			out = append(out, canon)
		}
	}

	return out
}

func deduplicateWhitelists(rows []LegacyWhitelist, channelIDs, userIDs map[int64]struct{}, report *MigrateV1Report) []LegacyWhitelist {
	type entryKey struct {
		channelID int64
		username  string
	}
	type userKey struct {
		channelID int64
		userID    int64
	}

	chosen := make(map[entryKey]LegacyWhitelist, len(rows))
	for _, row := range rows {
		if _, ok := channelIDs[row.ChannelID]; !ok {
			report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d references missing channel %d; skipped", row.ID, row.ChannelID))
			continue
		}
		if row.UserID.Valid {
			if _, ok := userIDs[row.UserID.Int64]; !ok {
				report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d references missing twitch_user %d; skipped", row.ID, row.UserID.Int64))
				continue
			}
		}

		key := entryKey{channelID: row.ChannelID, username: row.Username}
		existing, exists := chosen[key]
		if !exists {
			chosen[key] = row
			continue
		}

		if preferWhitelistRow(row, existing) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d duplicates (%d, %q); kept %d", existing.ID, row.ChannelID, row.Username, row.ID))
			chosen[key] = row
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d duplicates (%d, %q); kept %d", row.ID, row.ChannelID, row.Username, existing.ID))
		}
	}

	chosenByUser := make(map[userKey]LegacyWhitelist)
	for _, row := range chosen {
		if !row.UserID.Valid {
			continue
		}
		key := userKey{channelID: row.ChannelID, userID: row.UserID.Int64}
		existing, exists := chosenByUser[key]
		if !exists {
			chosenByUser[key] = row
			continue
		}

		if preferWhitelistRow(row, existing) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d duplicates subscriber (%d, user %d); kept %d", existing.ID, row.ChannelID, row.UserID.Int64, row.ID))
			chosenByUser[key] = row
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("whitelist %d duplicates subscriber (%d, user %d); kept %d", row.ID, row.ChannelID, row.UserID.Int64, existing.ID))
		}
	}

	out := make([]LegacyWhitelist, 0, len(chosen))
	for _, row := range rows {
		key := entryKey{channelID: row.ChannelID, username: row.Username}
		canon, ok := chosen[key]
		if !ok || canon.ID != row.ID {
			continue
		}
		if row.UserID.Valid {
			uKey := userKey{channelID: row.ChannelID, userID: row.UserID.Int64}
			if uCanon, ok := chosenByUser[uKey]; ok && uCanon.ID != row.ID {
				continue
			}
		}
		out = append(out, canon)
	}

	return out
}

func preferWhitelistRow(candidate, existing LegacyWhitelist) bool {
	cScore, eScore := whitelistScore(candidate), whitelistScore(existing)
	return cScore > eScore || (cScore == eScore && candidate.ID > existing.ID)
}

func whitelistScore(row LegacyWhitelist) int {
	if row.Valid && row.UserID.Valid {
		return 3
	}
	if row.Valid {
		return 2
	}
	if row.UserID.Valid {
		return 1
	}

	return 0
}

func isNewerTime(a, b sql.NullTime, idA, idB int64) bool {
	if a.Valid && b.Valid {
		if !a.Time.Equal(b.Time) {
			return a.Time.After(b.Time)
		}
		return idA > idB
	}
	if a.Valid != b.Valid {
		return a.Valid
	}

	return idA > idB
}

func nullTimes(created, updated sql.NullTime, fallback time.Time) (time.Time, time.Time) {
	c := fallback
	if created.Valid {
		c = created.Time.UTC()
	}
	u := c
	if updated.Valid {
		u = updated.Time.UTC()
	}

	return c, u
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String

	return &s
}

func queryLegacyChannels(ctx context.Context, conn *sql.DB) ([]LegacyChannel, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, enabled, valid_plans, sync, sync_option, whitelist_dirty, requests, created_at, updated_at FROM channels ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query channels: %w", err)
	}
	defer rows.Close()

	var out []LegacyChannel
	for rows.Next() {
		var r LegacyChannel
		if err := rows.Scan(&r.ID, &r.Enabled, &r.ValidPlans, &r.Sync, &r.SyncOption, &r.WhitelistDirty, &r.Requests, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan channel: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacyTwitchUsers(ctx context.Context, conn *sql.DB) ([]LegacyTwitchUser, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, uid, name, display_name, broadcaster_type, access_token, refresh_token, channel_id, created_at, updated_at FROM twitch_users ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query twitch_users: %w", err)
	}
	defer rows.Close()

	var out []LegacyTwitchUser
	for rows.Next() {
		var r LegacyTwitchUser
		if err := rows.Scan(&r.ID, &r.UID, &r.Name, &r.DisplayName, &r.BroadcasterType, &r.AccessToken, &r.RefreshToken, &r.ChannelID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan twitch_user: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacyMinecraftUsers(ctx context.Context, conn *sql.DB) ([]LegacyMinecraftUser, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, uuid, username, created_at, updated_at FROM minecraft_users ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query minecraft_users: %w", err)
	}
	defer rows.Close()

	var out []LegacyMinecraftUser
	for rows.Next() {
		var r LegacyMinecraftUser
		if err := rows.Scan(&r.ID, &r.UUID, &r.Username, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan minecraft_user: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacySteamUsers(ctx context.Context, conn *sql.DB) ([]LegacySteamUser, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, steam_id, name, profile_url, user_id, created_at, updated_at FROM steam_users ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query steam_users: %w", err)
	}
	defer rows.Close()

	var out []LegacySteamUser
	for rows.Next() {
		var r LegacySteamUser
		if err := rows.Scan(&r.ID, &r.SteamID, &r.Name, &r.ProfileURL, &r.UserID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan steam_user: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacyPatreonUsers(ctx context.Context, conn *sql.DB) ([]LegacyPatreonUser, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, patreon_id, vanity, url, campaign_id, access_token, refresh_token, user_id, created_at, updated_at FROM patreon_users ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query patreon_users: %w", err)
	}
	defer rows.Close()

	var out []LegacyPatreonUser
	for rows.Next() {
		var r LegacyPatreonUser
		if err := rows.Scan(&r.ID, &r.PatreonID, &r.Vanity, &r.URL, &r.CampaignID, &r.AccessToken, &r.RefreshToken, &r.UserID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan patreon_user: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacyWhitelists(ctx context.Context, conn *sql.DB) ([]LegacyWhitelist, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, username, valid, user_id, channel_id, minecraft_id, steam_id, created_at, updated_at FROM whitelists ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query whitelists: %w", err)
	}
	defer rows.Close()

	var out []LegacyWhitelist
	for rows.Next() {
		var r LegacyWhitelist
		if err := rows.Scan(&r.ID, &r.Username, &r.Valid, &r.UserID, &r.ChannelID, &r.MinecraftID, &r.SteamID, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan whitelist: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func queryLegacyRequestStats(ctx context.Context, conn *sql.DB) ([]LegacyRequestStat, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, channel_id, agent, ip, created_at, updated_at FROM request_stats ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("migrate-v1: query request_stats: %w", err)
	}
	defer rows.Close()

	var out []LegacyRequestStat
	for rows.Next() {
		var r LegacyRequestStat
		if err := rows.Scan(&r.ID, &r.ChannelID, &r.Agent, &r.IP, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("migrate-v1: scan request_stat: %w", err)
		}
		out = append(out, r)
	}

	return out, rows.Err()
}
