package jsonorder

import (
	"encoding/json"
	"io/fs"

	"buyer-portal/internal/domain"
)

type Repository struct{ files fs.FS }

func New(files fs.FS) *Repository { return &Repository{files: files} }

func (r *Repository) GetOrder() (domain.Order, error) {
	var order domain.Order
	data, err := fs.ReadFile(r.files, "order.json")
	if err != nil {
		return order, err
	}
	err = json.Unmarshal(data, &order)
	return order, err
}
