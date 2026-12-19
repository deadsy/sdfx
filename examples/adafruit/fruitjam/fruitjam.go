//-----------------------------------------------------------------------------
/*

Adafruit Fruit Jam Board Support

https://www.adafruit.com/product/6200

The board is held by M3 machine screws that run up from underneath, through
the base and the standoffs. Each standoff has a through hole, counterbored
from the bottom so the screw head sits below the bottom surface. The base
extends past the board so the corner mounting holes can be screwed down with
the board installed.

*/
//-----------------------------------------------------------------------------

package fruitjam

import (
	"github.com/deadsy/sdfx/obj"
	"github.com/deadsy/sdfx/sdf"
	v2 "github.com/deadsy/sdfx/vec/v2"
	v3 "github.com/deadsy/sdfx/vec/v3"
)

//-----------------------------------------------------------------------------

const baseThickness = 6.0
const pillarHeight = 10.0
const pillarDiameter = 7.0

// M3 bottom screws
const screwHoleDiameter = 3.4   // clearance through hole
const counterBoreDiameter = 6.5 // clears an M3 socket head (5.5mm)
const counterBoreDepth = 3.5    // M3 socket head is 3mm tall

// z offset for the center of a pillar sitting on the base
const pillarZ = 0.5 * (pillarHeight + baseThickness)

//-----------------------------------------------------------------------------
// Fruit Jam board

// board size (holes are 3.81mm in from each edge)
const boardX = 85.73
const boardY = 53.98

// mounting hole spacing (TP2..TP5)
const holeX = 81.92 - 3.81
const holeY = 50.17 - 3.81

func boardPositions() []v2.Vec {
	const dX = holeX * 0.5
	const dY = holeY * 0.5
	return []v2.Vec{
		{dX, dY},
		{-dX, -dY},
		{dX, -dY},
		{-dX, dY},
	}
}

// boardStandoffs returns solid standoffs, the holes are drilled later.
func boardStandoffs() (sdf.SDF3, error) {
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: pillarDiameter,
	}
	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	var positions v3.VecSet
	for _, p := range boardPositions() {
		positions = append(positions, v3.Vec{p.X, p.Y, pillarZ})
	}
	return sdf.Multi3D(s, positions), nil
}

// boardHoles returns the through holes for the standoffs, counterbored from
// the bottom of the base.
func boardHoles() (sdf.SDF3, error) {
	// extend the hole slightly past both surfaces for a clean cut
	const ext = 1.0
	const l = baseThickness + pillarHeight + 2*ext
	h, err := obj.CounterBoredHole3D(l, 0.5*screwHoleDiameter, 0.5*counterBoreDiameter, counterBoreDepth+ext)
	if err != nil {
		return nil, err
	}
	// counterbore is at +z, flip it to the bottom
	h = sdf.Transform3D(h, sdf.RotateX(sdf.DtoR(180)))
	// hole spans the base bottom (-baseThickness/2) to the pillar top
	const zOfs = 0.5 * pillarHeight
	var positions v3.VecSet
	for _, p := range boardPositions() {
		positions = append(positions, v3.Vec{p.X, p.Y, zOfs})
	}
	return sdf.Multi3D(h, positions), nil
}

//-----------------------------------------------------------------------------

// Support returns the Fruit Jam support board.
func Support() (sdf.SDF3, error) {

	// the base is wider than the board so the corner holes clear the PCB
	const baseX = boardX + 25.0
	const baseY = boardY + 10.0

	s0, err := boardStandoffs()
	if err != nil {
		return nil, err
	}

	// base
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{5.0, 5.0, 5.0, 5.0},
		HolePattern:  [4]string{"x", "x", "x", "x"}, // corners only
	}
	p0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}

	// cutout inside the standoffs
	c0 := sdf.Box2D(v2.Vec{holeX - 16.0, holeY - 16.0}, 3.0)

	// extrude the base
	s1 := sdf.Extrude3D(sdf.Difference2D(p0, c0), baseThickness)

	// filleting
	s2 := sdf.Union3D(s0, s1)
	s2.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	// screw holes for the board
	holes, err := boardHoles()
	if err != nil {
		return nil, err
	}
	return sdf.Difference3D(s2, holes), nil
}

//-----------------------------------------------------------------------------
