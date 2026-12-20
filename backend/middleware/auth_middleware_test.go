package middleware

import "testing"

func TestCheckRole(t *testing.T) {
	if !checkRole("admin", "admin", "teacher") {
		t.Fatal("admin should match")
	}
	if checkRole("student", "admin", "teacher") {
		t.Fatal("student must not match admin/teacher")
	}
	if checkRole("", "", "admin") {
		t.Fatal("empty role must not match")
	}
}
