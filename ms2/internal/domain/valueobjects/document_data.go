package valueobjects

import "time"

type DocumentData struct {
	DocumentID        string    `json:"document_id"`
	UUID              string    `json:"uuid"`
	IssuerRUC         string    `json:"issuer_ruc"`
	ReceiverRUC       string    `json:"receiver_ruc"`
	IssuedAt          time.Time `json:"issued_at"`
	TotalWithoutTaxes float64   `json:"total_without_taxes"`
	TotalIGV          float64   `json:"total_igv"`
	Total             float64   `json:"total"`
	Items             []ItemData `json:"items"`
}

type ItemData struct {
	Description string  `json:"description"`
	UnitPrice   float64 `json:"unit_price"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
	IGVTotal    float64 `json:"igv_total"`
}
