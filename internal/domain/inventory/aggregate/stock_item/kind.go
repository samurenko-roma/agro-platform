package stockitem

type Kind string

const (
	KindPurchased Kind = "PURCHASED"
	KindHarvested Kind = "HARVESTED"
	KindProduced  Kind = "PRODUCED"
)

func (k Kind) IsValid() bool {
	switch k {
	case KindPurchased, KindHarvested, KindProduced:
		return true
	}
	return false
}
