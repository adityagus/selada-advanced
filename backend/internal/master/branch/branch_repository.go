package branch

import (
	"context"
	"fmt"
	"strconv"

	"go-api/config"

	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context) ([]Branch, error)
	FindNameByCodeOrUser(ctx context.Context, branchCode, username string) (string, error)
}

type repository struct {
	dbPG  *gorm.DB
	dbPOS *gorm.DB
}

func NewRepository(dbPG *gorm.DB, dbPOS *gorm.DB) Repository {
	return &repository{dbPG: dbPG, dbPOS: dbPOS}
}

func (r *repository) FindAll(ctx context.Context) ([]Branch, error) {
	if r.dbPG == nil {
		return nil, fmt.Errorf("postgres database is not initialized")
	}

	var branches []Branch
	err := r.dbPG.WithContext(ctx).
		Table("master.branch").
		Select("branch_id, branch_code, branch_name, is_active").
		Where("is_active = ?", true).
		Order("branch_name ASC").
		Find(&branches).Error

	return branches, err
}

func (r *repository) FindNameByCodeOrUser(ctx context.Context, branchCode, username string) (string, error) {
	var branchName string

	dbPOS := r.dbPOS
	if dbPOS == nil {
		dbPOS = config.ConnectMySQLPos()
	}

	// 1. Coba lookup via MySQL POS (tbl_user -> mst_cabang berdasarkan username atau branchCode)
	if dbPOS != nil {
		if username != "" {
			_ = dbPOS.WithContext(ctx).Table("tbl_user u").
				Select("c.nm_cabang").
				Joins("JOIN mst_cabang c ON c.id_cabang = u.id_cabang OR c.nick_cabang = u.id_cabang").
				Where("LOWER(u.username) = LOWER(?)", username).
				Limit(1).
				Pluck("c.nm_cabang", &branchName).Error

			if branchName != "" {
				return branchName, nil
			}
		}
		if branchCode != "" {
			_ = dbPOS.WithContext(ctx).Table("mst_cabang").
				Select("nm_cabang").
				Where("id_cabang = ? OR nick_cabang = ?", branchCode, branchCode).
				Limit(1).
				Pluck("nm_cabang", &branchName).Error

			if branchName != "" {
				return branchName, nil
			}
		}
	}

	if r.dbPG == nil {
		return "", fmt.Errorf("postgres database is not initialized")
	}

	// 2. Lookup via auth.users -> master.employee -> master.branch di Postgres
	if username != "" {
		err := r.dbPG.WithContext(ctx).
			Table("auth.users u").
			Select("b.branch_name").
			Joins("LEFT JOIN master.employee e ON e.employee_id = u.employee_id").
			Joins("JOIN master.branch b ON b.branch_id = COALESCE(e.branch_id, u.branch_id)").
			Where("LOWER(u.username) = LOWER(?)", username).
			Limit(1).
			Pluck("b.branch_name", &branchName).Error

		if err == nil && branchName != "" {
			return branchName, nil
		}
	}

	// 3. Lookup via branch_code atau branch_id di Postgres master.branch
	if branchCode != "" {
		query := r.dbPG.WithContext(ctx).
			Table("master.branch").
			Select("branch_name")

		if idInt, errConv := strconv.Atoi(branchCode); errConv == nil {
			query = query.Where("branch_id = ? OR LOWER(branch_code) = LOWER(?)", idInt, branchCode)
		} else {
			query = query.Where("LOWER(branch_code) = LOWER(?) OR LOWER(branch_name) = LOWER(?)", branchCode, branchCode)
		}

		err := query.Limit(1).Pluck("branch_name", &branchName).Error
		if err == nil && branchName != "" {
			return branchName, nil
		}
	}

	return "", fmt.Errorf("branch not found")
}
