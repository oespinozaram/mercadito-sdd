package settings

type Settings struct {
	ID                         int16  `gorm:"primaryKey" json:"-"`
	MinEndorsements            int16  `json:"minEndorsements"`
	ListingPromoPriceCents     int64  `json:"listingPromoPriceCents"`
	ShopPromoMonthlyPriceCents int64  `json:"shopPromoMonthlyPriceCents"`
	PaymentInstructions        string `json:"paymentInstructions"`
}

func (Settings) TableName() string { return "settings" }
