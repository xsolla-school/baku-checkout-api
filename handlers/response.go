package handlers

import (
	"time"

	"checkout-api/models"
)

type ErrorMessageResponse struct {
	Message string `json:"message"`
}

type TokenResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type UserResponse struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

func newUserResponse(user *models.User) UserResponse {
	return UserResponse{
		ID:    user.ID,
		Email: user.Email,
	}
}

type CreateUserResponse struct {
	TokenResponse
	User UserResponse `json:"user"`
}

func newCreateUserResponse(user *models.User, tokens TokenResponse) CreateUserResponse {
	return CreateUserResponse{
		TokenResponse: tokens,
		User:          newUserResponse(user),
	}
}

type ItemResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}

func newItemResponse(item *models.Item) ItemResponse {
	return ItemResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		Stock:       item.Stock,
		CreatedAt:   item.CreatedAt,
	}
}

func newItemResponses(items []*models.Item) []ItemResponse {
	responses := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newItemResponse(item))
	}
	return responses
}

type LineItemResponse struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}

func newLineItemResponses(lineItems []models.LineItem) []LineItemResponse {
	responses := make([]LineItemResponse, 0, len(lineItems))
	for _, lineItem := range lineItems {
		responses = append(responses, LineItemResponse{
			ItemID:   lineItem.ItemID,
			Quantity: lineItem.Quantity,
			Price:    lineItem.Price,
		})
	}
	return responses
}

type OrderResponse struct {
	ID         int                `json:"id"`
	UserID     int                `json:"user_id"`
	Items      []LineItemResponse `json:"items"`
	TotalPrice int                `json:"total_price"`
	Status     string             `json:"status"`
	CreatedAt  time.Time          `json:"created_at"`
}

func newOrderResponse(order *models.Order) OrderResponse {
	return OrderResponse{
		ID:         order.ID,
		UserID:     order.UserID,
		Items:      newLineItemResponses(order.Items),
		TotalPrice: order.TotalPrice,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt,
	}
}

func newOrderResponses(orders []*models.Order) []OrderResponse {
	responses := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		responses = append(responses, newOrderResponse(order))
	}
	return responses
}

type CartResponse struct {
	ID     int                `json:"id"`
	UserID int                `json:"user_id"`
	Items  []LineItemResponse `json:"items"`
}

func newCartResponse(cart *models.Cart) CartResponse {
	return CartResponse{
		ID:     cart.ID,
		UserID: cart.UserID,
		Items:  newLineItemResponses(cart.Items),
	}
}
