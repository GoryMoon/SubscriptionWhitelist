package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestProfileExportRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/profile/export").AssertRedirect("/login")
}

func TestProfileExportReturnsValidGDPRZipWithoutSecretsOrOtherUsersData(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	ids := services.From(ctx).IDs

	twitchAccess := crypt.NewEncrypted("secret-twitch-access-token")
	twitchRefresh := crypt.NewEncrypted("secret-twitch-refresh-token")
	rememberToken := "secret-remember-token-value"
	avatar := "https://static-cdn.jtvnw.net/jtv_user_pictures/exporter.png"

	user := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "export_owner"
		u.DisplayName = "ExportOwner"
		u.BroadcasterType = "partner"
		u.AvatarURL = &avatar
		u.AccessToken = &twitchAccess
		u.RefreshToken = &twitchRefresh
		u.RememberToken = &rememberToken
	})

	ownedChannel := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.OwnerUserID = &user.ID
		c.Owner = &user
		c.Requests = 42
	})

	steam := client.Create(factories.SteamUser, func(s *models.SteamUser) {
		s.UserID = user.ID
		s.User = &user
		s.SteamID = "76561198000000123"
		s.Name = "ExportSteam"
		s.ProfileURL = "https://steamcommunity.com/profiles/76561198000000123/"
	})

	patreonAccess := crypt.NewEncrypted("secret-patreon-access-token")
	patreonRefresh := crypt.NewEncrypted("secret-patreon-refresh-token")
	vanity := "exportcreator"
	patreonURL := "https://www.patreon.com/exportcreator"
	campaignID := "987654"
	client.Create(factories.PatreonUser, func(p *models.PatreonUser) {
		p.UserID = user.ID
		p.User = &user
		p.Vanity = &vanity
		p.URL = &patreonURL
		p.CampaignID = &campaignID
		p.AccessToken = &patreonAccess
		p.RefreshToken = &patreonRefresh
	})

	// Another subscriber's entry on the user's owned channel — MUST NOT appear in export.
	otherSub := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "other_subscriber_secret"
	})
	otherMC := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.Username = "OtherSubMC"
		m.UUID = "11111111-2222-3333-4444-555555555555"
	})
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ownedChannel.ID
		e.Channel = &ownedChannel
		e.UserID = &otherSub.ID
		e.User = &otherSub
		e.MinecraftID = &otherMC.ID
		e.Minecraft = &otherMC
		e.Username = "OtherSubMC"
	})

	// A second channel where the user is a subscriber and manager.
	otherBroadcaster := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "other_streamer"
		u.BroadcasterType = "affiliate"
	})
	otherChannel := client.Create(factories.Channel, func(c *models.Channel) {
		c.Enabled = true
		c.OwnerUserID = &otherBroadcaster.ID
		c.Owner = &otherBroadcaster
	})
	client.Create(factories.ChannelMember, func(m *models.ChannelMember) {
		m.ChannelID = otherChannel.ID
		m.Channel = &otherChannel
		m.UserID = user.ID
		m.User = &user
		m.Role = models.ChannelRoleManager
	})

	myMC := client.Create(factories.MinecraftUser, func(m *models.MinecraftUser) {
		m.Username = "ExporterMC"
		m.UUID = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	})
	myEntry := client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = otherChannel.ID
		e.Channel = &otherChannel
		e.UserID = &user.ID
		e.User = &user
		e.MinecraftID = &myMC.ID
		e.Minecraft = &myMC
		e.SteamID = &steam.ID
		e.Steam = &steam
		e.Username = "ExporterMC"
		e.Valid = true
	})

	// Audit log performed by user with third-party target/metadata — target/metadata MUST NOT appear.
	auditTarget := "sensitive-third-party-target-username"
	auditLog := models.AuditLog{
		ChannelID:   ownedChannel.ID,
		ActorUserID: &user.ID,
		Category:    models.AuditCategoryEntries,
		Action:      "entry.removed",
		Target:      &auditTarget,
		Metadata:    db.NewJSON(map[string]any{"secret_note": "third-party-private-detail"}),
	}
	if err := model.Create(ctx, &auditLog); err != nil {
		t.Fatalf("create audit log: %v", err)
	}

	res := client.ActingAs(&user).
		Get("/profile/export").
		AssertOK()

	if got := res.Header.Get("Content-Type"); got != "application/zip" {
		t.Fatalf("expected Content-Type application/zip, got %q", got)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store, private" {
		t.Fatalf("expected Cache-Control no-store, private, got %q", got)
	}
	if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options nosniff, got %q", got)
	}
	disposition := res.Header.Get("Content-Disposition")
	if !strings.Contains(disposition, "attachment") || !strings.Contains(disposition, "sublist-data-export-export_owner-") || !strings.HasSuffix(disposition, ".zip\"") {
		t.Fatalf("unexpected Content-Disposition: %q", disposition)
	}

	files := readZipFiles(t, []byte(res.Body))
	expectedFiles := []string{
		"README.txt",
		"account.json",
		"allowlist_entries.csv",
		"channel_memberships.csv",
		"audit_actions.csv",
	}
	if len(files) != len(expectedFiles) {
		t.Fatalf("expected %d files in zip, got %d: %v", len(expectedFiles), len(files), files)
	}
	for _, name := range expectedFiles {
		if _, ok := files[name]; !ok {
			t.Fatalf("missing file %q in export zip", name)
		}
	}

	// Ensure no secrets or third-party data leaked into any file in the archive.
	forbidden := []string{
		"secret-twitch-access-token",
		"secret-twitch-refresh-token",
		"secret-remember-token-value",
		"secret-patreon-access-token",
		"secret-patreon-refresh-token",
		"other_subscriber_secret",
		"OtherSubMC",
		"11111111-2222-3333-4444-555555555555",
		"sensitive-third-party-target-username",
		"third-party-private-detail",
	}
	for fileName, content := range files {
		for _, secret := range forbidden {
			if strings.Contains(string(content), secret) {
				t.Fatalf("file %q unexpectedly leaked forbidden string %q", fileName, secret)
			}
		}
	}

	var account map[string]any
	if err := json.Unmarshal(files["account.json"], &account); err != nil {
		t.Fatalf("unmarshal account.json: %v", err)
	}
	if account["exportVersion"] != "1.0" {
		t.Fatalf("expected exportVersion 1.0, got %v", account["exportVersion"])
	}
	if _, err := time.Parse(time.RFC3339, account["exportedAt"].(string)); err != nil {
		t.Fatalf("expected RFC3339 exportedAt, got %v: %v", account["exportedAt"], err)
	}

	wantUserID, _ := ids.EncodeUser(user.ID)
	wantOwnedID, _ := ids.EncodeChannel(ownedChannel.ID)
	wantOtherChannelID, _ := ids.EncodeChannel(otherChannel.ID)
	wantEntryID, _ := ids.EncodeEntry(myEntry.ID)

	accObj := account["account"].(map[string]any)
	if accObj["publicId"] != wantUserID {
		t.Fatalf("expected publicId %q, got %v", wantUserID, accObj["publicId"])
	}
	if accObj["login"] != "export_owner" {
		t.Fatalf("expected login export_owner, got %v", accObj["login"])
	}
	if accObj["avatarUrl"] != avatar {
		t.Fatalf("expected avatarUrl %q, got %v", avatar, accObj["avatarUrl"])
	}

	ownedObj := account["ownedChannel"].(map[string]any)
	if ownedObj["publicId"] != wantOwnedID {
		t.Fatalf("expected ownedChannel.publicId %q, got %v", wantOwnedID, ownedObj["publicId"])
	}
	if ownedObj["totalRequests"] != float64(42) {
		t.Fatalf("expected ownedChannel.totalRequests 42, got %v", ownedObj["totalRequests"])
	}

	entriesJSON := account["allowlistEntries"].([]any)
	if len(entriesJSON) != 1 {
		t.Fatalf("expected 1 allowlist entry in account.json, got %d", len(entriesJSON))
	}
	entryObj := entriesJSON[0].(map[string]any)
	if entryObj["entryId"] != wantEntryID || entryObj["channelId"] != wantOtherChannelID || entryObj["channelName"] != "other_streamer" {
		t.Fatalf("unexpected allowlist entry payload: %+v", entryObj)
	}
	if entryObj["minecraftUuid"] != myMC.UUID || entryObj["steamLinked"] != true {
		t.Fatalf("unexpected minecraft/steam fields in entry: %+v", entryObj)
	}

	entryRows := readCSVRows(t, files["allowlist_entries.csv"])
	if len(entryRows) != 2 {
		t.Fatalf("expected header + 1 entry CSV row, got %d", len(entryRows))
	}
	if entryRows[1][0] != wantEntryID || entryRows[1][2] != "other_streamer" || entryRows[1][4] != myMC.UUID {
		t.Fatalf("unexpected allowlist_entries.csv row: %v", entryRows[1])
	}

	memberRows := readCSVRows(t, files["channel_memberships.csv"])
	if len(memberRows) != 2 {
		t.Fatalf("expected header + 1 membership CSV row, got %d", len(memberRows))
	}
	if memberRows[1][0] != wantOtherChannelID || memberRows[1][1] != "other_streamer" || memberRows[1][2] != "manager" {
		t.Fatalf("unexpected channel_memberships.csv row: %v", memberRows[1])
	}

	auditRows := readCSVRows(t, files["audit_actions.csv"])
	if len(auditRows) != 2 {
		t.Fatalf("expected header + 1 audit CSV row, got %d", len(auditRows))
	}
	if strings.Join(auditRows[0], ",") != "timestamp,channel_id,category,action" {
		t.Fatalf("unexpected audit_actions.csv header: %v", auditRows[0])
	}
	if auditRows[1][1] != wantOwnedID || auditRows[1][2] != "entries" || auditRows[1][3] != "entry.removed" {
		t.Fatalf("unexpected audit_actions.csv row: %v", auditRows[1])
	}
	if _, err := time.Parse(time.RFC3339, auditRows[1][0]); err != nil {
		t.Fatalf("expected RFC3339 audit timestamp, got %q: %v", auditRows[1][0], err)
	}
}

func TestProfileExportHandlesMinimalUserWithNoLinkedAccountsOrEntries(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "minimal_viewer"
		u.DisplayName = "MinimalViewer"
	})

	res := client.ActingAs(&user).
		Get("/profile/export").
		AssertOK()

	files := readZipFiles(t, []byte(res.Body))
	var account map[string]any
	if err := json.Unmarshal(files["account.json"], &account); err != nil {
		t.Fatalf("unmarshal account.json: %v", err)
	}

	connections := account["connectedAccounts"].(map[string]any)
	if connections["steam"] != nil || connections["patreon"] != nil {
		t.Fatalf("expected null connected accounts, got %+v", connections)
	}
	if account["ownedChannel"] != nil {
		t.Fatalf("expected null ownedChannel, got %v", account["ownedChannel"])
	}
	if entries, ok := account["allowlistEntries"].([]any); !ok || len(entries) != 0 {
		t.Fatalf("expected empty array allowlistEntries, got %#v", account["allowlistEntries"])
	}
	if memberships, ok := account["channelMemberships"].([]any); !ok || len(memberships) != 0 {
		t.Fatalf("expected empty array channelMemberships, got %#v", account["channelMemberships"])
	}

	for _, csvName := range []string{"allowlist_entries.csv", "channel_memberships.csv", "audit_actions.csv"} {
		rows := readCSVRows(t, files[csvName])
		if len(rows) != 1 {
			t.Fatalf("expected header-only CSV for %s, got %d rows", csvName, len(rows))
		}
	}
}

func TestProfileExportNeutralizesCSVFormulas(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "csv_tester"
	})
	ch := client.Create(factories.Channel)
	client.Create(factories.ListEntry, func(e *models.ListEntry) {
		e.ChannelID = ch.ID
		e.UserID = &user.ID
		e.Username = "=CMD|test"
		e.Valid = true
	})

	res := client.ActingAs(&user).
		Get("/profile/export").
		AssertOK()

	files := readZipFiles(t, []byte(res.Body))

	var account map[string]any
	if err := json.Unmarshal(files["account.json"], &account); err != nil {
		t.Fatalf("unmarshal account.json: %v", err)
	}
	entriesJSON := account["allowlistEntries"].([]any)
	entryObj := entriesJSON[0].(map[string]any)
	if entryObj["username"] != "=CMD|test" {
		t.Fatalf("expected account.json to preserve exact username =CMD|test, got %v", entryObj["username"])
	}

	entryRows := readCSVRows(t, files["allowlist_entries.csv"])
	if len(entryRows) != 2 {
		t.Fatalf("expected header + 1 entry CSV row, got %d", len(entryRows))
	}
	if entryRows[1][3] != "'=CMD|test" {
		t.Fatalf("expected CSV username '=CMD|test, got %q", entryRows[1][3])
	}
}

func readZipFiles(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open zip reader: %v", err)
	}
	files := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %q: %v", f.Name, err)
		}
		content, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %q: %v", f.Name, err)
		}
		files[f.Name] = content
	}
	return files
}

func readCSVRows(t *testing.T, data []byte) [][]string {
	t.Helper()
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	return rows
}
