package demo

import "github.com/Dmitry-dms/mgui/engine/scene"

// Level describes one step of the built-in campaign.
type Level struct {
	Name     string
	File     string
	NewWorld func() *scene.World
}

// Levels returns the built-in campaign in play order.
func Levels() []Level {
	return []Level{
		{Name: "Sunny Land", File: "platformer.json", NewWorld: NewSunnyLandWorld},
		{Name: "Sunset Ridge", File: "level2.json", NewWorld: NewSunnyLandLevel2},
	}
}
