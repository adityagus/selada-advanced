package source

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type Repository interface {
	FindReferenceSources(ctx context.Context) ([]ReferenceSource, error)
	FindApplicationSources(ctx context.Context) ([]ApplicationSource, error)
	FindApplicationTypes(ctx context.Context) ([]ApplicationType, error)
}

type repository struct {
	dbPG     *gorm.DB
	dbSelada *gorm.DB
}

func NewRepository(dbPG *gorm.DB, dbSelada *gorm.DB) Repository {
	return &repository{
		dbPG:     dbPG,
		dbSelada: dbSelada,
	}
}

func (r *repository) detectSoaFKColumn(ctx context.Context, db *gorm.DB, tableName string) string {
	if db == nil {
		return ""
	}
	var col string
	err := db.WithContext(ctx).
		Raw(`SELECT column_name FROM information_schema.columns
			WHERE table_schema = 'master' AND table_name = ?
			  AND column_name IN ('application_source_id', 'id_application_source', 'soa_id')
			LIMIT 1`, tableName).
		Scan(&col).Error
	if err != nil {
		return ""
	}
	return col
}

func (r *repository) FindReferenceSources(ctx context.Context) ([]ReferenceSource, error) {
	if r.dbSelada == nil {
		return nil, fmt.Errorf("selada database is not initialized")
	}

	selectCols := "id, code, name, COALESCE(is_active, true) AS is_active"
	if fkCol := r.detectSoaFKColumn(ctx, r.dbSelada, "reference_sources"); fkCol != "" {
		selectCols += fmt.Sprintf(", %s AS application_source_id", fkCol)
	}

	var sources []ReferenceSource
	err := r.dbSelada.WithContext(ctx).
		Table("master.reference_sources").
		Select(selectCols).
		Where("COALESCE(is_active, true) = ?", true).
		Order("name ASC").
		Find(&sources).Error

	return sources, err
}

func (r *repository) FindApplicationSources(ctx context.Context) ([]ApplicationSource, error) {
	if r.dbSelada == nil {
		return nil, fmt.Errorf("selada database is not initialized")
	}

	var sources []ApplicationSource
	err := r.dbSelada.WithContext(ctx).
		Table("master.application_sources").
		Select("id, code, name, COALESCE(is_active, true) AS is_active").
		Where("COALESCE(is_active, true) = ?", true).
		Order("name ASC").
		Find(&sources).Error

	return sources, err
}

func (r *repository) FindApplicationTypes(ctx context.Context) ([]ApplicationType, error) {
	if r.dbPG == nil {
		return nil, fmt.Errorf("postgres database is not initialized")
	}

	selectCols := "id, code, name, COALESCE(is_active, true) AS is_active"
	if fkCol := r.detectSoaFKColumn(ctx, r.dbPG, "application_types"); fkCol != "" {
		selectCols += fmt.Sprintf(", %s AS application_source_id", fkCol)
	}

	var types []ApplicationType
	err := r.dbPG.WithContext(ctx).
		Table("master.application_types").
		Select(selectCols).
		Where("COALESCE(is_active, true) = ?", true).
		Order("name ASC").
		Find(&types).Error

	return types, err
}
