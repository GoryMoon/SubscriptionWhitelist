package commands

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type AdminGrant struct{}

func (*AdminGrant) Name() string { return "admin:grant" }
func (*AdminGrant) Description() string {
	return "Grant global admin role to a Twitch user by name or UID"
}

func (*AdminGrant) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "user", Description: "Twitch login name or numeric UID", Required: true},
	}
}

func (*AdminGrant) Run(ctx context.Context, c *console.Console) error {
	return setUserGlobalRole(ctx, c, c.Args[0], models.GlobalRoleAdmin)
}

type AdminRevoke struct{}

func (*AdminRevoke) Name() string { return "admin:revoke" }
func (*AdminRevoke) Description() string {
	return "Revoke global admin role from a Twitch user by name or UID"
}

func (*AdminRevoke) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "user", Description: "Twitch login name or numeric UID", Required: true},
	}
}

func (*AdminRevoke) Run(ctx context.Context, c *console.Console) error {
	return setUserGlobalRole(ctx, c, c.Args[0], models.GlobalRoleUser)
}

func setUserGlobalRole(ctx context.Context, c *console.Console, identifier string, role models.GlobalRole) error {
	target := strings.TrimSpace(identifier)
	if target == "" {
		return fmt.Errorf("twitch user identifier must not be empty")
	}

	users, err := model.Query[models.TwitchUser]().
		WhereEq("name", strings.ToLower(target)).
		OrWhereEq("uid", target).
		Get(ctx)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		return fmt.Errorf("twitch user %q not found", target)
	}
	if len(users) > 1 {
		return fmt.Errorf("twitch user %q is ambiguous (%d matches); pass the numeric Twitch UID instead", target, len(users))
	}

	user := users[0]
	if err := model.Update(ctx, &user, db.Values{"role": role}); err != nil {
		return fmt.Errorf("update role for %q: %w", user.Name, err)
	}

	if role == models.GlobalRoleAdmin {
		c.Successf("Granted admin role to %s (uid=%s).", user.Name, user.UID)
	} else {
		c.Successf("Revoked admin role from %s (uid=%s).", user.Name, user.UID)
	}

	return nil
}
