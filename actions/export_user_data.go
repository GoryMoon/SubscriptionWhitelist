package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/publicid"
)

const userDataExportVersion = "1.0"

// BuildUserDataExport packages a portable GDPR Article 20 snapshot of the
// authenticated user's own personal data as a UTF-8 ZIP archive. Secrets
// (OAuth/remember tokens) and third-party personal data (other subscribers'
// entries, other channel members, and audit log targets/metadata) are excluded.
func BuildUserDataExport(ctx context.Context, user *models.TwitchUser, siteURL string) ([]byte, string, error) {
	if err := model.Load(ctx, user, "steam", "patreon", "owned_channel"); err != nil {
		return nil, "", fmt.Errorf("export user data: load user relations: %w", err)
	}

	entries, err := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: load list entries: %w", err)
	}
	if len(entries) > 0 {
		if err := model.LoadMany(ctx, entries, "minecraft", "channel"); err != nil {
			return nil, "", fmt.Errorf("export user data: load entry relations: %w", err)
		}
	}

	memberships, err := model.Query[models.ChannelMember]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: load channel memberships: %w", err)
	}
	if len(memberships) > 0 {
		if err := model.LoadMany(ctx, memberships, "channel"); err != nil {
			return nil, "", fmt.Errorf("export user data: load membership channels: %w", err)
		}
	}

	auditLogs, err := model.Query[models.AuditLog]().
		WhereEq("actor_user_id", user.ID).
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: load audit actions: %w", err)
	}

	ownerNames, err := loadChannelOwnerNames(ctx, entries, memberships)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: load channel owners: %w", err)
	}

	svc := services.From(ctx)
	ids := svc.IDs
	now := time.Now().UTC()

	userPublicID, err := ids.EncodeUser(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: encode user id: %w", err)
	}

	scopes := slices.Clone(user.Scopes.V)
	if scopes == nil {
		scopes = []string{}
	}

	ownedChannel, err := buildOwnedChannelExport(ids, user.OwnedChannel)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: %w", err)
	}

	membershipExports, err := buildMembershipExports(ids, memberships, ownerNames)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: %w", err)
	}

	entryExports, err := buildEntryExports(ids, entries, ownerNames)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: %w", err)
	}

	auditRows, err := buildAuditExports(ids, auditLogs)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: %w", err)
	}

	payload := userExportPayload{
		ExportVersion: userDataExportVersion,
		ExportedAt:    formatRFC3339(now),
		Service:       "Sublist",
		SiteURL:       siteURL,
		Account: userExportAccount{
			PublicID:        userPublicID,
			TwitchUID:       user.UID,
			Login:           user.Name,
			DisplayName:     user.DisplayName,
			AvatarURL:       user.AvatarURL,
			BroadcasterType: user.BroadcasterType,
			Role:            string(user.Role),
			GrantedScopes:   scopes,
			CreatedAt:       formatRFC3339(user.CreatedAt),
			UpdatedAt:       formatRFC3339(user.UpdatedAt),
		},
		ConnectedAccounts: userExportConnections{
			Steam:   buildSteamExport(user.Steam),
			Patreon: buildPatreonExport(user.Patreon),
		},
		OwnedChannel:       ownedChannel,
		ChannelMemberships: membershipExports,
		AllowlistEntries:   entryExports,
	}

	archive, err := buildExportZip(payload, auditRows, now)
	if err != nil {
		return nil, "", fmt.Errorf("export user data: build zip: %w", err)
	}

	filename := fmt.Sprintf("sublist-data-export-%s-%s.zip", sanitizeExportLogin(user.Name), now.Format("2006-01-02"))
	return archive, filename, nil
}

func buildOwnedChannelExport(ids *publicid.Coder, ch *models.Channel) (*userExportOwnedChannel, error) {
	if ch == nil {
		return nil, nil
	}

	channelPublicID, err := ids.EncodeChannel(ch.ID)
	if err != nil {
		return nil, fmt.Errorf("encode owned channel id: %w", err)
	}

	plans := ch.AllowedPlans()
	planStrings := make([]string, len(plans))
	for i, plan := range plans {
		planStrings[i] = string(plan)
	}

	return &userExportOwnedChannel{
		PublicID:         channelPublicID,
		LegacyHashid:     ch.LegacyHashid,
		Enabled:          ch.Enabled,
		ValidPlans:       planStrings,
		AutoSync:         ch.AutoSync,
		SyncOption:       string(ch.SyncOption),
		GracePeriodHours: ch.GracePeriodHours,
		TokenValid:       ch.TokenValid,
		TotalRequests:    ch.Requests,
		LastSyncedAt:     formatOptionalRFC3339(ch.LastSyncedAt),
		CreatedAt:        formatRFC3339(ch.CreatedAt),
		UpdatedAt:        formatRFC3339(ch.UpdatedAt),
	}, nil
}

func buildMembershipExports(ids *publicid.Coder, memberships []models.ChannelMember, ownerNames map[int64]string) ([]userExportMembership, error) {
	out := make([]userExportMembership, 0, len(memberships))
	for _, membership := range memberships {
		channelPublicID, err := ids.EncodeChannel(membership.ChannelID)
		if err != nil {
			return nil, fmt.Errorf("encode membership channel id: %w", err)
		}
		out = append(out, userExportMembership{
			ChannelID:   channelPublicID,
			ChannelName: resolveChannelOwnerName(membership.Channel, ownerNames),
			Role:        string(membership.Role),
			JoinedAt:    formatRFC3339(membership.CreatedAt),
			UpdatedAt:   formatRFC3339(membership.UpdatedAt),
		})
	}
	return out, nil
}

func buildEntryExports(ids *publicid.Coder, entries []models.ListEntry, ownerNames map[int64]string) ([]userExportEntry, error) {
	out := make([]userExportEntry, 0, len(entries))
	for _, entry := range entries {
		entryPublicID, err := ids.EncodeEntry(entry.ID)
		if err != nil {
			return nil, fmt.Errorf("encode entry id: %w", err)
		}
		channelPublicID, err := ids.EncodeChannel(entry.ChannelID)
		if err != nil {
			return nil, fmt.Errorf("encode entry channel id: %w", err)
		}
		var mcUUID *string
		var mcUsername *string
		if entry.Minecraft != nil {
			uuid := entry.Minecraft.UUID
			name := entry.Minecraft.Username
			mcUUID = &uuid
			mcUsername = &name
		}
		out = append(out, userExportEntry{
			EntryID:           entryPublicID,
			ChannelID:         channelPublicID,
			ChannelName:       resolveChannelOwnerName(entry.Channel, ownerNames),
			Username:          entry.Username,
			MinecraftUUID:     mcUUID,
			MinecraftUsername: mcUsername,
			SteamLinked:       entry.SteamID != nil,
			Valid:             entry.Valid,
			InvalidatedAt:     formatOptionalRFC3339(entry.InvalidatedAt),
			CreatedAt:         formatRFC3339(entry.CreatedAt),
			UpdatedAt:         formatRFC3339(entry.UpdatedAt),
		})
	}
	return out, nil
}

func buildAuditExports(ids *publicid.Coder, auditLogs []models.AuditLog) ([]userExportAuditAction, error) {
	out := make([]userExportAuditAction, 0, len(auditLogs))
	for _, log := range auditLogs {
		channelPublicID, err := ids.EncodeChannel(log.ChannelID)
		if err != nil {
			return nil, fmt.Errorf("encode audit channel id: %w", err)
		}
		out = append(out, userExportAuditAction{
			Timestamp: formatRFC3339(log.CreatedAt),
			ChannelID: channelPublicID,
			Category:  string(log.Category),
			Action:    log.Action,
		})
	}
	return out, nil
}

func loadChannelOwnerNames(ctx context.Context, entries []models.ListEntry, memberships []models.ChannelMember) (map[int64]string, error) {
	seen := make(map[int64]struct{})
	ownerIDs := make([]int64, 0)

	addOwner := func(ch *models.Channel) {
		if ch == nil || ch.OwnerUserID == nil {
			return
		}
		id := *ch.OwnerUserID
		if _, exists := seen[id]; exists {
			return
		}
		seen[id] = struct{}{}
		ownerIDs = append(ownerIDs, id)
	}

	for i := range entries {
		addOwner(entries[i].Channel)
	}
	for i := range memberships {
		addOwner(memberships[i].Channel)
	}

	names := make(map[int64]string, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return names, nil
	}

	owners, err := model.Query[models.TwitchUser]().
		WhereIn("id", ownerIDs).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, owner := range owners {
		names[owner.ID] = owner.Name
	}

	return names, nil
}

func resolveChannelOwnerName(ch *models.Channel, ownerNames map[int64]string) string {
	if ch == nil || ch.OwnerUserID == nil {
		return ""
	}
	return ownerNames[*ch.OwnerUserID]
}

func buildSteamExport(steam *models.SteamUser) *userExportSteam {
	if steam == nil {
		return nil
	}
	return &userExportSteam{
		SteamID:    steam.SteamID,
		Name:       steam.Name,
		ProfileURL: steam.ProfileURL,
		LinkedAt:   formatRFC3339(steam.CreatedAt),
		UpdatedAt:  formatRFC3339(steam.UpdatedAt),
	}
}

func buildPatreonExport(patreon *models.PatreonUser) *userExportPatreon {
	if patreon == nil {
		return nil
	}
	return &userExportPatreon{
		PatreonID:  patreon.PatreonID,
		Vanity:     patreon.Vanity,
		URL:        patreon.URL,
		CampaignID: patreon.CampaignID,
		TokenValid: patreon.TokenValid,
		LinkedAt:   formatRFC3339(patreon.CreatedAt),
		UpdatedAt:  formatRFC3339(patreon.UpdatedAt),
	}
}

func buildExportZip(payload userExportPayload, auditRows []userExportAuditAction, exportedAt time.Time) ([]byte, error) {
	accountJSON, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}
	accountJSON = append(accountJSON, '\n')

	entriesCSV, err := buildEntriesCSV(payload.AllowlistEntries)
	if err != nil {
		return nil, err
	}

	membershipsCSV, err := buildMembershipsCSV(payload.ChannelMemberships)
	if err != nil {
		return nil, err
	}

	auditCSV, err := buildAuditCSV(auditRows)
	if err != nil {
		return nil, err
	}

	readme := buildExportReadme(payload)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := []struct {
		name string
		data []byte
	}{
		{name: "README.txt", data: []byte(readme)},
		{name: "account.json", data: accountJSON},
		{name: "allowlist_entries.csv", data: entriesCSV},
		{name: "channel_memberships.csv", data: membershipsCSV},
		{name: "audit_actions.csv", data: auditCSV},
	}

	for _, file := range files {
		header := &zip.FileHeader{
			Name:     file.name,
			Method:   zip.Deflate,
			Modified: exportedAt,
		}
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write(file.data); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func buildEntriesCSV(entries []userExportEntry) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"entry_id",
		"channel_id",
		"channel_name",
		"username",
		"minecraft_uuid",
		"minecraft_username",
		"steam_linked",
		"valid",
		"invalidated_at",
		"created_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if err := w.Write([]string{
			entry.EntryID,
			entry.ChannelID,
			neutralizeCSVCell(entry.ChannelName),
			neutralizeCSVCell(entry.Username),
			derefString(entry.MinecraftUUID),
			neutralizeCSVCell(derefString(entry.MinecraftUsername)),
			strconv.FormatBool(entry.SteamLinked),
			strconv.FormatBool(entry.Valid),
			derefString(entry.InvalidatedAt),
			entry.CreatedAt,
			entry.UpdatedAt,
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func buildMembershipsCSV(memberships []userExportMembership) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"channel_id",
		"channel_name",
		"role",
		"joined_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}

	for _, m := range memberships {
		if err := w.Write([]string{
			m.ChannelID,
			neutralizeCSVCell(m.ChannelName),
			m.Role,
			m.JoinedAt,
			m.UpdatedAt,
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func buildAuditCSV(rows []userExportAuditAction) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"timestamp",
		"channel_id",
		"category",
		"action",
	}); err != nil {
		return nil, err
	}

	for _, row := range rows {
		if err := w.Write([]string{
			row.Timestamp,
			row.ChannelID,
			row.Category,
			neutralizeCSVCell(row.Action),
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}

func buildExportReadme(payload userExportPayload) string {
	var b strings.Builder
	b.WriteString("Sublist Personal Data Export\n")
	b.WriteString("============================\n\n")
	_, _ = fmt.Fprintf(&b, "Service:        %s (%s)\n", payload.Service, payload.SiteURL)
	_, _ = fmt.Fprintf(&b, "Export version: %s\n", payload.ExportVersion)
	_, _ = fmt.Fprintf(&b, "Exported at:    %s (UTC, ISO 8601 / RFC 3339)\n", payload.ExportedAt)
	_, _ = fmt.Fprintf(&b, "Account:        %s (public ID: %s)\n\n", payload.Account.Login, payload.Account.PublicID)

	b.WriteString("GDPR Notice\n")
	b.WriteString("-----------\n")
	b.WriteString("This archive is provided to fulfill your Right of Access (GDPR Article 15)\n")
	b.WriteString("and Right to Data Portability (GDPR Article 20). All files use UTF-8 encoding\n")
	b.WriteString("and ISO 8601 timestamps in UTC (RFC 3339).\n\n")

	b.WriteString("Files Included\n")
	b.WriteString("--------------\n")
	b.WriteString("1. README.txt               - This guide describing fields, enums, and exclusions.\n")
	b.WriteString("2. account.json             - Structured JSON with your profile, linked accounts,\n")
	b.WriteString("                              owned channel settings (if any), channel memberships,\n")
	b.WriteString("                              and your own allowlist entries.\n")
	b.WriteString("3. allowlist_entries.csv    - Flat CSV of your own allowlist entries across channels.\n")
	b.WriteString("4. channel_memberships.csv  - Flat CSV of channels where you hold a role.\n")
	b.WriteString("5. audit_actions.csv        - Flat CSV of audit log actions you performed.\n\n")

	b.WriteString("Field & Enum Reference\n")
	b.WriteString("----------------------\n")
	b.WriteString("- publicId / channelId / entryId:\n")
	b.WriteString("    Stable public Sqid identifiers used by Sublist.\n")
	b.WriteString("- legacyHashid:\n")
	b.WriteString("    Optional v1 channel identifier preserved for backwards compatibility.\n")
	b.WriteString("- role (account):\n")
	b.WriteString("    \"user\"  = standard Sublist account\n")
	b.WriteString("    \"admin\" = global administrator\n")
	b.WriteString("- broadcasterType:\n")
	b.WriteString("    \"\"          = viewer / non-broadcaster\n")
	b.WriteString("    \"affiliate\" = Twitch Affiliate\n")
	b.WriteString("    \"partner\"   = Twitch Partner\n")
	b.WriteString("- validPlans (ownedChannel):\n")
	b.WriteString("    \"1000\" = Twitch Tier 1 / Prime\n")
	b.WriteString("    \"2000\" = Twitch Tier 2\n")
	b.WriteString("    \"3000\" = Twitch Tier 3\n")
	b.WriteString("- syncOption (ownedChannel):\n")
	b.WriteString("    \"daily\"        = sync once per day\n")
	b.WriteString("    \"twice_weekly\" = sync twice per week\n")
	b.WriteString("    \"weekly\"       = sync once per week\n")
	b.WriteString("- role (channel_memberships):\n")
	b.WriteString("    \"owner\"     = channel owner\n")
	b.WriteString("    \"manager\"   = delegated channel manager\n")
	b.WriteString("    \"moderator\" = delegated channel moderator\n")
	b.WriteString("- category (audit_actions):\n")
	b.WriteString("    \"settings\" | \"entries\" | \"sync\" | \"imports\" | \"members\"\n")
	b.WriteString("- valid (allowlist_entries):\n")
	b.WriteString("    true if your subscription was valid at the last sync; false otherwise.\n\n")

	b.WriteString("Privacy & Security Exclusions\n")
	b.WriteString("-----------------------------\n")
	b.WriteString("In accordance with security best practices and GDPR Article 20(4) (protecting\n")
	b.WriteString("the rights and freedoms of others), the following are intentionally excluded:\n")
	b.WriteString("- OAuth access tokens, refresh tokens, and session remember tokens.\n")
	b.WriteString("- Other subscribers' allowlist entries on a channel you own or manage.\n")
	b.WriteString("- Other users' identities in channel memberships (including who invited you).\n")
	b.WriteString("- Audit log target values and metadata payloads, which may reference other\n")
	b.WriteString("  users' usernames or IDs.\n\n")

	b.WriteString("To delete your account or review your privacy rights, visit:\n")
	_, _ = fmt.Fprintf(&b, "- Profile:        %s/profile\n", payload.SiteURL)
	_, _ = fmt.Fprintf(&b, "- Privacy Policy: %s/privacy\n", payload.SiteURL)
	return b.String()
}

func sanitizeExportLogin(login string) string {
	var b strings.Builder
	for _, r := range login {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '_',
			r == '-':
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "user"
	}
	return b.String()
}

func formatRFC3339(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatOptionalRFC3339(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := formatRFC3339(*t)
	return &formatted
}

func neutralizeCSVCell(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

type userExportPayload struct {
	ExportVersion      string                  `json:"exportVersion"`
	ExportedAt         string                  `json:"exportedAt"`
	Service            string                  `json:"service"`
	SiteURL            string                  `json:"siteUrl"`
	Account            userExportAccount       `json:"account"`
	ConnectedAccounts  userExportConnections   `json:"connectedAccounts"`
	OwnedChannel       *userExportOwnedChannel `json:"ownedChannel"`
	ChannelMemberships []userExportMembership  `json:"channelMemberships"`
	AllowlistEntries   []userExportEntry       `json:"allowlistEntries"`
}

type userExportAccount struct {
	PublicID        string   `json:"publicId"`
	TwitchUID       string   `json:"twitchUid"`
	Login           string   `json:"login"`
	DisplayName     string   `json:"displayName"`
	AvatarURL       *string  `json:"avatarUrl"`
	BroadcasterType string   `json:"broadcasterType"`
	Role            string   `json:"role"`
	GrantedScopes   []string `json:"grantedScopes"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

type userExportConnections struct {
	Steam   *userExportSteam   `json:"steam"`
	Patreon *userExportPatreon `json:"patreon"`
}

type userExportSteam struct {
	SteamID    string `json:"steamId"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
	LinkedAt   string `json:"linkedAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type userExportPatreon struct {
	PatreonID  string  `json:"patreonId"`
	Vanity     *string `json:"vanity"`
	URL        *string `json:"url"`
	CampaignID *string `json:"campaignId"`
	TokenValid bool    `json:"tokenValid"`
	LinkedAt   string  `json:"linkedAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

type userExportOwnedChannel struct {
	PublicID         string   `json:"publicId"`
	LegacyHashid     *string  `json:"legacyHashid"`
	Enabled          bool     `json:"enabled"`
	ValidPlans       []string `json:"validPlans"`
	AutoSync         bool     `json:"autoSync"`
	SyncOption       string   `json:"syncOption"`
	GracePeriodHours int      `json:"gracePeriodHours"`
	TokenValid       bool     `json:"tokenValid"`
	TotalRequests    int64    `json:"totalRequests"`
	LastSyncedAt     *string  `json:"lastSyncedAt"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
}

type userExportMembership struct {
	ChannelID   string `json:"channelId"`
	ChannelName string `json:"channelName"`
	Role        string `json:"role"`
	JoinedAt    string `json:"joinedAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type userExportEntry struct {
	EntryID           string  `json:"entryId"`
	ChannelID         string  `json:"channelId"`
	ChannelName       string  `json:"channelName"`
	Username          string  `json:"username"`
	MinecraftUUID     *string `json:"minecraftUuid"`
	MinecraftUsername *string `json:"minecraftUsername"`
	SteamLinked       bool    `json:"steamLinked"`
	Valid             bool    `json:"valid"`
	InvalidatedAt     *string `json:"invalidatedAt"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         string  `json:"updatedAt"`
}

type userExportAuditAction struct {
	Timestamp string
	ChannelID string
	Category  string
	Action    string
}
