package order

import (
	"github.com/lib/pq"
)

type Product struct {
	ID          string
	Article     string
	Volume      float64
	Weight      float64
	Name        string
	Images      pq.StringArray
	Cost        float64
	Uom         string
	Code        string
	Description string
	Quantity    float64
}

type ProductQuantity struct {
	Id          string        `json:"id"`
	Quantity    int64         `json:"quantity"`
	ProductType ProductTypeId `json:"product_type"`
}
