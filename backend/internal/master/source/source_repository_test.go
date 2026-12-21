package source

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

type stubRepo struct {
	refSources []ReferenceSource
	refErr     error
	appSources []ApplicationSource
	appErr     error
	appTypes   []ApplicationType
	typeErr    error
}

func (s *stubRepo) FindReferenceSources(ctx context.Context) ([]ReferenceSource, error) {
	return s.refSources, s.refErr
}

func (s *stubRepo) FindAllReferenceSources(ctx context.Context) ([]ReferenceSource, error) {
	return s.refSources, s.refErr
}

func (s *stubRepo) FindApplicationSources(ctx context.Context) ([]ApplicationSource, error) {
	return s.appSources, s.appErr
}

func (s *stubRepo) FindAllApplicationSources(ctx context.Context) ([]ApplicationSource, error) {
	return s.appSources, s.appErr
}

func (s *stubRepo) FindApplicationTypes(ctx context.Context) ([]ApplicationType, error) {
	return s.appTypes, s.typeErr
}

func TestFindReferenceSourcesRequiresSeladaDB(t *testing.T) {
	repo := NewRepository(&gorm.DB{}, nil)
	_, err := repo.FindReferenceSources(context.Background())
	if err == nil {
		t.Fatal("expected error when dbSelada is nil, got nil")
	}
}

func TestGetSoaOptionsMapsAllSourcesFromDBPG(t *testing.T) {
	svc := NewService(&stubRepo{
		appSources: []ApplicationSource{
			{ID: 1, Code: "WALKIN", Name: "WALK IN", IsActive: true},
		},
		refSources: []ReferenceSource{
			{ID: 4, Code: "9", Name: "CRM", IsActive: true},
		},
		appTypes: []ApplicationType{
			{ID: 10, Code: "NEW", Name: "BARU", IsActive: true},
		},
	})

	res, err := svc.GetSoaOptions(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.SOA) != 1 || res.SOA[0].Code != "WALKIN" || res.SOA[0].Name != "WALK IN" {
		t.Fatalf("unexpected SOA: %+v", res.SOA)
	}
	if len(res.Aktifitas) != 1 || res.Aktifitas[0].KdRefCust != "9" || res.Aktifitas[0].NmRefCust != "CRM" {
		t.Fatalf("unexpected Aktifitas: %+v", res.Aktifitas)
	}
	if len(res.JenisAplikasi) != 1 || res.JenisAplikasi[0].Code != "NEW" {
		t.Fatalf("unexpected JenisAplikasi: %+v", res.JenisAplikasi)
	}
}

func TestGetSoaOptionsHandlesRepoErrorsGracefully(t *testing.T) {
	svc := NewService(&stubRepo{
		appErr:  errors.New("pg app_sources error"),
		refErr:  errors.New("pg ref_sources error"),
		typeErr: errors.New("pg app_types error"),
	})

	res, err := svc.GetSoaOptions(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.SOA) != 0 || len(res.Aktifitas) != 0 || len(res.JenisAplikasi) != 0 {
		t.Fatalf("expected empty slices on repo errors, got %+v", res)
	}
}
