package source

type SumberCustResponse struct {
	ID                  int    `json:"id"`
	KdRefCust           string `json:"kd_ref_cust"`
	NmRefCust           string `json:"nm_ref_cust"`
	ApplicationSourceID *int   `json:"application_source_id,omitempty"`
}

type ApplicationSourceResponse struct {
	ID                  int    `json:"id"`
	Code                string `json:"code"`
	Name                string `json:"name"`
	ApplicationSourceID *int   `json:"application_source_id,omitempty"`
}

type ApplicationTypeResponse struct {
	ID                  int    `json:"id"`
	Code                string `json:"code"`
	Name                string `json:"name"`
	ApplicationSourceID *int   `json:"application_source_id,omitempty"`
}

type SoaOptionsResponse struct {
	SOA           []ApplicationSourceResponse `json:"soa"`
	Aktifitas     []SumberCustResponse        `json:"aktifitas"`
	JenisAplikasi []ApplicationTypeResponse   `json:"jenis_aplikasi"`
	SOAAll        []ApplicationSourceResponse `json:"soa_all"`
	AktifitasAll  []SumberCustResponse        `json:"aktifitas_all"`
}
