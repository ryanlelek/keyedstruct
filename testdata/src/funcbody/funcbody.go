package funcbody

type Point struct{ X, Y int }

type Config struct {
	Host string
	Port int
}

// Literals inside a function body are reported and fixed just like the
// package-level ones in the other fixtures: as an assignment right-hand
// side, an elided slice element, and a multi-line value.
func build() (Point, []Point, Config) {
	p := Point{1, 2} // want `unkeyed funcbody\.Point literal \(2 fields\)`

	pts := []Point{{3, 4}} // want `unkeyed funcbody\.Point literal \(2 fields\)`

	cfg := Config{ // want `unkeyed funcbody\.Config literal \(2 fields\)`
		"localhost",
		8080,
	}

	return p, pts, cfg
}
