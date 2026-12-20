package reporole

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

type tableRoleTest struct {
	Name          string
	DataRows      *sqlmock.Rows
	Count         func(search string, expcount int64) *sqlmock.ExpectedQuery
	FindData      func(search string, perpage, offset int, data *sqlmock.Rows) *sqlmock.ExpectedQuery
	Search, Sort  string
	Page, Perpage int
	ExpectedCount int64
	RequestRole   *request.Roles
	MockExec      func(name string)
	Id            int
	Err           bool
}

func TestGetAllData(t *testing.T) {
	db, mock, err := SetupMockDb()
	assert.NoError(t, err)
	repo := RolesMysql(db)

	data := []tableRoleTest{
		{
			Name:     "Success Get All Data",
			DataRows: sqlmock.NewRows([]string{"id_role", "name_role", "code_role", "created_at", "updated_at"}).AddRow(1, "Admin", "admin", nil, nil).AddRow(2, "User", "user", nil, nil),
			Count: func(search string, expcount int64) *sqlmock.ExpectedQuery {
				return mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `roles` WHERE name_role LIKE ?")).WithArgs("%" + search + "%").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(expcount))
			},
			FindData: func(search string, perpage, offset int, data *sqlmock.Rows) *sqlmock.ExpectedQuery {
				q := "SELECT .*FROM `roles` WHERE name_role LIKE \\? ORDER BY created_at ASC LIMIT \\?"
				if offset != 0 {
					q = "SELECT .*FROM `roles` WHERE name_role LIKE \\? ORDER BY created_at ASC LIMIT \\? OFFSET \\?"
					return mock.ExpectQuery(q).WithArgs("%"+search+"%", perpage, offset).WillReturnRows(data)
				}
				return mock.ExpectQuery(q).WithArgs("%"+search+"%", perpage).WillReturnRows(data)
			},
			Search: "", Sort: "ASC", Page: 1, Perpage: 10, ExpectedCount: 2,
		},
		{
			Name:     "Failed Get All Data",
			DataRows: sqlmock.NewRows([]string{"id_role", "name_role", "code_role", "created_at", "updated_at"}),
			Count: func(search string, expcount int64) *sqlmock.ExpectedQuery {
				return mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `roles` WHERE name_role LIKE ?")).WithArgs("%" + search + "%").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(expcount))
			},
			FindData: func(search string, perpage, offset int, data *sqlmock.Rows) *sqlmock.ExpectedQuery {
				return mock.ExpectQuery("SELECT .*FROM `roles` WHERE name_role LIKE \\? ORDER BY created_at ASC LIMIT \\?").WillReturnError(gorm.ErrInvalidDB)
			},
			Search: "", Sort: "ASC", Page: 1, Perpage: 10, ExpectedCount: 0, Err: true,
		},
	}

	for _, v := range data {
		t.Run(v.Name, func(t *testing.T) {
			offset := (v.Page - 1) * v.Perpage
			v.Count(v.Search, v.ExpectedCount)
			v.FindData(v.Search, v.Perpage, offset, v.DataRows)

			resp, count, err := repo.GetAllDataRole(context.Background(), v.Search, v.Sort, v.Page, v.Perpage)
			if v.Err {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
			}
			assert.Equal(t, int64(v.ExpectedCount), count)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCreateRole(t *testing.T) {
	db, mock, err := SetupMockDb()
	assert.NoError(t, err)
	repo := RolesMysql(db)

	data := []tableRoleTest{
		{
			Name:        "Success Create Role",
			RequestRole: &request.Roles{NameRole: "Admin", CodeRole: "admin"},
			MockExec: func(name string) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `roles`")).WithArgs("Admin", "admin", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			Name:        "Failed Create Role",
			RequestRole: &request.Roles{NameRole: "User", CodeRole: "user"},
			MockExec: func(name string) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `roles`")).WithArgs("User", "user", sqlmock.AnyArg()).WillReturnError(sqlmock.ErrCancelled)
				mock.ExpectRollback()
			},
			Err: true,
		},
	}

	for _, v := range data {
		t.Run(v.Name, func(t *testing.T) {
			v.MockExec(v.RequestRole.NameRole)
			err := repo.CreateRole(context.Background(), v.RequestRole)
			if v.Err {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestShowRole(t *testing.T) {
	db, mock, err := SetupMockDb()
	assert.NoError(t, err)
	repo := RolesMysql(db)

	data := []tableRoleTest{
		{
			Name:     "Success Show Role By id",
			DataRows: sqlmock.NewRows([]string{"id_role", "name_role", "code_role", "created_at", "updated_at"}).AddRow(1, "Admin", "admin", nil, nil),
			FindData: func(search string, perpage, offset int, data *sqlmock.Rows) *sqlmock.ExpectedQuery {
				return mock.ExpectQuery("SELECT .*FROM `roles` WHERE id_role = \\? ORDER BY `roles`.`id_role` LIMIT \\?").WithArgs(1, 1).WillReturnRows(data)
			},
			Id: 1,
		},
		{
			Name:     "Failed Show Role By id",
			DataRows: sqlmock.NewRows([]string{"id_role", "name_role", "code_role", "created_at", "updated_at"}),
			FindData: func(search string, perpage, offset int, data *sqlmock.Rows) *sqlmock.ExpectedQuery {
				return mock.ExpectQuery("SELECT .*FROM `roles` WHERE id_role = \\? ORDER BY `roles`.`id_role` LIMIT \\?").WithArgs(2, 1).WillReturnError(gorm.ErrRecordNotFound)
			},
			Id: 2, Err: true,
		},
	}

	for _, v := range data {
		t.Run(v.Name, func(t *testing.T) {
			v.FindData("", 0, 0, v.DataRows)
			resp, err := repo.ShowById(context.Background(), v.Id)
			if v.Err {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, uint(v.Id), resp.IdRole)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateRole(t *testing.T) {
	db, mock, err := SetupMockDb()
	assert.NoError(t, err)
	repo := RolesMysql(db)

	t.Run("Success Update Role", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET")).WithArgs("AdminUpdate", "adminu", sqlmock.AnyArg(), 1).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		err := repo.UpdateRole(context.Background(), 1, &request.Roles{NameRole: "AdminUpdate", CodeRole: "adminu"})
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failed Update Role Not Found", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta("UPDATE `roles` SET")).WithArgs("X", "x", sqlmock.AnyArg(), 9).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()
		err := repo.UpdateRole(context.Background(), 9, &request.Roles{NameRole: "X", CodeRole: "x"})
		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDeleteRole(t *testing.T) {
	t.Run("Success Delete Role", func(t *testing.T) {
		db, mock, err := SetupMockDb()
		assert.NoError(t, err)
		repo := RolesMysql(db)
		mock.ExpectBegin()
		mock.ExpectExec("DELETE FROM .*roles.*").WithArgs(1).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		err = repo.DeleteRole(context.Background(), 1)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Failed Delete Role Not Found", func(t *testing.T) {
		db, mock, err := SetupMockDb()
		assert.NoError(t, err)
		repo := RolesMysql(db)
		mock.ExpectBegin()
		mock.ExpectExec("DELETE FROM .*roles.*").WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()
		err = repo.DeleteRole(context.Background(), 2)
		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}