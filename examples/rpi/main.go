//-----------------------------------------------------------------------------
/*

Raspberry Pi Parts

*/
//-----------------------------------------------------------------------------

package main

import (
	"log"

	"github.com/deadsy/sdfx/examples/rpi/rpi5cam"
	"github.com/deadsy/sdfx/examples/rpi/rpi5cam2"
	"github.com/deadsy/sdfx/examples/rpi/rpisupport"
	"github.com/deadsy/sdfx/examples/rpi/stand"
	"github.com/deadsy/sdfx/render"
	"github.com/deadsy/sdfx/sdf"
)

//-----------------------------------------------------------------------------

// material shrinkage
const shrink = 1.0 / 0.999 // PLA ~0.1%
//const shrink = 1.0/0.995; // ABS ~0.5%

//-----------------------------------------------------------------------------

func main() {
	s, err := stand.DisplayStand()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(sdf.ScaleUniform3D(s, shrink), "display_stand.stl", render.NewMarchingCubesOctree(300))

	s, err = rpi5cam.Support()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(sdf.ScaleUniform3D(s, shrink), "rpi5cam.stl", render.NewMarchingCubesOctree(300))

	s, err = rpi5cam2.Support()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(sdf.ScaleUniform3D(s, shrink), "rpi5cam2.stl", render.NewMarchingCubesOctree(300))

	s, err = rpisupport.Support()
	if err != nil {
		log.Fatalf("error: %s", err)
	}
	render.ToSTL(sdf.ScaleUniform3D(s, shrink), "rpi_support.stl", render.NewMarchingCubesOctree(300))

}

//-----------------------------------------------------------------------------
