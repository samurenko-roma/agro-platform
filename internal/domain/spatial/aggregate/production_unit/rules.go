package productionunit

type TopologyRules interface {
	CanAttach(parent ProductionUnitType, child ProductionUnitType) bool
	CanBeRoot(t ProductionUnitType) bool
}
