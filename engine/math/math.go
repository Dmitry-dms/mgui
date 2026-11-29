// Package math contains the small vector and matrix subset used by the engine.
// It replaces the external mathgl dependency for engine code.
package math

import stdmath "math"

// Vec2 is a two-component vector.
type Vec2 [2]float32

// Vec3 is a three-component vector.
type Vec3 [3]float32

// Vec4 is a four-component vector, also used for colors.
type Vec4 [4]float32

// Mat4 is a column-major 4x4 matrix, the layout expected by OpenGL.
type Mat4 [16]float32

// X returns the first component.
func (v Vec2) X() float32 { return v[0] }

// Y returns the second component.
func (v Vec2) Y() float32 { return v[1] }

// Add returns v+u.
func (v Vec2) Add(u Vec2) Vec2 { return Vec2{v[0] + u[0], v[1] + u[1]} }

// Sub returns v-u.
func (v Vec2) Sub(u Vec2) Vec2 { return Vec2{v[0] - u[0], v[1] - u[1]} }

// Mul returns v scaled by s.
func (v Vec2) Mul(s float32) Vec2 { return Vec2{v[0] * s, v[1] * s} }

// Dot returns the dot product of v and u.
func (v Vec2) Dot(u Vec2) float32 { return v[0]*u[0] + v[1]*u[1] }

// LenSqr returns the squared length.
func (v Vec2) LenSqr() float32 { return v.Dot(v) }

// Len returns the length.
func (v Vec2) Len() float32 { return float32(stdmath.Sqrt(float64(v.LenSqr()))) }

// Normalize returns a unit-length copy of v (zero for a zero vector).
func (v Vec2) Normalize() Vec2 {
	length := v.Len()
	if length == 0 {
		return Vec2{}
	}
	return v.Mul(1 / length)
}

// X returns the first component.
func (v Vec3) X() float32 { return v[0] }

// Y returns the second component.
func (v Vec3) Y() float32 { return v[1] }

// Z returns the third component.
func (v Vec3) Z() float32 { return v[2] }

// Add returns v+u.
func (v Vec3) Add(u Vec3) Vec3 { return Vec3{v[0] + u[0], v[1] + u[1], v[2] + u[2]} }

// Sub returns v-u.
func (v Vec3) Sub(u Vec3) Vec3 { return Vec3{v[0] - u[0], v[1] - u[1], v[2] - u[2]} }

// Mul returns v scaled by s.
func (v Vec3) Mul(s float32) Vec3 { return Vec3{v[0] * s, v[1] * s, v[2] * s} }

// X returns the first component.
func (v Vec4) X() float32 { return v[0] }

// Y returns the second component.
func (v Vec4) Y() float32 { return v[1] }

// Z returns the third component.
func (v Vec4) Z() float32 { return v[2] }

// W returns the fourth component.
func (v Vec4) W() float32 { return v[3] }

// Add returns v+u.
func (v Vec4) Add(u Vec4) Vec4 {
	return Vec4{v[0] + u[0], v[1] + u[1], v[2] + u[2], v[3] + u[3]}
}

// Mul returns v scaled by s.
func (v Vec4) Mul(s float32) Vec4 {
	return Vec4{v[0] * s, v[1] * s, v[2] * s, v[3] * s}
}

// Mul4 returns the matrix product m*n.
func (m Mat4) Mul4(n Mat4) Mat4 {
	var out Mat4
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			out[col*4+row] = m[row]*n[col*4] +
				m[4+row]*n[col*4+1] +
				m[8+row]*n[col*4+2] +
				m[12+row]*n[col*4+3]
		}
	}
	return out
}

// Ortho builds a column-major orthographic projection matrix.
func Ortho(left, right, bottom, top, near, far float32) Mat4 {
	rl := right - left
	tb := top - bottom
	fn := far - near
	return Mat4{
		2 / rl, 0, 0, 0,
		0, 2 / tb, 0, 0,
		0, 0, -2 / fn, 0,
		-(right + left) / rl, -(top + bottom) / tb, -(far + near) / fn, 1,
	}
}

// Translate3D builds a translation matrix.
func Translate3D(x, y, z float32) Mat4 {
	return Mat4{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		x, y, z, 1,
	}
}

// Scale3D builds a scale matrix.
func Scale3D(x, y, z float32) Mat4 {
	return Mat4{
		x, 0, 0, 0,
		0, y, 0, 0,
		0, 0, z, 0,
		0, 0, 0, 1,
	}
}
