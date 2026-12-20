package serviceauth

import (
	"context"
	"testing"

	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
)

type fakeAuthRepo struct {
	role      entity.Roles
	created   *entity.Users
	roleQuery string
}

func (f *fakeAuthRepo) Login(ctx context.Context, email string) (*entity.Users, error) {
	return nil, nil
}

func (f *fakeAuthRepo) Register(ctx context.Context, data *entity.Users) error {
	f.created = data
	return nil
}

func (f *fakeAuthRepo) FindRoleByCode(ctx context.Context, code string) (*entity.Roles, error) {
	f.roleQuery = code
	return &f.role, nil
}

func TestSignupForcesStudentRole(t *testing.T) {
	repo := &fakeAuthRepo{role: entity.Roles{IdRole: 3, CodeRole: "student"}}
	svc := &ServiceRepoAuth{repo: repo}

	err := svc.Signup(context.Background(), &request.Register{Email: "a@b.c", Password: "secret1"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.roleQuery != "student" {
		t.Fatalf("expected lookup of student role, got %q", repo.roleQuery)
	}
	if repo.created == nil || repo.created.RoleId != 3 {
		t.Fatalf("expected RoleId 3, got %+v", repo.created)
	}
}
