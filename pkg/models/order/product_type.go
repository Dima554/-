package order

//go:generate reform

//reform:products_types
type ProductType struct {
	ID   int64  `reform:"id,pk"`
	Name string `reform:"name"`
}

type ProductTypeId int64

const (
	ProductTypeProduct ProductTypeId = iota
	ProductTypeSubscription
)
