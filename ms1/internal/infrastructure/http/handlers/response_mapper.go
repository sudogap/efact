package handlers

import (
	"ms1/internal/domain/aggregates"
)

func toDocumentResponse(doc *aggregates.Document) map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(doc.Items()))
	for _, item := range doc.Items() {
		items = append(items, map[string]interface{}{
			"description":  item.Description(),
			"unit_price":   item.UnitPrice().Amount(),
			"quantity":     item.Quantity().Value(),
			"total_price":  item.TotalPrice().Amount(),
			"igv_total":    item.IGVTotal().Amount(),
		})
	}
	
	validation := map[string]interface{}{
		"status": doc.Validation().Status().String(),
	}
	
	if !doc.Validation().ValidatedAt().IsZero() {
		validation["validated_at"] = doc.Validation().ValidatedAt()
	}
	
	if doc.Validation().Signature() != "" {
		validation["signature"] = doc.Validation().Signature()
	}
	
	return map[string]interface{}{
		"id":                   doc.ID().Value(),
		"uuid":                 doc.UUID(),
		"issuer_ruc":           doc.IssuerRUC().Value(),
		"receiver_ruc":         doc.ReceiverRUC().Value(),
		"issued_at":            doc.IssuedAt(),
		"total_without_taxes":  doc.TotalWithoutTaxes().Amount(),
		"total_igv":            doc.TotalIGV().Amount(),
		"total":                doc.Total().Amount(),
		"items":                items,
		"validation":           validation,
	}
}
