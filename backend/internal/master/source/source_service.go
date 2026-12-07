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

func (s *service) GetReferenceSources(ctx context.Context) ([]SumberCustResponse, error) {
	items, err := s.repo.FindReferenceSources(ctx)
	if err != nil {
		return []SumberCustResponse{}, err
	}

	var res []SumberCustResponse
	for _, it := range items {
		res = append(res, SumberCustResponse{
			ID:                  it.ID,
			KdRefCust:           it.Code,
			NmRefCust:           it.Name,
			ApplicationSourceID: it.ApplicationSourceID,
		})
	}
	return res, nil
}

func (s *service) GetApplicationSources(ctx context.Context) ([]ApplicationSourceResponse, error) {
	items, err := s.repo.FindApplicationSources(ctx)
	if err != nil {
		return []ApplicationSourceResponse{}, err
	}

	var res []ApplicationSourceResponse
	for _, it := range items {
		res = append(res, ApplicationSourceResponse{
			ID:   it.ID,
			Code: it.Code,
			Name: it.Name,
		})
	}
	return res, nil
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
<<<<<<< Updated upstream
	appSources, errApp := s.GetApplicationSources(ctx)
	if errApp != nil {
		log.Printf("GetSoaOptions: gagal memuat application_sources dari db_gadaimulia: %v", errApp)
	}
=======
>>>>>>> Stashed changes
	refSources, errRef := s.GetReferenceSources(ctx)
	if errRef != nil {
		log.Printf("GetSoaOptions: gagal memuat reference_sources dari db_gadaimulia: %v", errRef)
	}
	appTypes, errType := s.GetApplicationTypes(ctx)
	if errType != nil {
		log.Printf("GetSoaOptions: gagal memuat application_types dari db_gadaimulia: %v", errType)
	}

<<<<<<< Updated upstream
	if appSources == nil {
		appSources = []ApplicationSourceResponse{}
	}
=======
>>>>>>> Stashed changes
	if refSources == nil {
		refSources = []SumberCustResponse{}
	}
	if appTypes == nil {
		appTypes = []ApplicationTypeResponse{}
	}
<<<<<<< Updated upstream
=======

	soaItems := make([]ApplicationSourceResponse, 0, len(refSources))
	for _, r := range refSources {
		soaItems = append(soaItems, ApplicationSourceResponse{
			ID:                  r.ID,
			Code:                r.KdRefCust,
			Name:                r.NmRefCust,
			ApplicationSourceID: r.ApplicationSourceID,
		})
	}
>>>>>>> Stashed changes

	return SoaOptionsResponse{
		SOA:           soaItems,
		Aktifitas:     refSources,
		JenisAplikasi: appTypes,
	}, nil
}
