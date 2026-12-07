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
	dbPG *gorm.DB
}

func NewRepository(dbPG *gorm.DB) Repository {
	return &repository{dbPG: dbPG}
}

func (r *repository) detectSoaFKColumn(ctx context.Context, tableName string) string {
	var col string
	err := r.dbPG.WithContext(ctx).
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
	if r.dbPG == nil {
		return nil, fmt.Errorf("postgres database is not initialized")
	}

	selectCols := "id, code, name, COALESCE(is_active, true) AS is_active"
	if fkCol := r.detectSoaFKColumn(ctx, "reference_sources"); fkCol != "" {
		selectCols += fmt.Sprintf(", %s AS application_source_id", fkCol)
	}

	var sources []ReferenceSource
	err := r.dbPG.WithContext(ctx).
		Table("master.reference_sources").
<<<<<<< Updated upstream
		Select("id, code, name, COALESCE(is_active, true) AS is_active").
=======
		Select(selectCols).
>>>>>>> Stashed changes
		Where("COALESCE(is_active, true) = ?", true).
		Order("name ASC").
		Find(&sources).Error

	return sources, err
}

func (r *repository) FindApplicationSources(ctx context.Context) ([]ApplicationSource, error) {
	if r.dbPG == nil {
		return nil, fmt.Errorf("postgres database is not initialized")
	}

	var sources []ApplicationSource
	err := r.dbPG.WithContext(ctx).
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
	if fkCol := r.detectSoaFKColumn(ctx, "application_types"); fkCol != "" {
		selectCols += fmt.Sprintf(", %s AS application_source_id", fkCol)
	}

	var types []ApplicationType
	err := r.dbPG.WithContext(ctx).
		Table("master.application_types").
<<<<<<< Updated upstream
		Select("id, code, name, COALESCE(is_active, true) AS is_active").
=======
		Select(selectCols).
>>>>>>> Stashed changes
		Where("COALESCE(is_active, true) = ?", true).
		Order("name ASC").
		Find(&types).Error

	return types, err
}
