package feature_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
)

func TestChannelAndAdminPolicyMatrix(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	owner := client.Create(factories.TwitchUser.State(factories.Partner))
	ch := client.Create(factories.Channel.For(owner, "owner"))

	manager := client.Create(factories.TwitchUser)
	client.Create(factories.ChannelMember.For(ch).For(manager, "user"), func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleManager
	})

	mod := client.Create(factories.TwitchUser)
	client.Create(factories.ChannelMember.For(ch).For(mod, "user"), func(m *models.ChannelMember) {
		m.Role = models.ChannelRoleModerator
	})

	stranger := client.Create(factories.TwitchUser)
	admin := client.Create(factories.TwitchUser.State(factories.Admin))

	type check struct {
		name    string
		ability auth.Ability[models.TwitchUser]
		want    map[string]bool
	}

	actors := map[string]*models.TwitchUser{
		"stranger":  &stranger,
		"moderator": &mod,
		"manager":   &manager,
		"owner":     &owner,
		"admin":     &admin,
	}

	matrix := []check{
		{
			name:    "ViewChannel",
			ability: policies.ViewChannel(&ch),
			want:    map[string]bool{"stranger": false, "moderator": true, "manager": true, "owner": true, "admin": true},
		},
		{
			name:    "ViewChannelLinks",
			ability: policies.ViewChannelLinks(&ch),
			want:    map[string]bool{"stranger": false, "moderator": true, "manager": true, "owner": true, "admin": true},
		},
		{
			name:    "TriggerChannelSync",
			ability: policies.TriggerChannelSync(&ch),
			want:    map[string]bool{"stranger": false, "moderator": true, "manager": true, "owner": true, "admin": true},
		},
		{
			name:    "ManageChannelEntries",
			ability: policies.ManageChannelEntries(&ch),
			want:    map[string]bool{"stranger": false, "moderator": true, "manager": true, "owner": true, "admin": true},
		},
		{
			name:    "UpdateChannelSettings",
			ability: policies.UpdateChannelSettings(&ch),
			want:    map[string]bool{"stranger": false, "moderator": false, "manager": true, "owner": true, "admin": true},
		},
		{
			name:    "ManageChannelIntegrations",
			ability: policies.ManageChannelIntegrations(&ch),
			want:    map[string]bool{"stranger": false, "moderator": false, "manager": false, "owner": true, "admin": true},
		},
		{
			name:    "ManageChannelMembers",
			ability: policies.ManageChannelMembers(&ch),
			want:    map[string]bool{"stranger": false, "moderator": false, "manager": false, "owner": true, "admin": true},
		},
		{
			name:    "ViewAdminDashboard",
			ability: policies.ViewAdminDashboard(),
			want:    map[string]bool{"stranger": false, "moderator": false, "manager": false, "owner": false, "admin": true},
		},
	}

	for _, c := range matrix {
		t.Run(c.name, func(t *testing.T) {
			for actorName, actor := range actors {
				err := c.ability(ctx, actor)
				gotAllowed := err == nil
				if gotAllowed != c.want[actorName] {
					t.Errorf("%s for %s: allowed=%v (err=%v), want %v", c.name, actorName, gotAllowed, err, c.want[actorName])
				}
			}
		})
	}
}
