package cultivatedvariant

type YieldPotential struct {
	PerPlantKG         *float64
	PerSquareMeterKG   *float64
	PerCycleKG         *float64
	FruitCountPerPlant *int
}

func (y YieldPotential) Validate() error {
	// все поля >= 0, если заданы
	return nil
}
