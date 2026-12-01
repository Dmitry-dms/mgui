package demo

import (
	"path/filepath"

	"github.com/Dmitry-dms/mgui/engine/scene"
)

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

// CampaignFrom returns the campaign starting at the built-in scene file. It
// returns nil when the file is not part of the campaign.
func CampaignFrom(file string) []Level {
	base := filepath.Base(file)
	levels := Levels()
	for i, level := range levels {
		if level.File == base {
			return levels[i:]
		}
	}
	return nil
}
