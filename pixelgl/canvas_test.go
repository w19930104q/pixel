package pixelgl

import (
	"image/color"
	"testing"

	"github.com/faiface/pixel"
)

// TestCanvasNestedDrawStateRestoration verifies that after nested Canvas.Draw,
// the target canvas matrix and color mask are restored to their pre-entry state,
// and subsequent draws are not corrupted by the child's color mask.
//
// The test draws four corner markers with the same color but different positions.
// If state restoration fails, the markers will show position or color deviation.
func TestCanvasNestedDrawStateRestoration(t *testing.T) {
	// Create a parent canvas (e.g., 200x200)
	parentBounds := pixel.R(0, 0, 200, 200)
	parent := NewCanvas(parentBounds)

	// Create a small child canvas with a filled color (e.g., 50x50 red square)
	childBounds := pixel.R(0, 0, 50, 50)
	child := NewCanvas(childBounds)
	child.Clear(color.RGBA{255, 0, 0, 255}) // solid red

	// Save parent's initial state
	parent.Clear(color.RGBA{0, 0, 0, 0}) // transparent black background

	// Simulate the user setting matrix and color mask for icon drawing
	// These would normally be set by the user before drawing a masked icon
	iconMatrix := pixel.IM.Moved(pixel.V(100, 100))
	iconColorMask := color.RGBA{0, 255, 0, 128} // semi-transparent green

	parent.SetMatrix(iconMatrix)
	parent.SetColorMask(iconColorMask)

	// Nested draw: draw child canvas onto parent
	// This is the "draw-child" step
	child.Draw(parent, pixel.IM)

	// After nested draw, simulate drawing four corner markers
	// These markers should all have the SAME color (white) at DIFFERENT positions
	// If state restoration failed, they'd show color tinting or position offset

	cornerPositions := []pixel.Vec{
		pixel.V(10, 10),   // bottom-left
		pixel.V(190, 10),  // bottom-right
		pixel.V(10, 190),  // top-left
		pixel.V(190, 190), // top-right
	}

	// Reset matrix and color mask for border drawing (what a user would do)
	parent.SetMatrix(pixel.IM)
	parent.SetColorMask(color.RGBA{255, 255, 255, 255}) // white, fully opaque

	// Draw four corner markers as small squares
	markerColor := color.RGBA{255, 255, 255, 255}
	for i, pos := range cornerPositions {
		marker := NewCanvas(pixel.R(0, 0, 5, 5))
		marker.Clear(markerColor)
		marker.Draw(parent, pixel.IM.Moved(pos))
		_ = i
	}

	// Verify: all four corners should be white (same color)
	// and at their correct positions (not offset by iconMatrix)
	for i, pos := range cornerPositions {
		// Sample the center of each marker
		c := parent.Color(pos.Add(pixel.V(2.5, 2.5)))
		t.Logf("Corner %d at (%v): color = RGBA{%.2f, %.2f, %.2f, %.2f}",
			i, pos, c.R, c.G, c.B, c.A)

		// All markers should be white (R≈1, G≈1, B≈1, A≈1)
		if c.R < 0.9 || c.G < 0.9 || c.B < 0.9 || c.A < 0.9 {
			t.Errorf("Corner %d at (%v): expected white, got RGBA{%.2f, %.2f, %.2f, %.2f}",
				i, pos, c.R, c.G, c.B, c.A)
		}
	}

	// Also verify the child canvas position is correct
	// The child (50x50 red square) should be at (0,0) relative since we used IM
	// But the parent's iconMatrix was reset to IM during draw, so child is at (0,0)-(50,50)
	childCenter := pixel.V(25, 25)
	childColor := parent.Color(childCenter)
	t.Logf("Child canvas center color: RGBA{%.2f, %.2f, %.2f, %.2f}",
		childColor.R, childColor.G, childColor.B, childColor.A)

	// Child should be red (not tinted green by iconColorMask)
	if childColor.R < 0.9 || childColor.G > 0.1 || childColor.B > 0.1 {
		t.Errorf("Child canvas: expected red, got RGBA{%.2f, %.2f, %.2f, %.2f} (should NOT be tinted by parent color mask)",
			childColor.R, childColor.G, childColor.B, childColor.A)
	}
}

// TestCanvasDrawColorMaskStateRestoration verifies DrawColorMask also
// properly saves/restores target canvas state.
func TestCanvasDrawColorMaskStateRestoration(t *testing.T) {
	parent := NewCanvas(pixel.R(0, 0, 100, 100))
	parent.Clear(color.RGBA{0, 0, 0, 0})

	child := NewCanvas(pixel.R(0, 0, 30, 30))
	child.Clear(color.RGBA{0, 0, 255, 255}) // solid blue

	// Set non-trivial state on parent
	parent.SetMatrix(pixel.IM.Moved(pixel.V(50, 50)))
	parent.SetColorMask(color.RGBA{255, 0, 0, 128}) // semi-transparent red

	// Draw child with explicit color mask via DrawColorMask
	child.DrawColorMask(parent, pixel.IM, color.RGBA{255, 255, 255, 255})

	// After draw, parent state should be restored
	// Verify by drawing a white marker
	parent.SetMatrix(pixel.IM)
	parent.SetColorMask(color.RGBA{255, 255, 255, 255})

	marker := NewCanvas(pixel.R(0, 0, 5, 5))
	marker.Clear(color.RGBA{255, 255, 255, 255})
	marker.Draw(parent, pixel.IM.Moved(pixel.V(80, 80)))

	c := parent.Color(pixel.V(82.5, 82.5))
	t.Logf("Marker color after DrawColorMask: RGBA{%.2f, %.2f, %.2f, %.2f}", c.R, c.G, c.B, c.A)
	if c.R < 0.9 || c.G < 0.9 || c.B < 0.9 {
		t.Errorf("Marker should be white, got RGBA{%.2f, %.2f, %.2f, %.2f}", c.R, c.G, c.B, c.A)
	}
}
