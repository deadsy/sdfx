//-----------------------------------------------------------------------------
/*

Power Brick Support Brackets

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

const wallThickness = 4.0
const holeClearance = 0.8

//-----------------------------------------------------------------------------

const powerBrickX = 53.0 + holeClearance
const powerBrickY = 37.0 + holeClearance
const powerBrickZ = 113.0

const powerPlugX = 33.0
const powerPlugY = 26.0
const powerPlugZ = 2.0 * wallThickness

const powerCableX = 17.0
const powerCableY = 25.0
const powerCableZ = 2.0 * wallThickness

func powerBrick() (sdf.SDF3, error) {
	v0 := v3.Vec{powerBrickX, powerBrickY, powerBrickZ}
	brick, err := sdf.Box3D(v0, 0)
	if err != nil {
		return nil, err
	}

	v1 := v3.Vec{powerPlugX, powerPlugY, powerPlugZ}
	plug, err := sdf.Box3D(v1, 0)
	if err != nil {
		return nil, err
	}
	offsetY := 1.0
	offsetZ := 0.5 * (powerBrickZ + powerPlugZ)
	plug = sdf.Transform3D(plug, sdf.Translate3d(v3.Vec{0, offsetY, offsetZ}))

	v2 := v3.Vec{powerCableX, powerCableY, powerCableZ}
	cable, err := sdf.Box3D(v2, 0)
	if err != nil {
		return nil, err
	}
	offsetY = -0.5 * (powerBrickY - powerCableY)
	offsetZ = -0.5 * (powerBrickZ + powerCableZ)
	cable = sdf.Transform3D(cable, sdf.Translate3d(v3.Vec{0, offsetY, offsetZ}))

	return sdf.Union3D(brick, plug, cable), nil
}

//-----------------------------------------------------------------------------

const endPieceLength = 20.0

func endPiece() (sdf.SDF3, error) {

	const rounding = 2.0

	const bodyX = powerBrickX + 2.0*wallThickness
	const bodyY = powerBrickY + wallThickness
	const bodyZ = endPieceLength

	v0 := v3.Vec{bodyX, bodyY, bodyZ}
	body, err := sdf.Box3D(v0, rounding)
	if err != nil {
		return nil, err
	}

	const margin = 6.0
	const footSize = 15.0

	const footX = powerBrickX + 2.0*(wallThickness+footSize)
	const footY = endPieceLength

	k := obj.PanelParms{
		Size:         v2.Vec{footX, footY},
		CornerRadius: rounding,
		HoleDiameter: 3.5, // #6 screw
		HoleMargin:   [4]float64{margin, margin, margin, margin},
		HolePattern:  [4]string{"", ".x", "", ".x"},
		Thickness:    wallThickness,
	}
	foot, err := obj.Panel3D(&k)
	if err != nil {
		return nil, err
	}
	foot = sdf.Transform3D(foot, sdf.RotateX(sdf.DtoR(90)))
	offsetY := 0.5 * (wallThickness - bodyY)
	foot = sdf.Transform3D(foot, sdf.Translate3d(v3.Vec{0, offsetY, 0}))

	return sdf.Union3D(body, foot), nil
}

//-----------------------------------------------------------------------------

func plugEnd() (sdf.SDF3, error) {

	end, err := endPiece()
	if err != nil {
		return nil, err
	}
	offsetY := 0.5 * wallThickness
	offsetZ := 0.5*(powerBrickZ-endPieceLength) + wallThickness
	end = sdf.Transform3D(end, sdf.Translate3d(v3.Vec{0, offsetY, offsetZ}))

	body, err := powerBrick()
	if err != nil {
		return nil, err
	}

	return sdf.Difference3D(end, body), nil
}

func cableEnd() (sdf.SDF3, error) {

	end, err := endPiece()
	if err != nil {
		return nil, err
	}
	offsetY := 0.5 * wallThickness
	offsetZ := -0.5*(powerBrickZ-endPieceLength) - wallThickness
	end = sdf.Transform3D(end, sdf.Translate3d(v3.Vec{0, offsetY, offsetZ}))

	body, err := powerBrick()
	if err != nil {
		return nil, err
	}

	return sdf.Difference3D(end, body), nil
}

//-----------------------------------------------------------------------------

func main() {
	s, err := powerBrick()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(s, "brick.stl", render.NewMarchingCubesOctree(300))

	s, err = endPiece()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(s, "end.stl", render.NewMarchingCubesOctree(300))

	s, err = plugEnd()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(s, "plug_end.stl", render.NewMarchingCubesOctree(300))

	s, err = cableEnd()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(s, "cable_end.stl", render.NewMarchingCubesOctree(300))
}

//-----------------------------------------------------------------------------
