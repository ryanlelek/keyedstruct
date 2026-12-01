package basic

type Point struct{ X, Y int }

type Single struct{ Only int }

var _ = Point{1, 2} // want `unkeyed basic\.Point literal \(2 fields\)`

var _ = Point{X: 1, Y: 2}

var _ = Single{5} // want `unkeyed basic\.Single literal \(1 field\)`

var _ = Point{}

var _ = []int{1, 2, 3}
