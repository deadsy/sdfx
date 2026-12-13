//-----------------------------------------------------------------------------
/*

HPE AP-723H, AP-725, AP-745 and AP-845 Mounting Boards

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

var baseThickness = 3.0
var pillarHeight = 15.0

//-----------------------------------------------------------------------------

func ap723hSupport() (sdf.SDF3, error) {

	const w0 = 20
	const l0 = 60
	const h0 = 6

	b0, _ := sdf.Box3D(v3.Vec{w0, l0, h0}, 0)

	const h1 = 3.7
	const l1 = 47

	b1, _ := sdf.Box3D(v3.Vec{w0, l1, h1}, 0)
	zOfs := 0.5 * (h1 - h0)
	yOfs := 0.5 * (l1 - l0)
	b1 = sdf.Transform3D(b1, sdf.Translate3d(v3.Vec{0, yOfs, zOfs}))

	hole, _ := sdf.Cylinder3D(h0-h1, 1.2, 0)
	xOfs := 0.5*w0 - 3.0
	yOfs = l1 - 0.5*l0
	zOfs = 0.5 * h1
	hole = sdf.Transform3D(hole, sdf.Translate3d(v3.Vec{xOfs, yOfs, zOfs}))

	s := sdf.Difference3D(b0, sdf.Union3D(b1, hole))

	return s, nil
}

func ap723hStandoffs() (sdf.SDF3, error) {

	// standoffs with screw holes
	k0 := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 10.0,
		HoleDepth:      10.0,
		HoleDiameter:   4.0,
	}

	k1 := &obj.StandoffParms{
		PillarHeight:   pillarHeight + 2.0,
		PillarDiameter: 5.5,
		HoleDepth:      10.0,
		HoleDiameter:   2.4, // #4 screw
	}

	s0, _ := obj.Standoff3D(k0)
	s1, _ := obj.Standoff3D(k1)
	s := sdf.Union3D(s0, s1)

	zOfs := 0.5 * (pillarHeight + baseThickness)

	positions0 := v3.VecSet{
		{0, 0, zOfs},
		{103.0, 0, zOfs},
		{103.0, 152.0, zOfs},
		{0, 152.0, zOfs},
	}

	return sdf.Multi3D(s, positions0), nil
}

func ap723hMount() (sdf.SDF3, error) {

	pcbX := 102.5
	pcbY := 152.0

	baseX := pcbX + 20.0
	baseY := pcbY + 20.0

	// base
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY},
		CornerRadius: 5.0,
	}
	s0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}

	// cutouts
	c1 := sdf.Box2D(v2.Vec{baseX - 35, baseY - 35}, 5.0)

	// extrude the base
	s2 := sdf.Extrude3D(sdf.Difference2D(s0, c1), baseThickness)
	xOfs := 0.5 * pcbX
	yOfs := 0.5 * pcbY
	s2 = sdf.Transform3D(s2, sdf.Translate3d(v3.Vec{xOfs, yOfs, 0}))

	// reinforcing ribs
	const ribHeight = 5.0
	r0, _ := sdf.Box3D(v3.Vec{3.0, 0.9 * pcbY, ribHeight}, 0)
	yOfs = 0.5 * pcbY
	xOfs = pcbX
	zOfs := 0.5 * (ribHeight + baseThickness)
	r0 = sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{0, yOfs, zOfs}))
	r1 := sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{xOfs, 0, 0}))

	r2, _ := sdf.Box3D(v3.Vec{0.8 * pcbX, 3.0, ribHeight}, 0)
	yOfs = pcbY
	xOfs = 0.5 * pcbX
	r2 = sdf.Transform3D(r2, sdf.Translate3d(v3.Vec{xOfs, 0, zOfs}))
	r3 := sdf.Transform3D(r2, sdf.Translate3d(v3.Vec{0, yOfs, 0}))

	s2 = sdf.Union3D(s2, r0, r1, r2, r3)

	// add the standoffs
	s3, err := ap723hStandoffs()
	if err != nil {
		return nil, err
	}

	s4 := sdf.Union3D(s2, s3)
	s4.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	return s4, nil
}

//-----------------------------------------------------------------------------

func ap725Standoffs() (sdf.SDF3, error) {

	zOfs := 0.5 * (pillarHeight + baseThickness)

	// standoffs with screw holes
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 138.0 * sdf.Mil * 2.0,
		HoleDepth:      10.0,
		HoleDiameter:   2.4, // #4 screw
	}

	positions0 := v3.VecSet{
		{0, 0, zOfs},
		{5984.255 * sdf.Mil, 0, zOfs},
		{5551.185 * sdf.Mil, 4704.72 * sdf.Mil, zOfs},
		{433.071 * sdf.Mil, 4704.72 * sdf.Mil, zOfs},
		{2700.795 * sdf.Mil, 5389.76 * sdf.Mil, zOfs},
		{3714.565 * sdf.Mil, 1708.66 * sdf.Mil, zOfs},
	}

	s, _ := obj.Standoff3D(k)
	s0 := sdf.Multi3D(s, positions0)

	return s0, nil
}

func ap725Mount() (sdf.SDF3, error) {

	baseX := 165.0
	baseY := 150.0

	pcbX := 5984.255 * sdf.Mil
	pcbY := 5389.76 * sdf.Mil

	// base
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{5.0, 5.0, 5.0, 5.0},
		//HolePattern:  [4]string{"xx", "xxx", ".xx", ".xx"},
	}
	s0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}

	// cutouts
	c1 := sdf.Box2D(v2.Vec{100, 65.0}, 3.0)
	c1 = sdf.Transform2D(c1, sdf.Translate2d(v2.Vec{0, 20}))

	c2 := sdf.Box2D(v2.Vec{135, 25.0}, 3.0)
	c2 = sdf.Transform2D(c2, sdf.Translate2d(v2.Vec{0, -50}))

	// extrude the base
	s2 := sdf.Extrude3D(sdf.Difference2D(s0, sdf.Union2D(c1, c2)), baseThickness)
	xOfs := 0.5 * pcbX
	yOfs := 0.5 * pcbY
	s2 = sdf.Transform3D(s2, sdf.Translate3d(v3.Vec{xOfs, yOfs, 0}))

	// reinforcing ribs
	const ribHeight = 5.0
	r0, _ := sdf.Box3D(v3.Vec{3.0, 0.9 * pcbY, ribHeight}, 0)
	yOfs = 0.5 * pcbY
	xOfs = pcbX
	zOfs := 0.5 * (ribHeight + baseThickness)
	r0 = sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{0, yOfs, zOfs}))
	r1 := sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{xOfs, 0, 0}))

	r2, _ := sdf.Box3D(v3.Vec{0.9 * pcbX, 3.0, ribHeight}, 0)
	xOfs = 0.5 * pcbX
	r2 = sdf.Transform3D(r2, sdf.Translate3d(v3.Vec{xOfs, 0, zOfs}))

	s2 = sdf.Union3D(s2, r0, r1, r2)

	// add the standoffs
	s3, err := ap725Standoffs()
	if err != nil {
		return nil, err
	}

	s4 := sdf.Union3D(s2, s3)
	s4.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	return s4, nil
}

//-----------------------------------------------------------------------------

const holeSquare = 6102.36 * sdf.Mil

func ap745Standoffs() (sdf.SDF3, error) {

	zOfs := 0.5 * (pillarHeight + baseThickness)

	// standoffs with screw holes
	k := &obj.StandoffParms{
		PillarHeight:   pillarHeight,
		PillarDiameter: 138.0 * sdf.Mil * 2.0,
		HoleDepth:      10.0,
		HoleDiameter:   2.4, // #4 screw
	}

	positions0 := v3.VecSet{
		{0, holeSquare, zOfs},          // 138 mil
		{0, 0, zOfs},                   // 138 mil
		{holeSquare, holeSquare, zOfs}, // 138 mil
		{holeSquare, 0, zOfs},          // 138 mil

		{3937.01 * sdf.Mil, 7047.24 * sdf.Mil, zOfs}, // 118 mil
		{1240.16 * sdf.Mil, 5570.87 * sdf.Mil, zOfs}, // 118 mil
		{2648.46 * sdf.Mil, 3485.15 * sdf.Mil, zOfs}, // 118 mil
		{3693.46 * sdf.Mil, 610.15 * sdf.Mil, zOfs},  // 118 mil
	}

	s, _ := obj.Standoff3D(k)
	s0 := sdf.Multi3D(s, positions0)

	return s0, nil
}

func ap745Mount() (sdf.SDF3, error) {

	baseX := 170.0
	baseY := 190.0

	pcbX := 6102.36 * sdf.Mil
	pcbY := 7047.24 * sdf.Mil

	// base
	pp := &obj.PanelParms{
		Size:         v2.Vec{baseX, baseY},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{5.0, 5.0, 5.0, 5.0},
		//HolePattern:  [4]string{"xx", "xxx", ".xx", ".xx"},
	}
	s0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}

	// cutouts
	c1 := sdf.Box2D(v2.Vec{140, 50.0}, 3.0)
	c1 = sdf.Transform2D(c1, sdf.Translate2d(v2.Vec{0, -37}))
	c2 := sdf.Box2D(v2.Vec{90.0, 50.0}, 3.0)
	c2 = sdf.Transform2D(c2, sdf.Translate2d(v2.Vec{15, 45}))

	// extrude the base
	s2 := sdf.Extrude3D(sdf.Difference2D(s0, sdf.Union2D(c1, c2)), baseThickness)
	xOfs := 0.5 * pcbX
	yOfs := 0.5 * pcbY
	s2 = sdf.Transform3D(s2, sdf.Translate3d(v3.Vec{xOfs, yOfs, 0}))

	// reinforcing ribs
	const ribHeight = 5.0
	r0, _ := sdf.Box3D(v3.Vec{3.0, 0.75 * pcbY, ribHeight}, 0)
	yOfs = 0.5*pcbY - 12.0
	zOfs := 0.5 * (ribHeight + baseThickness)
	r0 = sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{0, yOfs, zOfs}))
	r1 := sdf.Transform3D(r0, sdf.Translate3d(v3.Vec{holeSquare, 0, 0}))
	s2 = sdf.Union3D(s2, r0, r1)

	// add the standoffs
	s3, err := ap745Standoffs()
	if err != nil {
		return nil, err
	}

	s4 := sdf.Union3D(s2, s3)
	s4.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	return s4, nil
}

//-----------------------------------------------------------------------------

// rib returns a reinforcing rib (sitting on the base) running from
// (x0,y0) to (x1,y1). The rib must be parallel to the x or y axis.
func rib(x0, y0, x1, y1 float64) (sdf.SDF3, error) {
	const width = 3.0
	const height = 5.0
	size := v3.Vec{x1 - x0 + width, y1 - y0 + width, height}
	s, err := sdf.Box3D(size, 0)
	if err != nil {
		return nil, err
	}
	ofs := v3.Vec{0.5 * (x0 + x1), 0.5 * (y0 + y1), 0.5 * (height + baseThickness)}
	return sdf.Transform3D(s, sdf.Translate3d(ofs)), nil
}

// cutout returns a rounded rectangle spanning (x0,y0) to (x1,y1).
func cutout(x0, y0, x1, y1 float64) sdf.SDF2 {
	s := sdf.Box2D(v2.Vec{x1 - x0, y1 - y0}, 3.0)
	return sdf.Transform2D(s, sdf.Translate2d(v2.Vec{0.5 * (x0 + x1), 0.5 * (y0 + y1)}))
}

//-----------------------------------------------------------------------------
// AP-845 (AP-840 PCB: 48R8WB20_SGAHAS-20261013)
// Mounting holes H31..H34: NUT_2__PTH_470X370D (3.7mm min), #6 screws.
// The PCB outline is estimated from the hole positions (7.5mm edge margin).

var ap845Holes = [][2]float64{
	{7.50, 202.32},   // H31
	{234.50, 202.32}, // H32
	{234.50, 25.10},  // H33
	{26.75, 6.93},    // H34
}

// The board is mounted upside down, so the pillars must clear the top side components.
const ap845PillarHeight = 40.0

func ap845Mount() (sdf.SDF3, error) {

	const pcbX = 242.0
	const pcbY = 210.0

	// base, extended beyond the PCB outline on all sides,
	// with mounting holes inside the rib frame (15mm in from the PCB edge)
	const border = 4.0
	const holeMargin = 15.0 + border
	pp := &obj.PanelParms{
		Size:         v2.Vec{pcbX + 2*border, pcbY + 2*border},
		CornerRadius: 5.0,
		HoleDiameter: 3.5,
		HoleMargin:   [4]float64{holeMargin, holeMargin, holeMargin, holeMargin},
		HolePattern:  [4]string{".x.x", ".x.x", ".x.x", ".x.x"}, // 2 per side at 1/4 and 3/4, clear of the cross ribs
	}
	s0, err := obj.Panel2D(pp)
	if err != nil {
		return nil, err
	}
	s0 = sdf.Transform2D(s0, sdf.Translate2d(v2.Vec{0.5 * pcbX, 0.5 * pcbY}))

	// cutouts (PCB coordinates), one per quadrant of the cross ribs
	const crossX = 0.5 * pcbX
	const crossY = 0.5 * pcbY
	const edge = 20.0
	const gap = 6.0
	c := sdf.Union2D(
		cutout(edge, edge, crossX-gap, crossY-gap),
		cutout(crossX+gap, edge, pcbX-edge, crossY-gap),
		cutout(edge, crossY+gap, crossX-gap, pcbY-edge),
		cutout(crossX+gap, crossY+gap, pcbX-edge, pcbY-edge),
	)

	// extrude the base
	s1 := sdf.Extrude3D(sdf.Difference2D(s0, c), baseThickness)

	// reinforcing ribs (PCB coordinates)
	// The perimeter ribs run through the standoffs, plus a central cross.
	x0, x1 := ap845Holes[0][0], ap845Holes[1][0]
	y0, y1 := ap845Holes[3][1], ap845Holes[0][1]
	ribs := [][4]float64{
		{x0, y0, x1, y0},         // bottom (H34)
		{x0, y1, x1, y1},         // top (H31, H32)
		{x0, y0, x0, y1},         // left (H31)
		{x1, y0, x1, y1},         // right (H32, H33)
		{x0, crossY, x1, crossY}, // cross
		{crossX, y0, crossX, y1}, // cross
	}
	parts := []sdf.SDF3{s1}
	for _, r := range ribs {
		s, err := rib(r[0], r[1], r[2], r[3])
		if err != nil {
			return nil, err
		}
		parts = append(parts, s)
	}
	s1 = sdf.Union3D(parts...)

	// standoffs with #6 self-tapping screw holes
	k := &obj.StandoffParms{
		PillarHeight:   ap845PillarHeight,
		PillarDiameter: 10.0,
		HoleDepth:      12.0,
		HoleDiameter:   3.0, // #6 screw
	}
	s, err := obj.Standoff3D(k)
	if err != nil {
		return nil, err
	}
	zOfs := 0.5 * (ap845PillarHeight + baseThickness)
	var positions v3.VecSet
	for _, h := range ap845Holes {
		positions = append(positions, v3.Vec{h[0], h[1], zOfs})
	}
	s2 := sdf.Multi3D(s, positions)

	s3 := sdf.Union3D(s1, s2)
	s3.(*sdf.UnionSDF3).SetMin(sdf.PolyMin(3.0))

	// The board is mounted upside down (top side facing the base).
	// Mirror the platform about the PCB center line (x = pcbX/2) to match.
	m := sdf.Translate3d(v3.Vec{pcbX, 0, 0}).Mul(sdf.MirrorYZ())
	return sdf.Transform3D(s3, m), nil
}

// ap845Support returns an L-shaped support block for the AP-845 board.
// A 13mm wide x 10mm high ledge with a 3mm wide wall rising to 13mm,
// 20mm long, with a vertical #4 screw hole through the ledge.
func ap845Support() (sdf.SDF3, error) {

	const width = 16.0       // x
	const length = 20.0      // y
	const height = 13.0      // z
	const ledgeW = 13.0      // ledge width
	const ledgeH = 10.0      // ledge height
	const holeOfs = 6.3      // hole center to wall face
	const holeDiameter = 2.4 // #4 screw

	s0, err := sdf.Box3D(v3.Vec{width, length, height}, 0)
	if err != nil {
		return nil, err
	}

	// remove the material above the ledge (oversized to avoid coincident faces)
	const ext = 1.0
	c0, err := sdf.Box3D(v3.Vec{ledgeW + ext, length + 2*ext, height - ledgeH + ext}, 0)
	if err != nil {
		return nil, err
	}
	xOfs := -0.5*width + 0.5*(ledgeW-ext)
	zOfs := 0.5*height - 0.5*(height-ledgeH-ext)
	c0 = sdf.Transform3D(c0, sdf.Translate3d(v3.Vec{xOfs, 0, zOfs}))

	// screw hole through the ledge
	c1, err := sdf.Cylinder3D(height+2*ext, 0.5*holeDiameter, 0)
	if err != nil {
		return nil, err
	}
	xOfs = -0.5*width + ledgeW - holeOfs
	c1 = sdf.Transform3D(c1, sdf.Translate3d(v3.Vec{xOfs, 0, 0}))

	return sdf.Difference3D(s0, sdf.Union3D(c0, c1)), nil
}

//-----------------------------------------------------------------------------

func main() {

	ap725, err := ap725Mount()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(ap725, "ap725.stl", render.NewMarchingCubesOctree(500))

	ap745, err := ap745Mount()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(ap745, "ap745.stl", render.NewMarchingCubesOctree(500))

	ap723h, err := ap723hMount()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(ap723h, "ap723h.stl", render.NewMarchingCubesOctree(500))

	support, err := ap723hSupport()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(support, "ap723h_support.stl", render.NewMarchingCubesOctree(500))

	ap845, err := ap845Mount()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(ap845, "ap845.stl", render.NewMarchingCubesOctree(800))

	ap845s, err := ap845Support()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(ap845s, "ap845_support.stl", render.NewMarchingCubesOctree(150))

}

//-----------------------------------------------------------------------------
