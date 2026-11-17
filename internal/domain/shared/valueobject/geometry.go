package valueobject

import (
	"encoding/json"
	"fmt"
	"math"
)

// GeometryType — тип геометрии по спецификации GeoJSON (RFC 7946).
type GeometryType string

const (
	GeometryPoint        GeometryType = "Point"
	GeometryMultiPoint   GeometryType = "MultiPoint"
	GeometryLineString   GeometryType = "LineString"
	GeometryPolygon      GeometryType = "Polygon"
	GeometryMultiPolygon GeometryType = "MultiPolygon"
)

// ErrInvalidGeometry — geometry не является валидным GeoJSON-объектом
// геометрии (неизвестный/отсутствующий type, битые coordinates и т.п.).
var ErrInvalidGeometry = fmt.Errorf("geometry: invalid geojson geometry")

// Geometry — геометрия контура узла в стандартном формате GeoJSON.
// Хранится "как есть": Type и Coordinates соответствуют полям GeoJSON
// geometry-объекта один в один (https://datatracker.ietf.org/doc/html/rfc7946#section-3.1),
// поэтому сериализация/десериализация — это просто encoding/json, без
// какого-либо промежуточного маппинга. Это же значение пишется в PostGIS
// через ST_GeomFromGeoJSON и читается обратно через ST_AsGeoJSON.
//
// Coordinates хранится как json.RawMessage, а не как typed-структура,
// потому что форма координат зависит от Type (точка — [x,y], полигон —
// [][][2]float64, и т.д.) — ровно как в самом GeoJSON. Там, где нужна
// типизированная форма (расчёт площади), она разбирается точечно в
// Area().
type Geometry struct {
	Type        GeometryType    `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

// GeometryFromJSON парсит и валидирует произвольный GeoJSON
// geometry-объект (например, присланный клиентом в теле запроса или
// прочитанный из PostGIS через ST_AsGeoJSON).
func GeometryFromJSON(raw []byte) (Geometry, error) {
	var g Geometry
	if err := json.Unmarshal(raw, &g); err != nil {
		return Geometry{}, fmt.Errorf("%w: %v", ErrInvalidGeometry, err)
	}
	if err := g.Validate(); err != nil {
		return Geometry{}, err
	}
	return g, nil
}

// IsZero — geometry не задана (нулевое значение).
func (g Geometry) IsZero() bool {
	return g.Type == "" && len(g.Coordinates) == 0
}

// Validate проверяет, что geometry — это geojson-объект известного типа
// с непустыми coordinates. Корректность самих координат (кол-во точек,
// замкнутость колец и т.п.) — забота PostGIS/Area(), не общая валидация.
func (g Geometry) Validate() error {
	if g.Type == "" {
		return fmt.Errorf("%w: missing type", ErrInvalidGeometry)
	}
	switch g.Type {
	case GeometryPoint, GeometryMultiPoint, GeometryLineString, GeometryPolygon, GeometryMultiPolygon:
	default:
		return fmt.Errorf("%w: unsupported type %q", ErrInvalidGeometry, g.Type)
	}
	if len(g.Coordinates) == 0 || string(g.Coordinates) == "null" {
		return fmt.Errorf("%w: missing coordinates", ErrInvalidGeometry)
	}
	return nil
}

// earthRadiusMeters — экваториальный радиус WGS84. Используется в
// формуле расчёта площади (см. Area).
const earthRadiusMeters = 6378137.0

// Area вычисляет площадь контура в квадратных метрах для типов, у
// которых в принципе есть понятие площади (Polygon, MultiPolygon).
// Координаты ожидаются в WGS84 в порядке GeoJSON: [долгота, широта].
//
// ok=false (без ошибки) означает, что у этого типа геометрии площади не
// бывает (Point, LineString, MultiPoint) — это не невалидное состояние,
// просто площадь неприменима.
//
// Формула — сферический избыток (алгоритм Chamberlain/Duquette, JPL),
// тот же подход, что использует, например, Turf.js. Даёт точное для
// практических целей приближение площади поля/участка на сфере без
// зависимости от PostGIS — расчёт делается прямо в домене при Create.
func (g Geometry) Area() (area float64, ok bool, err error) {
	switch g.Type {
	case GeometryPolygon:
		var rings [][][]float64
		if err := json.Unmarshal(g.Coordinates, &rings); err != nil {
			return 0, false, fmt.Errorf("%w: %v", ErrInvalidGeometry, err)
		}
		a, err := polygonArea(rings)
		if err != nil {
			return 0, false, err
		}
		return a, true, nil

	case GeometryMultiPolygon:
		var polygons [][][][]float64
		if err := json.Unmarshal(g.Coordinates, &polygons); err != nil {
			return 0, false, fmt.Errorf("%w: %v", ErrInvalidGeometry, err)
		}
		var total float64
		for _, rings := range polygons {
			a, err := polygonArea(rings)
			if err != nil {
				return 0, false, err
			}
			total += a
		}
		return total, true, nil

	default:
		return 0, false, nil
	}
}

// polygonArea считает площадь полигона (внешнее кольцо минус дыры).
// rings[0] — внешний контур, rings[1:] — внутренние кольца (дыры).
func polygonArea(rings [][][]float64) (float64, error) {
	if len(rings) == 0 {
		return 0, fmt.Errorf("%w: polygon without rings", ErrInvalidGeometry)
	}
	var total float64
	for i, ring := range rings {
		if len(ring) < 3 {
			return 0, fmt.Errorf("%w: ring requires at least 3 points", ErrInvalidGeometry)
		}
		a := math.Abs(ringArea(ring))
		if i == 0 {
			total += a
		} else {
			total -= a
		}
	}
	return total, nil
}

// ringArea — площадь одного кольца в м² на сфере earthRadiusMeters по
// формуле сферического избытка (JPL/Chamberlain-Duquette):
// https://trs.jpl.nasa.gov/handle/2014/41271
func ringArea(coords [][]float64) float64 {
	n := len(coords)
	if n < 3 {
		return 0
	}
	var area float64
	for i := 0; i < n; i++ {
		var lowerIdx, middleIdx, upperIdx int
		switch i {
		case n - 2:
			lowerIdx, middleIdx, upperIdx = n-2, n-1, 0
		case n - 1:
			lowerIdx, middleIdx, upperIdx = n-1, 0, 1
		default:
			lowerIdx, middleIdx, upperIdx = i, i+1, i+2
		}
		p1, p2, p3 := coords[lowerIdx], coords[middleIdx], coords[upperIdx]
		area += (radians(p3[0]) - radians(p1[0])) * math.Sin(radians(p2[1]))
	}
	return area * earthRadiusMeters * earthRadiusMeters / 2
}

func radians(deg float64) float64 {
	return deg * math.Pi / 180
}

// NewPoint создаёт Point-геометрию из координат (WGS84, порядок GeoJSON: lon, lat).
func NewPoint(lon, lat float64) (Geometry, error) {
	coords, err := json.Marshal([]float64{lon, lat})
	if err != nil {
		return Geometry{}, fmt.Errorf("%w: %v", ErrInvalidGeometry, err)
	}
	g := Geometry{Type: GeometryPoint, Coordinates: coords}
	if err := g.Validate(); err != nil {
		return Geometry{}, err
	}
	return g, nil
}

// PointCoords возвращает координаты Point-геометрии (lat, lon).
// Для не-Point возвращает ErrInvalidGeometry.
func (g Geometry) PointCoords() (lat, lon float64, err error) {
	if g.Type != GeometryPoint {
		return 0, 0, fmt.Errorf("%w: not a point (got %q)", ErrInvalidGeometry, g.Type)
	}
	var c []float64
	if err := json.Unmarshal(g.Coordinates, &c); err != nil {
		return 0, 0, fmt.Errorf("%w: %v", ErrInvalidGeometry, err)
	}
	if len(c) != 2 {
		return 0, 0, fmt.Errorf("%w: point must have 2 coordinates", ErrInvalidGeometry)
	}
	return c[1], c[0], nil // GeoJSON: [lon, lat] → возвращаем (lat, lon)
}
