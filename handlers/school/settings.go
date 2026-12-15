package school

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/moduleapi"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

var settingsTabs = []string{"profile", "branding", "modules"}

type settingsIndexQuery struct {
	Tab string `json:"tab"`
}

// ProfileSettingsForm edits the school identity.
type ProfileSettingsForm struct {
	Name          string `json:"name"`
	ShortName     string `json:"short_name"`
	LegalName     string `json:"legal_name"`
	NPSN          string `json:"npsn"`
	Accreditation string `json:"accreditation"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
}

// Rules validates the profile body.
func (f *ProfileSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.ShortName, rule.Max(50)),
		rule.Field(&f.LegalName, rule.Max(150)),
		rule.Field(&f.NPSN, rule.Max(20)),
		rule.Field(&f.Accreditation, rule.Max(10)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Email, rule.Max(150)),
	)
}

// BrandingSettingsForm edits the school's display branding.
type BrandingSettingsForm struct {
	DisplayName string `json:"display_name"`
	Tagline     string `json:"tagline"`
	Motto       string `json:"motto"`
	Theme       string `json:"theme"`
}

// Rules validates the branding body.
func (f *BrandingSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DisplayName, rule.Max(100)),
		rule.Field(&f.Tagline, rule.Max(150)),
		rule.Field(&f.Motto, rule.Max(150)),
		rule.Field(&f.Theme, rule.Max(40)),
	)
}

// Settings renders the school settings tabs.
func Settings(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params settingsIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	tab := params.Tab
	valid := false
	for _, candidate := range settingsTabs {
		if candidate == tab {
			valid = true
		}
	}
	if !valid {
		tab = "profile"
	}

	domains, err := model.Query[platformmodels.SchoolDomain]().WhereEq("school_id", school.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	branding, err := platform.Branding(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := model.Query[platformmodels.SchoolModule]().WhereEq("school_id", school.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	enabled := map[string]bool{}
	for _, row := range rows {
		if row.Status == platformmodels.ModuleStatusEnabled {
			enabled[row.ModuleKey] = true
		}
	}

	registry := moduleapi.FromRegistry(r)
	modules := make([]inertia.Props, 0)
	if registry != nil {
		for _, meta := range registry.Metadata() {
			modules = append(modules, inertia.Props{
				"key":         meta.Key,
				"name":        meta.Name,
				"description": meta.Description,
				"tier":        meta.Tier,
				"required":    meta.Required,
				"enabled":     meta.Required || enabled[meta.Key],
			})
		}
	}

	return inertia.Render("School/Admin/Settings/Index", inertia.Props{
		"tab": tab,
		"profile": inertia.Props{
			"id":            school.ID,
			"name":          school.Name,
			"shortName":     textOrEmpty(school.ShortName),
			"slug":          school.Slug,
			"type":          school.SchoolType,
			"legalName":     textOrEmpty(school.LegalName),
			"npsn":          textOrEmpty(school.NPSN),
			"accreditation": textOrEmpty(school.Accreditation),
			"phone":         textOrEmpty(school.Phone),
			"email":         textOrEmpty(school.Email),
			"timezone":      school.Timezone,
			"locale":        school.Locale,
			"status":        school.Status,
		},
		"branding": branding,
		"domains":  domains,
		"modules":  modules,
	})
}

// UpdateSettingsProfile saves the school identity.
func UpdateSettingsProfile(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := platform.UpdateSchoolProfile(r, platform.SchoolProfileInput{
		Name:          form.Name,
		ShortName:     form.ShortName,
		LegalName:     form.LegalName,
		NPSN:          form.NPSN,
		Accreditation: form.Accreditation,
		Phone:         form.Phone,
		Email:         form.Email,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("name", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Profil sekolah diperbarui.")
}

// UpdateSettingsBranding saves display name, tagline, motto, and theme.
func UpdateSettingsBranding(r *web.Request) *web.Response {
	form, err := r.Validate[BrandingSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := platform.UpdateBranding(r, platform.BrandingInput{
		DisplayName: form.DisplayName,
		Tagline:     form.Tagline,
		Motto:       form.Motto,
		Theme:       form.Theme,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("display_name", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Branding sekolah diperbarui.")
}

// ToggleModule enables or disables one module for the school.
func ToggleModule(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	key := r.PathValue("module")
	registry := moduleapi.FromRegistry(r)
	if registry == nil {
		return web.Abort(http.StatusNotFound)
	}
	module, known := registry.Module(key)
	if !known {
		return web.Abort(http.StatusNotFound)
	}
	if module.Metadata().Required {
		return web.Back().With("error", "Modul inti selalu aktif.")
	}

	row, err := model.Query[platformmodels.SchoolModule]().WhereEq("school_id", school.ID).WhereEq("module_key", key).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	enabled := err == nil && row.Status == platformmodels.ModuleStatusEnabled

	if enabled {
		if _, err := platform.DisableModule(r, school.ID, key, "manual"); err != nil {
			return web.Fail(err)
		}
	} else {
		if _, err := platform.EnableModule(r, school.ID, key, "manual"); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back().With("status", "Status modul diperbarui.")
}

func textOrEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
