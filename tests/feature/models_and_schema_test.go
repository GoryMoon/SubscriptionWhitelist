package feature_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestTwitchUserTokensAreEncryptedAtRestAndHiddenFromJSON(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.TwitchUser)
	if user.AccessToken == nil || user.AccessToken.Value == "" {
		t.Fatal("expected decrypted access token on created user")
	}
	plain := user.AccessToken.Value

	rawToken, err := db.SelectOne[string](ctx, "SELECT access_token FROM twitch_users WHERE id = ?", user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rawToken == plain || strings.Contains(rawToken, plain) {
		t.Errorf("expected access_token to be encrypted at rest, got plaintext %q", rawToken)
	}

	loaded, err := model.Find[models.TwitchUser](ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AccessToken == nil || loaded.AccessToken.Value != plain {
		t.Errorf("loaded access_token = %v, want %q", loaded.AccessToken, plain)
	}

	encoded, err := json.Marshal(loaded)
	if err != nil {
		t.Fatal(err)
	}
	jsonStr := string(encoded)
	for _, secret := range []string{"access_token", "refresh_token", "remember_token", plain} {
		if strings.Contains(jsonStr, secret) {
			t.Errorf("JSON output leaked %q: %s", secret, jsonStr)
		}
	}
}

func TestChannelLookupResolvesBySqidAndLegacyHashid(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	legacyHash := "kKVO8Qo42qabGB0ApwaEn"
	ch := client.Create(factories.Channel, func(c *models.Channel) {
		c.LegacyHashid = &legacyHash
	})

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		t.Fatal(err)
	}

	bySqid, err := actions.FindChannelByPublicID(ctx, sqid)
	if err != nil {
		t.Fatalf("FindChannelByPublicID(sqid) failed: %v", err)
	}
	if bySqid.ID != ch.ID {
		t.Errorf("bySqid.ID = %d, want %d", bySqid.ID, ch.ID)
	}

	byHash, err := actions.FindChannelByPublicID(ctx, legacyHash)
	if err != nil {
		t.Fatalf("FindChannelByPublicID(legacyHash) failed: %v", err)
	}
	if byHash.ID != ch.ID {
		t.Errorf("byHash.ID = %d, want %d", byHash.ID, ch.ID)
	}

	if _, err := actions.FindChannelByPublicID(ctx, "nonexistent-id-value"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows for unknown id, got %v", err)
	}
}

func TestRelationshipsConstraintsAndCascades(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	owner := client.Create(factories.TwitchUser.State(factories.Partner))
	ch := client.Create(factories.Channel.For(owner, "owner").State(factories.EnabledChannel))
	sub := client.Create(factories.TwitchUser)
	mc := client.Create(factories.MinecraftUser)
	steam := client.Create(factories.SteamUser.For(sub, "user"))
	client.Create(factories.PatreonUser.For(owner, "user"))
	client.Create(factories.ChannelMember.For(ch).For(owner, "user"), func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleOwner
	})

	entry := client.Create(factories.ListEntry.For(ch).For(sub, "user").For(mc, "minecraft").For(steam, "steam"))

	loaded, err := model.Query[models.ListEntry]().
		With("channel", "user", "minecraft", "steam").
		WhereEq("id", entry.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Channel == nil || loaded.User == nil || loaded.Minecraft == nil || loaded.Steam == nil {
		t.Fatalf("expected all relations loaded: %+v", loaded)
	}
	if !loaded.IsSubscriber() || loaded.IsCustom() {
		t.Error("expected subscriber entry")
	}

	// Duplicate (channel_id, username) must fail unique constraint.
	_, err = db.Exec(ctx, "INSERT INTO list_entries (channel_id, username, valid, created_at, updated_at) VALUES (?, ?, true, NOW(), NOW())", ch.ID, entry.Username)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected unique violation on duplicate (channel_id, username), got %v", err)
	}

	// Duplicate subscriber (channel_id, user_id) must fail partial unique index.
	_, err = db.Exec(ctx, "INSERT INTO list_entries (channel_id, user_id, username, valid, created_at, updated_at) VALUES (?, ?, 'second_name', true, NOW(), NOW())", ch.ID, sub.ID)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected unique violation on duplicate subscriber (channel_id, user_id), got %v", err)
	}

	// Multiple custom entries (user_id IS NULL) on the same channel must succeed.
	client.Create(factories.ListEntry.For(ch).State(factories.CustomEntry))
	client.Create(factories.ListEntry.For(ch).State(factories.CustomEntry))

	// Duplicate (channel_id, user_id) membership must fail unique constraint.
	_, err = db.Exec(ctx, "INSERT INTO channel_members (channel_id, user_id, role, created_at, updated_at) VALUES (?, ?, 'moderator', NOW(), NOW())", ch.ID, owner.ID)
	if !db.IsUniqueViolation(err) {
		t.Errorf("expected unique violation on duplicate channel_member, got %v", err)
	}

	// Deleting minecraft_user sets list_entries.minecraft_id = NULL.
	if err := model.Delete(ctx, &mc); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&entry)
	if entry.MinecraftID != nil {
		t.Errorf("expected minecraft_id to be NULL after delete, got %v", *entry.MinecraftID)
	}

	// Deleting owner cascades owned channel, channel_members, and list_entries.
	if err := model.Delete(ctx, &owner); err != nil {
		t.Fatal(err)
	}
	client.AssertModelMissing(&ch)
	client.AssertModelMissing(&entry)
}

func TestListEntryGracePeriodAndChannelAllowedPlans(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	inv12h := now.Add(-12 * time.Hour)
	inv72h := now.Add(-72 * time.Hour)

	if !(models.ListEntry{Valid: true}).IsEffectivelyValid(now, 0) {
		t.Error("valid entry should always be effectively valid")
	}
	if (models.ListEntry{Valid: false, InvalidatedAt: &inv12h}).IsEffectivelyValid(now, 0) {
		t.Error("expired entry with 0h grace should be invalid")
	}
	if !(models.ListEntry{Valid: false, InvalidatedAt: &inv12h}).IsEffectivelyValid(now, 48) {
		t.Error("expired entry 12h ago with 48h grace should stay valid")
	}
	if (models.ListEntry{Valid: false, InvalidatedAt: &inv72h}).IsEffectivelyValid(now, 48) {
		t.Error("expired entry 72h ago with 48h grace should be invalid")
	}

	ch := models.Channel{}
	if !ch.AllowsPlan("Prime") || !ch.AllowsPlan("3000") {
		t.Error("default nil valid_plans should allow all tiers")
	}
	plans := db.NewJSON([]models.SubTier{models.SubTier2, models.SubTier3})
	ch.ValidPlans = &plans
	if ch.AllowsPlan("Prime") || ch.AllowsPlan("1000") || !ch.AllowsPlan("2000") {
		t.Error("restricted valid_plans did not match expected tiers")
	}
	if ch.AllowsPlan("9999") {
		t.Error("unknown tier should not be allowed")
	}

	if tier, ok := models.NormalizeSubTier("Prime"); !ok || tier != models.SubTier1 {
		t.Errorf("NormalizeSubTier(Prime) = (%q, %v), want (%q, true)", tier, ok, models.SubTier1)
	}
	if !models.SyncOptionDaily.IsValid() || !models.SyncOptionTwiceWeekly.IsValid() || !models.SyncOptionWeekly.IsValid() {
		t.Error("expected canonical sync options to be valid")
	}
	if models.SyncOption("1day").IsValid() {
		t.Error("legacy sync option 1day should not be valid as canonical value")
	}
	if models.ParseLegacySyncOption("1day") != models.SyncOptionDaily ||
		models.ParseLegacySyncOption("2day") != models.SyncOptionTwiceWeekly ||
		models.ParseLegacySyncOption("7day") != models.SyncOptionWeekly {
		t.Error("ParseLegacySyncOption did not map legacy values to canonical options")
	}
}
