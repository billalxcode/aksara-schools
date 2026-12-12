package identity

import (
	"context"
	"net/http"
	"net/mail"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/identity/models"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

// ProvisionSchoolInput describes a school and its first administrator.
type ProvisionSchoolInput struct {
	School platform.CreateSchoolInput
	Admin  ProvisionAdminInput
}

// ProvisionAdminInput is the first administrator's account.
type ProvisionAdminInput struct {
	Name     string
	Email    string
	Password string
}

// ProvisionedSchool is what provisioning created.
type ProvisionedSchool struct {
	School     *platformmodels.School
	Admin      *appmodels.User
	Membership *models.SchoolMembership
}

// ProvisionSchool creates a school, its primary domain, the first admin
// account, and an active membership with the built-in school_admin role in one
// transaction. It grants no platform access.
func ProvisionSchool(ctx context.Context, in ProvisionSchoolInput) (*ProvisionedSchool, error) {
	name := strings.TrimSpace(in.Admin.Name)
	if name == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama admin wajib diisi.")
	}

	email := strings.ToLower(strings.TrimSpace(in.Admin.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Email admin tidak valid.")
	}

	if len(in.Admin.Password) < 8 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Password admin minimal 8 karakter.")
	}

	role, err := model.Query[models.Role]().
		WhereEq("key", "school_admin").
		WhereNull("school_id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Role bawaan school_admin belum tersedia.")
		}

		return nil, err
	}

	hashed, err := hash.Make(ctx, in.Admin.Password)
	if err != nil {
		return nil, err
	}

	result := &ProvisionedSchool{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		school, err := platform.CreateSchool(ctx, in.School)
		if err != nil {
			return err
		}

		admin := &appmodels.User{Name: name, Email: email, Password: hashed}
		if err := model.Create(ctx, admin); err != nil {
			if db.IsUniqueViolation(err) {
				return web.Errorf(http.StatusUnprocessableEntity, "Email admin sudah dipakai.")
			}

			return err
		}

		joined := date.Now(ctx).UTC()
		membership := &models.SchoolMembership{
			SchoolID: school.ID,
			UserID:   admin.ID,
			RoleID:   &role.ID,
			Status:   models.MembershipStatusActive,
			JoinedAt: &joined,
		}
		if err := model.Create(ctx, membership); err != nil {
			if db.IsUniqueViolation(err) {
				return web.Errorf(http.StatusUnprocessableEntity, "Admin sudah terdaftar pada sekolah lain.")
			}

			return err
		}

		result.School, result.Admin, result.Membership = school, admin, membership

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}
