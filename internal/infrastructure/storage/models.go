package storage

import (
	"time"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type storedPromo struct{ data Promo }

func (p storedPromo) Code() string             { return p.data.Code }
func (p storedPromo) ValidFrom() time.Time     { return p.data.ValidFrom }
func (p storedPromo) ValidUntil() time.Time    { return p.data.ValidUntil }
func (p storedPromo) MinimumOrderPrice() int64 { return p.data.MinimumOrderPrice }
func (p storedPromo) OncePerUser() bool        { return p.data.OncePerUser }
func (p storedPromo) CompatibleWithOtherDiscounts() bool {
	return p.data.AllowOtherDiscounts
}

func (p storedPromo) Discount() model.Discount {
	return discount{kind: p.data.DiscountType, value: p.data.DiscountValue}
}

func (p storedPromo) UsageLimit() (int64, bool) {
	if p.data.UsageLimit == nil {
		return 0, false
	}
	return *p.data.UsageLimit, true
}

type discount struct {
	kind  string
	value int64
}

func (d discount) Type() string { return d.kind }
func (d discount) Value() int64 { return d.value }

type usage struct {
	total      int64
	usedByUser bool
}

func (u usage) TotalUses() int64 { return u.total }
func (u usage) UsedByUser() bool { return u.usedByUser }

func summarize(records []usageRecord, code, userID string) usage {
	var result usage
	for _, record := range records {
		if record.Code == code {
			result.total++
			result.usedByUser = result.usedByUser || record.UserID == userID
		}
	}
	return result
}
