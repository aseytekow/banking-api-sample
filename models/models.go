package models

type Account struct {
	ID      int     `json:"id"`
	Balance float32 `json:"balance"`
	Created string  `json:"created"`
	Deleted string  `json:"deleted"`
}

type Transaction struct {
	ID              int     `json:"id"`
	AccID           int     `json:"acc_id"`
	ToAccID         int     `json:"to_acc_id"`
	Balance         float32 `json:"balance"`
	Type            string  `json:"type"`
	TransactionDate string  `json:"transaction_id"`
}
