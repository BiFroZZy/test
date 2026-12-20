package application

import "buyer-portal/internal/domain"

// OrderRepository supplies the order used by the buyer portal.
type OrderRepository interface {
	GetOrder() (domain.Order, error)
}

type Stage int

const (
	Received Stage = iota
	Matching
	OfferReady
)

func ParseStage(value string) Stage {
	switch value {
	case "0":
		return Received
	case "2":
		return OfferReady
	default:
		return Matching
	}
}

type Overview struct {
	Order            domain.Order
	Stage            Stage
	Items            []domain.Item
	Summary          domain.Summary
	InvoiceAvailable bool
}

type Service struct {
	orders OrderRepository
}

func New(orders OrderRepository) *Service { return &Service{orders: orders} }

// Overview projects the demo order into the selected processing stage.
func (s *Service) Overview(stage Stage) (Overview, error) {
	order, err := s.orders.GetOrder()
	if err != nil {
		return Overview{}, err
	}
	items := append([]domain.Item(nil), order.Items...)
	if stage == Received {
		for i := range items {
			item := &items[i]
			item.SupplierName, item.SupplierSKU, item.UnitPrice = nil, nil, nil
			item.LineTotal, item.ShippingETA = nil, nil
			item.Status = "pending"
		}
	}
	return Overview{
		Order: order, Stage: stage, Items: items,
		Summary: domain.Summarize(items), InvoiceAvailable: stage != Received,
	}, nil
}
