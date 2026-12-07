package config

import "fmt"

const (
	MinResolution     = 4
	MaxResolution     = 5
	DefaultResolution = MaxResolution
	DataFilePrefix    = "reverse_geo_"
)

var SupportedResolutions = []int{4, 5}

func ClampResolution(resolution int) int {
	if resolution < MinResolution {
		return MinResolution
	}
	if resolution > MaxResolution {
		return MaxResolution
	}
	return resolution
}

func DataFileName(resolution int) string {
	return fmt.Sprintf("%s%d.json", DataFilePrefix, resolution)
}
