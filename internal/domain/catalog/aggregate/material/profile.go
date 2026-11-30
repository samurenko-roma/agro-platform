package material

type Profile interface {
	MaterialType() Type
	Validate() error
}

// ---- Fertilizer ----

type FertilizerProfile struct {
	Form            string    `json:"form"`
	Composition     string    `json:"composition"`
	Nutrients       Nutrients `json:"nutrients"`
	ApplicationRate *float64  `json:"applicationRate,omitempty"`
	Unit            string    `json:"unit"`
	SafetyClass     *string   `json:"safetyClass,omitempty"`
	ShelfLifeMonths *int      `json:"shelfLifeMonths,omitempty"`
}

type Nutrients struct {
	N  *float64 `json:"n,omitempty"`
	P  *float64 `json:"p,omitempty"`
	K  *float64 `json:"k,omitempty"`
	Mg *float64 `json:"mg,omitempty"`
	Ca *float64 `json:"ca,omitempty"`
	S  *float64 `json:"s,omitempty"`
	Fe *float64 `json:"fe,omitempty"`
}

func (FertilizerProfile) MaterialType() Type { return TypeFertilizer }

func (p FertilizerProfile) Validate() error {
	if p.Form == "" {
		return ErrFormRequired
	}
	if p.Unit == "" {
		return ErrUnitRequired
	}
	return nil
}

// ---- Pesticide ----

type PesticideProfile struct {
	PesticideType     string   `json:"pesticideType"`
	ActiveIngredient  string   `json:"activeIngredient"`
	Concentration     *float64 `json:"concentration,omitempty"`
	TargetPests       []string `json:"targetPests,omitempty"`
	ApplicationRate   *float64 `json:"applicationRate,omitempty"`
	Unit              string   `json:"unit"`
	WaitingPeriodDays *int     `json:"waitingPeriodDays,omitempty"`
	SafetyClass       *string  `json:"safetyClass,omitempty"`
	ShelfLifeMonths   *int     `json:"shelfLifeMonths,omitempty"`
}

func (PesticideProfile) MaterialType() Type { return TypePesticide }

func (p PesticideProfile) Validate() error {
	if p.ActiveIngredient == "" {
		return ErrActiveIngredientRequired
	}
	if p.Unit == "" {
		return ErrUnitRequired
	}
	return nil
}

// ---- Substrate ----

type SubstrateProfile struct {
	Composition     string   `json:"composition"`
	PH              *float64 `json:"ph,omitempty"`
	NutrientContent *string  `json:"nutrientContent,omitempty"`
	Unit            string   `json:"unit"`
}

func (SubstrateProfile) MaterialType() Type { return TypeSubstrate }

func (p SubstrateProfile) Validate() error {
	if p.Composition == "" {
		return ErrCompositionRequired
	}
	if p.Unit == "" {
		return ErrUnitRequired
	}
	return nil
}

// ---- SoilAmendment ----

type SoilAmendmentProfile struct {
	AmendmentType   string   `json:"amendmentType"` // LIME/GYPSUM/ASH/COMPOST
	Composition     *string  `json:"composition,omitempty"`
	ApplicationRate *float64 `json:"applicationRate,omitempty"`
	Unit            string   `json:"unit"`
}

func (SoilAmendmentProfile) MaterialType() Type { return TypeSoilAmendment }

func (p SoilAmendmentProfile) Validate() error {
	if p.AmendmentType == "" {
		return ErrAmendmentTypeRequired
	}
	return nil
}

// ---- SeedLot ----

type SeedLotProfile struct {
	VarietyRef     *string  `json:"varietyRef,omitempty"` // ссылка на CultivatedVariant (потом)
	Manufacturer   *string  `json:"manufacturer,omitempty"`
	Year           *int     `json:"year,omitempty"`
	GerminationPct *float64 `json:"germinationPct,omitempty"`
	LotNumber      *string  `json:"lotNumber,omitempty"`
	Unit           string   `json:"unit"`
}

func (SeedLotProfile) MaterialType() Type { return TypeSeedLot }

func (p SeedLotProfile) Validate() error {
	if p.Unit == "" {
		return ErrUnitRequired
	}
	return nil
}

// ---- Feed ----

type FeedProfile struct {
	FeedType    string     `json:"feedType"` // GRAIN/HAY/SILAGE/COMPOUND
	Composition *string    `json:"composition,omitempty"`
	Nutrients   *Nutrients `json:"nutrients,omitempty"`
	Unit        string     `json:"unit"`
}

func (FeedProfile) MaterialType() Type { return TypeFeed }

func (p FeedProfile) Validate() error {
	if p.FeedType == "" {
		return ErrFeedTypeRequired
	}
	return nil
}

// ---- Medicine ----

type MedicineProfile struct {
	MedicineType         string  `json:"medicineType"` // ANTIBIOTIC/VACCINE/ANTIPARASITIC
	ActiveIngredient     string  `json:"activeIngredient"`
	Dosage               *string `json:"dosage,omitempty"`
	WithdrawalPeriodDays *int    `json:"withdrawalPeriodDays,omitempty"`
	Unit                 string  `json:"unit"`
}

func (MedicineProfile) MaterialType() Type { return TypeMedicine }

func (p MedicineProfile) Validate() error {
	if p.ActiveIngredient == "" {
		return ErrActiveIngredientRequired
	}
	return nil
}

// ---- Packaging ----

type PackagingProfile struct {
	PackagingType string   `json:"packagingType"` // BOX/BAG/CRATE/CONTAINER
	VolumeLiters  *float64 `json:"volumeLiters,omitempty"`
	Unit          string   `json:"unit"`
}

func (PackagingProfile) MaterialType() Type { return TypePackaging }

func (p PackagingProfile) Validate() error {
	if p.PackagingType == "" {
		return ErrPackagingTypeRequired
	}
	return nil
}

// ---- Biological ----

type BiologicalProfile struct {
	BiologicalType  string   `json:"biologicalType"` // ENTOMOPHAGE/BIOFUNGICIDE/BIOPESTICIDE
	ActiveOrganism  string   `json:"activeOrganism"`
	TargetPests     []string `json:"targetPests,omitempty"`
	ApplicationRate *float64 `json:"applicationRate,omitempty"`
	Unit            string   `json:"unit"`
}

func (BiologicalProfile) MaterialType() Type { return TypeBiological }

func (p BiologicalProfile) Validate() error {
	if p.ActiveOrganism == "" {
		return ErrActiveOrganismRequired
	}
	return nil
}

// ---- Other ----

type OtherProfile struct {
	Unit string `json:"unit"`
}

func (OtherProfile) MaterialType() Type { return TypeOther }
func (OtherProfile) Validate() error    { return nil }
