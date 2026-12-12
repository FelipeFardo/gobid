package product

import (
	"context"
	"time"

	validator "github.com/felipefardo/gobid/internal/validator"
	"github.com/google/uuid"
)

type CreateProductReq struct {
	SellerID         uuid.UUID `json:"seller_id"`
	ProductName      string    `json:"product_name"`
	Description      string    `json:"description"`
	BasepriceInCents int32     `json:"base_price_in_cents"`
	AuctionEnd       time.Time `json:"auction_end"`
}

const minAuctionDuration = 2 * time.Hour

func (req CreateProductReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.NotBlank(req.ProductName), "product_name", "this field cannot be blank")

	eval.CheckField(validator.NotBlank(req.Description), "description", "this field cannot be blank")
	eval.CheckField(validator.MinChars(req.Description, 10) &&
		validator.MaxChars(req.Description, 255), "description",
		"this field must have a length between 10 and 255")

	eval.CheckField(req.BasepriceInCents > 0, "base_price_in_cents", "this field must be greater than 0")
	eval.CheckField(time.Until(req.AuctionEnd) >= minAuctionDuration, "auction_end", "musr be at least two hours duration")

	return eval
}
