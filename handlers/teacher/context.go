package teacher

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// teacherFromUser resolves the linked teacher of the logged-in user. A tenant
// is required and a member without a teacher row gets 403.
func teacherFromUser(r *web.Request) (*peoplemodels.Teacher, int64, *web.Response) {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return nil, 0, platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	user := models.CurrentUser(r)
	if user == nil {
		return nil, 0, web.Abort(http.StatusForbidden)
	}

	teacher, err := model.Query[peoplemodels.Teacher]().
		WhereEq("school_id", school.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, 0, platform.AbortRequest(r, http.StatusForbidden, "forbidden", "Akun belum terhubung ke data guru.")
		}

		return nil, 0, web.Fail(err)
	}

	return &teacher, school.ID, nil
}

func currentUserOf(r *web.Request) *models.User {
	return models.CurrentUser(r)
}
