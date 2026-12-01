//-----------------------------------------------------------------------------
/*

Raspberry Pi 4/5 Board Support

The Pi on its own: the rpi5cam support without the camera. The Pi 4 and Pi 5
share the 85 x 56 mm outline and the 58 x 49 mm M2.5 hole pattern (holes 3.5 mm
in from the edges at the end away from the USB/ethernet ports), so the standoffs
are the same as rpi5cam's. The base covers the whole board outline.

*/
//-----------------------------------------------------------------------------

package rpisupport

import (
	"github.com/deadsy/sdfx/obj"
	"github.com/deadsy/sdfx/sdf"
	v2 "github.com/deadsy/sdfx/vec/v2"
	v3 "github.com/deadsy/sdfx/vec/v3"
)

//-----------------------------------------------------------------------------

const baseThickness = 3.0
const pillarHeight = 15.0

// board outline
const boardX = 56.0
const boardY = 85.0

// hole pattern (centers), and the hole inset from the board edges
const rpiX = 49.0
const rpiY = 58.0
const holeInset = 3.5

// y offset of the hole pattern center from the board center: the holes are
// at the far end from the USB/ethernet ports.
const holeOfsY = holeInset + 0.5*rpiY - 0.5*boardY

func rpiStandoffs() (sdf.SDF3, error) {

	// standoffs with screw holes
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 6.0,
		HoleDepth:      10.0,
		HoleDiameter:   2.4, // #4 screw
	}

	const zOfs = 0.5 * (pillarHeight + baseThickness)
	const dX = rpiX * 0.5
	const dY = rpiY * 0.5

	positions := v3.VecSet{
		{dX, holeOfsY + dY, zOfs},
		{-dX, holeOfsY - dY, zOfs},
		{dX, holeOfsY - dY, zOfs},
		{-dX, holeOfsY + dY, zOfs},
	}

	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	return sdf.Multi3D(s, positions), nil
}

//-----------------------------------------------------------------------------

// Support returns the Raspberry Pi 4/5 support board.
func Support() (sdf.SDF3, error) {

	// base: the board outline plus a border
	const border = 5.0
	const baseX = boardX + 2*border
	const baseY = boardY + 2*border

	// mounting holes in the middle of each side, clear of the standoffs
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{5.0, 5.0, 5.0, 5.0},
		HolePattern:  [4]string{".x", ".x", ".x", ".x"}, // one hole at the middle of each side
	}
	p0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}

	// cutout: between the standoffs, clear of the mounting holes
	c0 := sdf.Box2D(v2.Vec{baseX * 0.5, baseY * 0.7}, 3.0)

	// extrude the base
	s0 := sdf.Extrude3D(sdf.Difference2D(p0, c0), baseThickness)

	s1, err := rpiStandoffs()
	if err != nil {
		return nil, err
	}

	// filleting
	s := sdf.Union3D(s0, s1)
	s.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))
	return s, nil
}

//-----------------------------------------------------------------------------
