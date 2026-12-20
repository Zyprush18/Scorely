package helper

import (
	"net/http/httptest"
	"testing"
)

func TestPagination(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/role?page=2&perpage=25&sort=desc&search=x", nil)
	page, perpage, sort, search, err := QueryParam(r, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page != 2 || perpage != 25 || sort != "desc" || search != "x" {
		t.Fatalf("unexpected params: %d %d %s %s", page, perpage, sort, search)
	}

	r = httptest.NewRequest("GET", "/api/role?page=-5&perpage=500&sort=evil", nil)
	page, perpage, sort, _, err = QueryParam(r, 10)
	if err != nil {
		t.Fatal(err)
	}
	if page != 1 || perpage != 100 || sort != "asc" {
		t.Fatalf("expected clamped defaults, got %d %d %s", page, perpage, sort)
	}

	p := Paginations(2, 10, 25, "/api/role")
	if p.Totalpage != 3 || p.Prev != "/api/role?page=1" || p.Next != "/api/role?page=3" {
		t.Fatalf("unexpected pagination: %+v", p)
	}
	last := Paginations(3, 10, 25, "/api/role")
	if last.Next != "" || last.Prev != "/api/role?page=2" {
		t.Fatalf("unexpected last page: %+v", last)
	}
	first := Paginations(1, 10, 25, "/api/role")
	if first.Prev != "" || first.Next != "/api/role?page=2" {
		t.Fatalf("unexpected first page: %+v", first)
	}
}
