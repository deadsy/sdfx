//-----------------------------------------------------------------------------
/*

Box3 Tests

*/
//-----------------------------------------------------------------------------

package sdf

import (
	"testing"

	v3 "github.com/deadsy/sdfx/vec/v3"
)

//-----------------------------------------------------------------------------

func Test_Box3_Distances(t *testing.T) {
	b := Box3{v3.Vec{X: 0, Y: 0, Z: 0}, v3.Vec{X: 1, Y: 1, Z: 1}}
	tests := []struct {
		p      v3.Vec
		result Interval
	}{
		{v3.Vec{X: 0.5, Y: 0.5, Z: 0.5}, Interval{0, 0.75}}, // inside
		{v3.Vec{X: 0.5, Y: 0.5, Z: 2}, Interval{1, 4.5}},    // nearest to a face
		{v3.Vec{X: 0.5, Y: 2, Z: 2}, Interval{2, 8.25}},     // nearest to an edge
		{v3.Vec{X: -1, Y: 0.5, Z: 2}, Interval{2, 8.25}},    // nearest to an edge
		{v3.Vec{X: 2, Y: 2, Z: 2}, Interval{3, 12}},         // nearest to a vertex
	}
	for _, v := range tests {
		x := b.MinMaxDist2(v.p)
		if !x.Equals(v.result, tolerance) {
			t.Errorf("point %v: expected %v, actual %v", v.p, v.result, x)
		}
	}
}

//-----------------------------------------------------------------------------
