package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	appmodels "app/models"
	platformmodels "app/modules/platform/models"
)

// PlatformAdmin grants, changes, or revokes a user's platform role.
type PlatformAdmin struct {
	email  string
	role   string
	revoke bool
}

func (*PlatformAdmin) Name() string { return "platform:admin" }
func (*PlatformAdmin) Description() string {
	return "Grant, change, or revoke a platform administrator"
}

func (c *PlatformAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.email, "email", "", "User email")
	flags.StringVar(&c.role, "role", "", "Platform role: admin or support")
	flags.BoolVar(&c.revoke, "revoke", false, "Revoke platform access")
}

func (c *PlatformAdmin) Run(ctx context.Context, out *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(c.email))
	user, err := model.Query[appmodels.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return fmt.Errorf("pengguna dengan email %s tidak ditemukan", email)
		}

		return err
	}

	admin, err := model.Query[platformmodels.PlatformAdmin]().WhereEq("user_id", user.ID).First(ctx)
	exists := err == nil
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	if c.revoke {
		if !exists {
			return fmt.Errorf("pengguna %s bukan admin platform", email)
		}
		if err := model.Update(ctx, &admin, db.Values{"is_active": false}); err != nil {
			return err
		}

		out.Successf("Akses platform %s dicabut.", user.Email)

		return nil
	}

	role := platformmodels.PlatformRole(strings.TrimSpace(c.role))
	if !role.Valid() {
		return fmt.Errorf("role platform harus admin atau support")
	}

	if exists {
		if err := model.Update(ctx, &admin, db.Values{"role": role, "is_active": true}); err != nil {
			return err
		}
	} else {
		admin = platformmodels.PlatformAdmin{UserID: user.ID, Role: role, IsActive: true}
		if err := model.Create(ctx, &admin); err != nil {
			return err
		}
	}

	out.Successf("Platform admin %s aktif dengan role %s.", user.Email, role)

	return nil
}
