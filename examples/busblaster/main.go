//-----------------------------------------------------------------------------
/*

Bus Blaster v4.1a + JTAG Adapter Support Board

One base carrying a Bus Blaster v4.1a and a jtag_adapter2 board in a line,
connected by a short 20-pin ribbon:

	USB -> [Bus Blaster]  20-pin  ->  20-pin [JTAG adapter] -> target

Both boards are mounted right side up. All dimensions are from the gerbers
(gerbers/ and board_mount_holes.txt). Coordinates are in mm, with the origin
at the lower left corner of the Bus Blaster outline.

Bus Blaster v4.1a: 90.0 x 56.0 mm outline. Four 3.2 mm holes, 4.0 mm in from
each edge (82 x 48 mm apart). USB on the left edge; the 2x10 JTAG header runs
along the right edge (x 80.0..82.6), centered on y = 28.

JTAG adapter (jtag_adapter2): 50 x 50 mm outline. Four 2.2 mm holes, 3.0 mm in
from each corner (44 x 44 mm apart). Mounted turned 180 degrees, so its 2x10
input header faces the Bus Blaster and the target connector faces away from it.
The hole pattern is symmetric, so the standoffs don't depend on the rotation.

The two boards share a center line (y = bbY/2); the ribbon takes up the small
offset between the two 20-pin headers.

*/
//-----------------------------------------------------------------------------

package main

import (
	"log"

	"github.com/deadsy/sdfx/obj"
	"github.com/deadsy/sdfx/render"
	"github.com/deadsy/sdfx/sdf"
	v2 "github.com/deadsy/sdfx/vec/v2"
	v3 "github.com/deadsy/sdfx/vec/v3"
)

//-----------------------------------------------------------------------------

const baseThickness = 3.0
const pillarHeight = 15.0 // clearance for through-hole leads under the boards

// Bus Blaster v4.1a
const bbX = 90.0
const bbY = 56.0

var bbHoles = [][2]float64{
	{4.0, 4.0},
	{86.0, 4.0},
	{86.0, 52.0},
	{4.0, 52.0},
}

// JTAG adapter
const jaSize = 50.0
const jaHoleInset = 3.0

// gap between the board outlines (room for the ribbon connectors)
const boardGap = 15.0

// lower left corner of the adapter outline, on the Bus Blaster center line
const jaX0 = bbX + boardGap
const jaY0 = 0.5 * (bbY - jaSize)

func jaHoles() [][2]float64 {
	x0, x1 := jaX0+jaHoleInset, jaX0+jaSize-jaHoleInset
	y0, y1 := jaY0+jaHoleInset, jaY0+jaSize-jaHoleInset
	return [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

//-----------------------------------------------------------------------------

// cutout returns a rounded rectangle spanning (x0,y0) to (x1,y1).
func cutout(x0, y0, x1, y1 float64) sdf.SDF2 {
	s := sdf.Box2D(v2.Vec{x1 - x0, y1 - y0}, 3.0)
	return sdf.Transform2D(s, sdf.Translate2d(v2.Vec{0.5 * (x0 + x1), 0.5 * (y0 + y1)}))
}

// standoffs returns standoffs at the given hole positions.
func standoffs(k *obj.StandoffParms, holes [][2]float64) (sdf.SDF3, error) {
	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	zOfs := 0.5 * (k.PillarHeight + baseThickness)
	var positions v3.VecSet
	for _, h := range holes {
		positions = append(positions, v3.Vec{h[0], h[1], zOfs})
	}
	return sdf.Multi3D(s, positions), nil
}

//-----------------------------------------------------------------------------

func busblasterMount() (sdf.SDF3, error) {

	ja := jaHoles()
	jx0, jx1 := ja[0][0], ja[1][0]
	jy0, jy1 := ja[0][1], ja[2][1]
	bx0, bx1 := bbHoles[0][0], bbHoles[1][0]
	by0, by1 := bbHoles[0][1], bbHoles[2][1]

	// base: covers both board outlines plus a border
	const border = 4.0
	x0, x1 := -border, jaX0+jaSize+border
	y0 := min(0.0, jaY0) - border
	y1 := max(bbY, jaY0+jaSize) + border
	base := sdf.Box2D(v2.Vec{x1 - x0, y1 - y0}, 5.0)
	base = sdf.Transform2D(base, sdf.Translate2d(v2.Vec{0.5 * (x0 + x1), 0.5 * (y0 + y1)}))

	// cutouts under each board, clear of the standoffs and base mounting holes
	bxMid := 0.5 * (bx0 + bx1)
	c := sdf.Union2D(
		cutout(bx0+12, by0+6, bxMid-4, by1-6), // Bus Blaster, left half
		cutout(bxMid+4, by0+6, bx1-6, by1-6),  // Bus Blaster, right half
		cutout(jx0+6, jy0+6, jx1-12, jy1-6),   // adapter
	)

	// base mounting holes: near the outer ends, close to the long sides
	const holeMargin = 5.0               // hole center from the long edges
	hole, err := sdf.Circle2D(0.5 * 3.3) // #4 clearance
	if err != nil {
		return nil, err
	}
	bbHoleX := bx0 + 8.0
	jaHoleX := jx1 - 8.0
	holes := sdf.Multi2D(hole, v2.VecSet{
		{bbHoleX, y0 + holeMargin}, {bbHoleX, y1 - holeMargin},
		{jaHoleX, y0 + holeMargin}, {jaHoleX, y1 - holeMargin},
	})

	s0 := sdf.Extrude3D(sdf.Difference2D(base, sdf.Union2D(c, holes)), baseThickness)

	parts := []sdf.SDF3{s0}

	// Bus Blaster standoffs: 3.2 mm board holes, #4 self-tapping screws
	s1, err := standoffs(&obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 6.0,
		HoleDepth:      10.0,
		HoleDiameter:   2.4, // #4 screw
	}, bbHoles)
	if err != nil {
		return nil, err
	}

	// JTAG adapter standoffs: 2.2 mm board holes, #2 self-tapping screws
	s2, err := standoffs(&obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 5.0,
		HoleDepth:      8.0,
		HoleDiameter:   1.85, // #2 screw (~85% of major diameter, as for #4/#6)
	}, ja)
	if err != nil {
		return nil, err
	}

	parts = append(parts, s1, s2)
	s := sdf.Union3D(parts...)
	s.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))
	return s, nil
}

//-----------------------------------------------------------------------------

func main() {
	s, err := busblasterMount()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(s, "busblaster.stl", render.NewMarchingCubesOctree(1200))
}

//-----------------------------------------------------------------------------
