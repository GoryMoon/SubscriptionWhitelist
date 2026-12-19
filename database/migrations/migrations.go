package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_19_000001_create_twitch_users_table", Run: createTwitchUsersTable},
	{Name: "2026_12_19_000002_create_channels_table", Run: createChannelsTable},
	{Name: "2026_12_19_000003_create_channel_members_table", Run: createChannelMembersTable},
	{Name: "2026_12_19_000004_create_minecraft_users_table", Run: createMinecraftUsersTable},
	{Name: "2026_12_19_000005_create_steam_users_table", Run: createSteamUsersTable},
	{Name: "2026_12_19_000006_create_patreon_users_table", Run: createPatreonUsersTable},
	{Name: "2026_12_19_000007_create_list_entries_table", Run: createListEntriesTable},
	{Name: "2026_12_19_000008_create_request_stats_tables", Run: createRequestStatsTables},
	{Name: "2026_12_19_000009_create_audit_and_sync_tables", Run: createAuditAndSyncTables},
}
