package dtos

type OrderResponseDto struct {
	ID           uint `json:"id"`
	CustomerName string `json:"customerName"`
	ProductName  string `json:"productName"`
	Quantity     int `json:"quantity"`
}
