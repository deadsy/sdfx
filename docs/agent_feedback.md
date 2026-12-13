# sdfx: Feedback from an AI Agent

These notes come from using sdfx to model 3D-printed parts with an AI coding
agent (Claude Code). The example was the AP-845 L-shaped support block in
`examples/hpe/main.go`, built from a hand-drawn sketch.

## What works well

- **A model is just a Go program.** An agent can read, write, diff and review
  it like any other code, and the compiler catches many mistakes before
  anything renders. GUI-based CAD is much harder for an agent.
- **Combining shapes is simple.** The support block was a box, minus a box,
  minus a cylinder. Most printed parts (brackets, standoffs, enclosures,
  mounting plates) fit that pattern.
- **Regression checks are already built in.** The `SHA1SUM` files and
  `make stldiff` let the agent confirm that other examples didn't change.
- **The `obj/` library holds useful knowledge.** Standoffs, panels and threads
  mean an agent doesn't have to re-derive common parts.
- **Rounded joins are cheap.** Setting the blend function on a union (e.g.
  `SetMin(sdf.PolyMin(3.0))`) gives fillets that are painful in mesh-based
  tools.

## Where it was harder than it needed to be

1. **The agent couldn't see the result.** To check the part, the agent wrote a
   Python script that parses the STL and prints coordinate ranges. That works,
   but it's indirect and easy to get wrong.
2. **Placing shapes takes manual arithmetic.** Shapes are created centred on
   the origin, so every cut needs offset maths like
   `-0.5*width + 0.5*(ledgeW-ext)`. This is where sign and off-by-half errors
   are most likely. The `cutout(x0,y0,x1,y1)` helper in `examples/hpe/main.go`
   exists for the same reason.
3. **Avoiding shared faces is manual.** Cutting shapes have to be slightly
   oversized so their faces don't line up exactly with the solid's. Every user
   has to know to do that.
4. **Choosing the resolution is guesswork.** 300 cells gave a 35 MB STL for a
   16 mm block, and 150 cells still gave 9 MB. Marching cubes covers flat faces
   with huge numbers of small triangles, and nothing helps pick a sensible
   value.
5. **Errors get dropped.** The examples often discard errors with
   `b0, _ := sdf.Box3D(...)`, so agents copy that habit.
6. **Print sizes live outside the code.** Values like "#4 screw = 2.4 mm hole
   in PLA" are kept in notes rather than in the library.

## Features that would help agents most

Roughly in order of value:

1. **A shaded preview image.** Something like
   `render.ToPNG3(s, "preview.png", views...)` that shows a few views (front,
   top, side, isometric) in one image. Agents can read images, so this would
   let them compare a part against a drawing directly. This is the biggest win.
2. **Geometry checks that can run in a test.** For example:
   - a check that the bounding box matches expected dimensions within a
     tolerance
   - a check that a point is inside or outside the solid, such as "the hole
     centre is empty"
   - a check that a line passes straight through, to test "the hole goes all
     the way through"
   - estimates of volume and thinnest wall

   These would turn "the agent believes it matches the drawing" into a test,
   and they'd suit the existing `make test` setup.
3. **Placing shapes by corners or edges** instead of only by centre, e.g.
   `BoxFromCorners(min, max)` or an option like "align this face to that face".
   This removes most of the offset maths.
4. **A cross-section tool.** A function that slices the solid at a given height
   and outputs SVG or PNG. Holes, wall thicknesses and pockets are easy to
   check in a cross-section.
5. **A table of print sizes in `obj/`.** For example, a lookup for "#4 screw,
   tapped into PLA" that returns 2.4 mm, plus clearance-hole sizes and so on,
   so the numbers live in code rather than in notes.
6. **Smaller output files.** Either simplify the mesh after rendering, or set
   the resolution from the smallest feature size. Dual contouring keeps sharp
   edges with fewer triangles, so making it easy to use for boxy parts would
   help.
7. **A short guide for agents.** A doc listing the conventions: shapes are
   centred, oversize your cuts, propagate errors, the print sizes this repo
   uses, and how to verify a part.

## Limitations to keep in mind

- Marching cubes slightly bevels sharp corners, by about one cell. That doesn't
  matter for printing, but it would for precise mating parts.
- Large or detailed models render slowly, because every point is evaluated
  across the whole shape tree.
- There's no constraint-based sketching, so parametric relationships are only
  as good as the Go code that expresses them.

## Suggested starting point

Start with the preview image and the geometry checks. Together they would let
an agent verify a part against a drawing in one step instead of parsing STLs by
hand.
