package model

type ClassifyRequest struct {
	URL string `json:"url"`
}

type ClassifyResponse struct {
	URL     string `json:"url"`
	Issuer  string `json:"issuer"`
	Carrier string `json:"carrier"`
	Type    string `json:"type"`
}
