package serviceauth

import (
	"context"
	"errors"
	"testing"

	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
)

type fakeAuthRepo struct {
	role       entity.Roles
	created    *entity.Users
	student    *entity.Students
	roleQuery  string
	classOK    bool
	regErr     error
}

func (f *fakeAuthRepo) Login(ctx context.Context, email string) (*entity.Users, error) { return nil, nil }
func (f *fakeAuthRepo) Register(ctx context.Context, data *entity.Users) error           { f.created = data; return nil }
func (f *fakeAuthRepo) RegisterStudent(ctx context.Context, user *entity.Users, student *entity.Students) error {
	f.created = user
	f.student = student
	return f.regErr
}
func (f *fakeAuthRepo) FindRoleByCode(ctx context.Context, code string) (*entity.Roles, error) {
	f.roleQuery = code
	return &f.role, nil
}
func (f *fakeAuthRepo) ClassExists(ctx context.Context, id uint) (bool, error) { return f.classOK, nil }

func TestSignupCreatesStudentProfileAtomically(t *testing.T) {
	repo := &fakeAuthRepo{role: entity.Roles{IdRole: 3, CodeRole: "student"}, classOK: true}
	svc := &ServiceRepoAuth{repo: repo}

	err := svc.Signup(context.Background(), &request.Register{
		Email: "a@b.c", Password: "secret1", Name: "Budi", Nisn: "1234567890", Gender: "L", Address: "Jl A", Phone: "081234567890", ClassId: 2,
	}, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if repo.roleQuery != "student" {
		t.Fatalf("expected student role lookup, got %q", repo.roleQuery)
	}
	if repo.created == nil || repo.created.RoleId != 3 {
		t.Fatalf("expected user role 3, got %+v", repo.created)
	}
	if repo.student == nil || repo.student.Name != "Budi" || repo.student.Nisn != "1234567890" || repo.student.ClassId != 2 || repo.student.Phone != 81234567890 {
		t.Fatalf("unexpected student: %+v", repo.student)
	}
}

func TestSignupRejectsUnknownClass(t *testing.T) {
	repo := &fakeAuthRepo{role: entity.Roles{IdRole: 3, CodeRole: "student"}, classOK: false}
	svc := &ServiceRepoAuth{repo: repo}
	err := svc.Signup(context.Background(), &request.Register{Email: "a@b.c", Password: "secret1", Name: "Budi", Nisn: "1234567890", Gender: "L", Address: "Jl A", Phone: "081234567890", ClassId: 99}, "127.0.0.1")
	if !errors.Is(err, ErrClassNotFound) {
		t.Fatalf("expected class not found, got %v", err)
	}
	if repo.created != nil {
		t.Fatal("user should not be created")
	}
}