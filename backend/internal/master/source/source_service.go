package source

import (
	"context"
	"log"
)

type Service interface {
	GetReferenceSources(ctx context.Context) ([]SumberCustResponse, error)
	GetApplicationSources(ctx context.Context) ([]ApplicationSourceResponse, error)
	GetApplicationTypes(ctx context.Context) ([]ApplicationTypeResponse, error)
	GetSoaOptions(ctx context.Context) (SoaOptionsResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func mapRefSources(items []ReferenceSource) []SumberCustResponse {
	res := make([]SumberCustResponse, 0, len(items))
	for _, it := range items {
		res = append(res, SumberCustResponse{
			ID:                  it.ID,
			KdRefCust:           it.Code,
			NmRefCust:           it.Name,
			ApplicationSourceID: it.ApplicationSourceID,
		})
	}
	return res
}

func mapAppSources(items []ApplicationSource) []ApplicationSourceResponse {
	res := make([]ApplicationSourceResponse, 0, len(items))
	for _, it := range items {
		res = append(res, ApplicationSourceResponse{
			ID:   it.ID,
			Code: it.Code,
			Name: it.Name,
		})
	}
	return res
}

func (s *service) GetReferenceSources(ctx context.Context) ([]SumberCustResponse, error) {
	items, err := s.repo.FindReferenceSources(ctx)
	if err != nil {
		return []SumberCustResponse{}, err
	}
	return mapRefSources(items), nil
}

func (s *service) GetApplicationSources(ctx context.Context) ([]ApplicationSourceResponse, error) {
	items, err := s.repo.FindApplicationSources(ctx)
	if err != nil {
		return []ApplicationSourceResponse{}, err
	}
	return mapAppSources(items), nil
}

func (s *service) GetApplicationTypes(ctx context.Context) ([]ApplicationTypeResponse, error) {
	items, err := s.repo.FindApplicationTypes(ctx)
	if err != nil {
		return []ApplicationTypeResponse{}, err
	}

	var res []ApplicationTypeResponse
	for _, it := range items {
		res = append(res, ApplicationTypeResponse{
			ID:                  it.ID,
			Code:                it.Code,
			Name:                it.Name,
			ApplicationSourceID: it.ApplicationSourceID,
		})
	}
	return res, nil
}

func (s *service) GetSoaOptions(ctx context.Context) (SoaOptionsResponse, error) {
	appSources, errApp := s.GetApplicationSources(ctx)
	if errApp != nil {
		log.Printf("GetSoaOptions: gagal memuat application_sources dari selada_dev: %v", errApp)
	}
	refSources, errRef := s.GetReferenceSources(ctx)
	if errRef != nil {
		log.Printf("GetSoaOptions: gagal memuat reference_sources dari selada_dev: %v", errRef)
	}
	appTypes, errType := s.GetApplicationTypes(ctx)
	if errType != nil {
		log.Printf("GetSoaOptions: gagal memuat application_types dari db_gadaimulia: %v", errType)
	}

	allAppItems, errAppAll := s.repo.FindAllApplicationSources(ctx)
	var appSourcesAll []ApplicationSourceResponse
	if errAppAll == nil {
		appSourcesAll = mapAppSources(allAppItems)
	} else {
		appSourcesAll = appSources
	}

	allRefItems, errRefAll := s.repo.FindAllReferenceSources(ctx)
	var refSourcesAll []SumberCustResponse
	if errRefAll == nil {
		refSourcesAll = mapRefSources(allRefItems)
	} else {
		refSourcesAll = refSources
	}

	if appSources == nil {
		appSources = []ApplicationSourceResponse{}
	}
	if refSources == nil {
		refSources = []SumberCustResponse{}
	}
	if appTypes == nil {
		appTypes = []ApplicationTypeResponse{}
	}
	if appSourcesAll == nil {
		appSourcesAll = []ApplicationSourceResponse{}
	}
	if refSourcesAll == nil {
		refSourcesAll = []SumberCustResponse{}
	}

	return SoaOptionsResponse{
		SOA:           appSources,
		Aktifitas:     refSources,
		JenisAplikasi: appTypes,
		SOAAll:        appSourcesAll,
		AktifitasAll:  refSourcesAll,
	}, nil
}
