package primitives

import engmath "github.com/Dmitry-dms/mgui/engine/math"

type Collider2D struct {
	offset engmath.Vec2
}

func DefCollider2D() *Collider2D {
	coll := Collider2D{
		offset: engmath.Vec2{},
	}
	return &coll
}
