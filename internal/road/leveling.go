package road

type leveling struct {
	strength        float32
	meanMillimeters float32
}

func newLeveling(weathering Weathering, surfaceHeightMillimeters []float32) *leveling {
	if weathering.PaintLeveling == 0 {
		return nil
	}
	return &leveling{strength: float32(weathering.PaintLeveling), meanMillimeters: meanOf(surfaceHeightMillimeters)}
}

func (l *leveling) level(surfaceMillimeters, ao, paintCoverage float32) (leveledMillimeters, leveledAO float32) {
	leveled := l.strength * paintCoverage
	return surfaceMillimeters*(1-leveled) + l.meanMillimeters*leveled, ao + (1-ao)*leveled
}
