// Package lakhua provides fast, offline reverse geocoding for India using H3.
// Keywords: reverse geocoding, offline geocoding, india geocoding, geocoding,
// geospatial, GIS, H3, H3 index, OpenStreetMap, OSM, point in polygon, bounding
// box, admin boundaries, geospatial indexing, coordinates, latitude, longitude,
// city, state, district, tehsil, postal code, pincode, batch geocoding, location
// lookup, no api key, free geocoding, india maps.
package lakhua

import (
	"fmt"
	"math"
	"strconv"
	"time"

	h3 "github.com/uber/h3-go/v4"
)

type LocationDetails struct {
	City     string  `json:"city"`
	State    string  `json:"state"`
	District *string `json:"district,omitempty"`
	Pincode  *string `json:"pincode,omitempty"`
}

type GeocodeResult struct {
	LocationDetails
	MatchedH3         string `json:"matched_h3"`
	MatchedResolution int    `json:"matched_resolution"`
}

type GeocodeOptions struct {
	Resolution int
	Fallback   *bool
	Debug      bool
}

type ReverseGeocoder struct {
	dataLoader *ReverseGeoDataLoader
}

var (
	defaultDataLoader = &ReverseGeoDataLoader{cache: &storeCache{}}
	defaultGeocoder   = &ReverseGeocoder{dataLoader: defaultDataLoader}
)

func GetDataLoader() *ReverseGeoDataLoader {
	return defaultDataLoader
}

func GetGeocoder() *ReverseGeocoder {
	return defaultGeocoder
}

func Geocode(lat float64, lon float64, options *GeocodeOptions) *GeocodeResult {
	return defaultGeocoder.Geocode(lat, lon, options)
}

func GeocodeH3(h3Index string, options *GeocodeOptions) *GeocodeResult {
	return defaultGeocoder.GeocodeH3(h3Index, options)
}

func (g *ReverseGeocoder) Geocode(lat float64, lon float64, options *GeocodeOptions) *GeocodeResult {
	if math.IsNaN(lat) || math.IsNaN(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nil
	}

	s := newSettings(options)
	cell, err := h3.LatLngToCell(h3.NewLatLng(lat, lon), s.resolution)
	if err != nil {
		if s.debug {
			fmt.Printf("[lakhua][debug] h3 conversion failed: %v\n", err)
		}
		return nil
	}
	return g.lookup(cell, s)
}

func (g *ReverseGeocoder) GeocodeH3(h3Index string, options *GeocodeOptions) *GeocodeResult {
	s := newSettings(options)
	raw, err := strconv.ParseUint(h3Index, 16, 64)
	cell := h3.Cell(raw)
	if err != nil || !cell.IsValid() {
		if s.debug {
			fmt.Println("[lakhua][debug] invalid h3 index provided")
		}
		return nil
	}
	return g.lookup(cell, s)
}

func (g *ReverseGeocoder) lookup(cell h3.Cell, s settings) *GeocodeResult {
	var startedAt time.Time
	if s.debug {
		startedAt = time.Now()
	}
	start := min(cell.Resolution(), maxResolution)
	end := max(start, minResolution)
	if s.fallback {
		end = minResolution
	}

	for res := start; res >= end; res-- {
		candidate, err := cell.Parent(res)
		if err != nil {
			return nil
		}
		key := candidate.String()
		store := g.dataLoader.store(res, s.debug)

		var lookupStartedAt time.Time
		if s.debug {
			lookupStartedAt = time.Now()
		}
		match, ok := store[key]
		if s.debug {
			fmt.Printf("[lakhua][debug] lookup key %s in r%d took %.3fms\n", key, res, time.Since(lookupStartedAt).Seconds()*1000)
		}
		if !ok {
			continue
		}

		if s.debug {
			fmt.Printf("[lakhua][debug] match found in %.3fms\n", time.Since(startedAt).Seconds()*1000)
		}
		return &GeocodeResult{
			LocationDetails: LocationDetails{
				City:     match.City,
				State:    match.State,
				District: cloneString(match.District),
				Pincode:  cloneString(match.Pincode),
			},
			MatchedH3:         key,
			MatchedResolution: res,
		}
	}

	if s.debug {
		fmt.Printf("[lakhua][debug] no match found in %.3fms\n", time.Since(startedAt).Seconds()*1000)
	}
	return nil
}

type settings struct {
	resolution int
	fallback   bool
	debug      bool
}

func newSettings(options *GeocodeOptions) settings {
	s := settings{resolution: defaultResolution, fallback: true}
	if options == nil {
		return s
	}
	if options.Resolution != 0 {
		s.resolution = max(minResolution, min(maxResolution, options.Resolution))
	}
	if options.Fallback != nil {
		s.fallback = *options.Fallback
	}
	s.debug = options.Debug
	return s
}

func cloneString(s *string) *string {
	if s == nil {
		return nil
	}
	v := *s
	return &v
}
