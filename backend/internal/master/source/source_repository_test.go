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

func (s *stubRepo) FindApplicationSources(ctx context.Context) ([]ApplicationSource, error) {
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

func TestGetSoaOptionsMapsReferenceSources(t *testing.T) {
	svc := NewService(&stubRepo{
		refSources: []ReferenceSource{
			{ID: 1, Code: "2", Name: "MEDIA SOSIAL", IsActive: true},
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
	if len(res.SOA) != 2 || len(res.Aktifitas) != 2 {
		t.Fatalf("expected 2 SOA and 2 Aktifitas items, got SOA=%d Aktifitas=%d", len(res.SOA), len(res.Aktifitas))
	}
	if res.SOA[0].Code != "2" || res.SOA[0].Name != "MEDIA SOSIAL" {
		t.Fatalf("unexpected first SOA item: %+v", res.SOA[0])
	}
	if res.Aktifitas[1].KdRefCust != "9" || res.Aktifitas[1].NmRefCust != "CRM" {
		t.Fatalf("unexpected second Aktifitas item: %+v", res.Aktifitas[1])
	}
	if len(res.JenisAplikasi) != 1 || res.JenisAplikasi[0].Code != "NEW" {
		t.Fatalf("unexpected JenisAplikasi: %+v", res.JenisAplikasi)
	}
}

func TestGetSoaOptionsHandlesRepoErrorsGracefully(t *testing.T) {
	svc := NewService(&stubRepo{
		refErr:  errors.New("selada db down"),
		typeErr: errors.New("pg db down"),
	})

	res, err := svc.GetSoaOptions(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.SOA) != 0 || len(res.Aktifitas) != 0 || len(res.JenisAplikasi) != 0 {
		t.Fatalf("expected empty slices on repo errors, got %+v", res)
	}
}
