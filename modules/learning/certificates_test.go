package learning_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth"

	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateCertificateType(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	certificateType, err := learning.CreateCertificateType(f.ctx, learning.CertificateTypeInput{Code: "penghargaan", Name: "Penghargaan", Description: "Untuk prestasi."})
	if err != nil {
		t.Fatal(err)
	}
	if certificateType.Code != "penghargaan" {
		t.Fatalf("type = %+v, want the stored code", certificateType)
	}

	types, err := learning.CertificateTypes(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 1 {
		t.Fatalf("types = %d, want 1", len(types))
	}
}

func TestCertificateTypeValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	cases := []learning.CertificateTypeInput{
		{Code: "Penghargaan", Name: "Penghargaan"},
		{Code: "penghargaan", Name: " "},
	}
	for _, in := range cases {
		if _, err := learning.CreateCertificateType(f.ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateCertificateType(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCertificateTypeDuplicate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	in := learning.CertificateTypeInput{Code: "penghargaan", Name: "Penghargaan"}
	if _, err := learning.CreateCertificateType(f.ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.CreateCertificateType(f.ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestIssueCertificate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)

	certificate, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{
		CertificateTypeID: certificateType.ID,
		StudentID:         &f.student.ID,
		Title:             "  Juara Kelas  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if certificate.Title != "Juara Kelas" {
		t.Fatalf("title = %q, want it trimmed", certificate.Title)
	}
	if certificate.Number == nil || !strings.HasPrefix(*certificate.Number, "CERT-") {
		t.Fatalf("number = %v, want a generated number", certificate.Number)
	}
	if certificate.VerificationCode == nil || len(*certificate.VerificationCode) != 40 {
		t.Fatalf("code = %v, want a 40-character code", certificate.VerificationCode)
	}
	if certificate.Status != learningmodels.CertificateStatusIssued {
		t.Fatalf("status = %q, want issued", certificate.Status)
	}
}

func TestIssueValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)

	cases := map[string]learning.CertificateInput{
		"empty title": {CertificateTypeID: certificateType.ID},
		"future date": {CertificateTypeID: certificateType.ID, Title: "Juara", IssuedOn: parseDate(t, "2999-01-01")},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := learning.IssueCertificate(f.ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestIssueTypeIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, other)

	if _, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, Title: "Juara"}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestIssueStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)

	if _, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, StudentID: &other.student.ID, Title: "Juara"}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCertificatesFilterStudent(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)

	other, err := people.CreateStudent(f.ctx, people.StudentInput{NIS: "2026777", Name: "Siswa Lain", Gender: peoplemodels.GenderFemale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}
	for _, studentID := range []int64{f.student.ID, other.ID} {
		if _, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, StudentID: &studentID, Title: "Juara"}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := learning.Certificates(f.ctx, f.student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID == nil || *rows[0].StudentID != f.student.ID {
		t.Fatalf("rows = %+v, want only the requested student", rows)
	}
}

func TestCertificateIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, other)

	certificate, err := learning.IssueCertificate(other.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, Title: "Juara"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.Certificate(f.ctx, certificate.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestRevokeCertificate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)
	certificate, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, Title: "Juara"})
	if err != nil {
		t.Fatal(err)
	}

	revoked, err := learning.RevokeCertificate(f.ctx, certificate.ID, "  Salah input  ")
	if err != nil {
		t.Fatal(err)
	}
	if revoked.Status != learningmodels.CertificateStatusRevoked || revoked.RevokedAt == nil {
		t.Fatalf("certificate = %+v, want revoked with a time", revoked)
	}
	if revoked.RevokeReason == nil || *revoked.RevokeReason != "Salah input" {
		t.Fatalf("reason = %v, want the trimmed reason", revoked.RevokeReason)
	}

	if _, err := learning.RevokeCertificate(f.ctx, certificate.ID, "Lagi"); !isStatus(err, 422) {
		t.Fatalf("second revoke error = %v, want 422", err)
	}
}

func TestRevokeValidatesReason(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)
	certificate, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, Title: "Juara"})
	if err != nil {
		t.Fatal(err)
	}

	for _, reason := range []string{" ", strings.Repeat("a", 256)} {
		if _, err := learning.RevokeCertificate(f.ctx, certificate.ID, reason); !isStatus(err, 422) {
			t.Errorf("reason %q error = %v, want 422", reason, err)
		}
	}
}

func TestVerifyCertificate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)
	certificate, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, StudentID: &f.student.ID, Title: "Juara Kelas"})
	if err != nil {
		t.Fatal(err)
	}

	verification, err := learning.VerifyCertificate(f.ctx, *certificate.VerificationCode)
	if err != nil {
		t.Fatal(err)
	}
	if verification.Title != "Juara Kelas" || verification.SchoolName != f.school.Name || verification.RecipientName != f.student.Name {
		t.Fatalf("verification = %+v, want the limited certificate fields", verification)
	}
	if verification.Number == "" || verification.Status != learningmodels.CertificateStatusIssued {
		t.Fatalf("verification = %+v, want a number and issued status", verification)
	}
}

func TestVerifyRevokedCertificate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	certificateType := certificateTypeIn(t, f)
	certificate, err := learning.IssueCertificate(f.ctx, learning.CertificateInput{CertificateTypeID: certificateType.ID, Title: "Juara"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.RevokeCertificate(f.ctx, certificate.ID, "Salah"); err != nil {
		t.Fatal(err)
	}

	verification, err := learning.VerifyCertificate(f.ctx, *certificate.VerificationCode)
	if err != nil {
		t.Fatal(err)
	}
	if verification.Status != learningmodels.CertificateStatusRevoked {
		t.Fatalf("status = %q, want revoked", verification.Status)
	}
}

func TestVerifyUnknownCode(t *testing.T) {
	client := testkit.New(t)

	if _, err := learning.VerifyCertificate(client.Context(), "tidakada"); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewCertificatesPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionCertificatesView)

	if allowed, err := auth.Can(ctx, policies.ViewCertificates(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewCertificates(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageCertificatesPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionCertificatesManage)

	if allowed, err := auth.Can(ctx, policies.ManageCertificates(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func certificateTypeIn(t *testing.T, f fixtures) learningmodels.CertificateType {
	t.Helper()

	certificateType, err := learning.CreateCertificateType(f.ctx, learning.CertificateTypeInput{Code: "penghargaan", Name: "Penghargaan"})
	if err != nil {
		t.Fatal(err)
	}

	return *certificateType
}
