package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminGrantAndRevokeCommands(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.TwitchUser, func(u *models.TwitchUser) {
		u.Name = "gorymoon"
		u.UID = "424242"
	})

	client.Command("admin:grant GoryMoon").
		AssertSuccessful().
		AssertErrorOutputContains("Granted admin role")

	client.Refresh(&user)
	if !user.IsAdmin() {
		t.Fatalf("expected user role admin after admin:grant, got %q", user.Role)
	}

	client.Command("admin:revoke 424242").
		AssertSuccessful().
		AssertErrorOutputContains("Revoked admin role")

	client.Refresh(&user)
	if user.IsAdmin() {
		t.Fatalf("expected user role user after admin:revoke, got %q", user.Role)
	}

	client.Command("admin:grant nonexistent_user").AssertFailed()
}
