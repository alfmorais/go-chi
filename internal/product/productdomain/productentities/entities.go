package productentities

// Product represents a product
type Product struct {
	ID       string `json:"id" example:"124"`
	Name     string `json:"name" example:"Laptop"`
	Type     string `json:"type" example:"eletronics"`
	Quantity int    `json:"quantity" example:"100"`
}
