package primitives

import (
	engmath "github.com/Dmitry-dms/mgui/engine/math"
	"github.com/Dmitry-dms/mgui/engine/physics2d/rigidbody"
)

type Circle struct {
	radius float32
	body   *rigidbody.RigidBody2D
}

func DefCircle() *Circle {
	return &Circle{
		radius: 1,
		body:   &rigidbody.RigidBody2D{},
	}
}

func (c *Circle) GetRadius() float32 {
	return c.radius
}
func (c *Circle) GetCenter() engmath.Vec2 {
	return c.body.GetPosition()
}
func (c *Circle) SetRadius(rad float32) {
	c.radius = rad
}
