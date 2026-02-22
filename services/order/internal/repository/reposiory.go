package repository

import (
	"awesomeProject/services/order/internal/model"
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRepository(ctx context.Context, order model.CreateOrderRequest) (model.CreatedOrder, error) {
	const query = `INSERT INTO order(clientID, driverID) VALUES(?, ?)`

	res, err := r.db.Query(query, order.ClientID, order.DriverID)
	if err != nil {
		return model.CreatedOrder{}, err
	}
	res.Scan()

	return model.CreatedOrder{}, nil
}
