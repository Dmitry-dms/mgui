package widgets

import "testing"

type stubWidget struct{}

func (stubWidget) Id() string                { return "" }
func (stubWidget) UpdatePosition([4]float32) {}
func (stubWidget) Height() float32           { return 0 }
func (stubWidget) Width() float32            { return 0 }
func (stubWidget) BoundingBox() [4]float32   { return [4]float32{} }
func (stubWidget) ToggleUpdate()             {}

func TestWidgetsCachePruneByAge(t *testing.T) {
	c := New()

	c.SetFrame(1)
	c.Add("a", stubWidget{})
	c.Add("b", stubWidget{})

	c.SetFrame(10)
	c.Get("a") // touch a

	c.SetFrame(20)
	removed := c.Prune(15, 100)

	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, ok := c.Get("a"); !ok {
		t.Fatal("recently used widget must stay")
	}
	if _, ok := c.Get("b"); ok {
		t.Fatal("stale widget must be evicted")
	}
}

func TestWidgetsCachePruneByLimit(t *testing.T) {
	c := New()
	c.SetFrame(1)
	for _, id := range []string{"a", "b", "c", "d"} {
		c.Add(id, stubWidget{})
		c.SetFrame(c.frame + 1)
	}

	removed := c.Prune(1000, 2)
	if removed != 2 {
		t.Fatalf("removed = %d, want 2", removed)
	}
	if c.Len() != 2 {
		t.Fatalf("len = %d, want 2", c.Len())
	}
}
