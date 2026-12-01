package cultivatedvariant

type VariantProfile interface {
	Validate() error
	Type() VariantType
}
