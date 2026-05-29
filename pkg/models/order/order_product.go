package order

import "github.com/skakunma/FishermanTrail/pkg/types"

//go:generate reform

//reform:order_products
type OrderProduct struct {
	ID           types.UUID    `reform:"id,pk"`
	OrderId      types.UUID    `reform:"order_id"`
	ProductID    string        `reform:"product_id"`
	ProductType  ProductTypeId `reform:"product_type"`
	ProductName  string        `reform:"product_name"`
	ProductPrice float64       `reform:"product_price"`
	Quantity     int64         `reform:"quantity"`
}
