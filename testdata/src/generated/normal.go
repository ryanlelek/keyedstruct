// normal.go is a hand-written file in a package that also contains a
// generated file (gen.go). Its unkeyed literal is still reported: only the
// generated file is skipped, not the whole package.

package generated

var _ = T{3, 4} // want `unkeyed generated\.T literal \(2 fields\)`
