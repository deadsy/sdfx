//-----------------------------------------------------------------------------
/*

Raspberry Pi 5 with Module 3 Camera Board Support (bottom screw variant)

A variant of rpi5cam where the Pi is held by M2.5 machine screws that run up
from underneath, through the base and the Pi standoffs. The base is thicker
and each Pi standoff has a through hole, counterbored from the bottom so the
screw head sits below the bottom surface. All the pillars are shorter.

*/
//-----------------------------------------------------------------------------

package rpi5cam2

import (
	"github.com/deadsy/sdfx/obj"
	"github.com/deadsy/sdfx/sdf"
	v2 "github.com/deadsy/sdfx/vec/v2"
	v3 "github.com/deadsy/sdfx/vec/v3"
)

//-----------------------------------------------------------------------------

const baseThickness = 6.0
const pillarHeight = 10.0

// M2.5 bottom screws
const screwHoleDiameter = 3.0   // clearance through hole
const counterBoreDiameter = 6.0 // clears an M2.5 socket (4.5mm) or pan (5mm) head
const counterBoreDepth = 3.5    // M2.5 socket head is 2.5mm tall

// z offset for the center of a pillar sitting on the base
const pillarZ = 0.5 * (pillarHeight + baseThickness)

//-----------------------------------------------------------------------------
// RPi Camera Module 3

const cameraX = 21.0
const cameraY = 12.5

func cameraStandoffs(yOfs float64) (sdf.SDF3, error) {

	// standoffs with screw holes
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 5.0,
		HoleDepth:      8.0,
		HoleDiameter:   2.4, // #4 screw
	}

	const dX = cameraX * 0.5
	const dY = cameraY * 0.5

	positions := v3.VecSet{
		{dX, yOfs + dY, pillarZ},
		{-dX, yOfs - dY, pillarZ},
		{dX, yOfs - dY, pillarZ},
		{-dX, yOfs + dY, pillarZ},
	}

	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	return sdf.Multi3D(s, positions), nil
}

//-----------------------------------------------------------------------------
// RPi 5

const rpiX = 49.0
const rpiY = 58.0

func rpiPositions(yOfs float64) []v2.Vec {
	const dX = rpiX * 0.5
	const dY = rpiY * 0.5
	return []v2.Vec{
		{dX, yOfs + dY},
		{-dX, yOfs - dY},
		{dX, yOfs - dY},
		{-dX, yOfs + dY},
	}
}

// rpiStandoffs returns solid standoffs, the holes are drilled later.
func rpiStandoffs(yOfs float64) (sdf.SDF3, error) {
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 6.0,
	}
	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	var positions v3.VecSet
	for _, p := range rpiPositions(yOfs) {
		positions = append(positions, v3.Vec{p.X, p.Y, pillarZ})
	}
	return sdf.Multi3D(s, positions), nil
}

// rpiHoles returns the through holes for the Pi standoffs, counterbored from
// the bottom of the base.
func rpiHoles(yOfs float64) (sdf.SDF3, error) {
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
	for _, p := range rpiPositions(yOfs) {
		positions = append(positions, v3.Vec{p.X, p.Y, zOfs})
	}
	return sdf.Multi3D(h, positions), nil
}

//-----------------------------------------------------------------------------

// Support returns the Raspberry Pi 5 + camera support board.
func Support() (sdf.SDF3, error) {

	const baseX = 65.0
	const baseY = 140.0
	// extra base length at the Pi end (+y), so the corner holes there clear
	// the Pi PCB and can be screwed down with the Pi installed
	const baseExt = 5.0

	const rpiOffset = 0.5*(baseY-rpiY) - 28.0
	const camOffset = 0.5*(cameraY-baseY) + 13.0

	s0, err := cameraStandoffs(camOffset)
	if err != nil {
		return nil, err
	}
	s1, err := rpiStandoffs(rpiOffset)
	if err != nil {
		return nil, err
	}

	// base
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY + baseExt},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{5.0, 5.0, 5.0, 5.0},
		HolePattern:  [4]string{"x", "x", "x", "x"}, // corners only
	}
	p0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}
	// grow the panel at the Pi end only
	p0 = sdf.Transform2D(p0, sdf.Translate2d(v2.Vec{0, 0.5 * baseExt}))

	// cutout
	c0 := sdf.Box2D(v2.Vec{baseX * 0.5, baseY * 0.65}, 3.0)
	c0 = sdf.Transform2D(c0, sdf.Translate2d(v2.Vec{0, 15.0}))

	// extrude the base
	s4 := sdf.Extrude3D(sdf.Difference2D(p0, c0), baseThickness)

	// filleting
	s5 := sdf.Union3D(s0, s1, s4)
	s5.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	// screw holes for the Pi
	holes, err := rpiHoles(rpiOffset)
	if err != nil {
		return nil, err
	}
	return sdf.Difference3D(s5, holes), nil
}

//-----------------------------------------------------------------------------
