package lakhua

import (
	"math"
	"reflect"
	"regexp"
	"sync"
	"testing"
	"time"
)

func boolOption(v bool) *bool {
	return &v
}

func setupTestStores() {
	GetDataLoader().SetStoresForTesting(map[int]map[string]LocationDetails{
		5: {"8560145bfffffff": {City: "New Delhi", State: "Delhi"}},
		4: {"8460145ffffffff": {City: "Delhi Region", State: "Delhi"}},
	})
}

func teardownTestStores() {
	GetDataLoader().SetStoresForTesting(nil)
	GetDataLoader().ClearStoreCache()
}

func TestGeocodeH3(t *testing.T) {
	setupTestStores()
	defer teardownTestStores()

	const sibling = "85601443fffffff"
	tests := []struct {
		name    string
		index   string
		opts    *GeocodeOptions
		city    string
		matched int
	}{
		{name: "exact match", index: "8560145bfffffff", city: "New Delhi", matched: 5},
		{name: "falls back to parent", index: sibling, city: "Delhi Region", matched: 4},
		{name: "fallback disabled", index: sibling, opts: &GeocodeOptions{Fallback: boolOption(false)}},
		{name: "coarser than supported", index: "836014fffffffff"},
		{name: "not hex", index: "invalid"},
		{name: "hex prefix", index: "0x8560145bfffffff"},
		{name: "empty", index: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GeocodeH3(tt.index, tt.opts)
			if tt.city == "" {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil || got.City != tt.city || got.MatchedResolution != tt.matched {
				t.Fatalf("got %+v, want %s at r%d", got, tt.city, tt.matched)
			}
		})
	}
}

func TestGeocodeKnownPlaces(t *testing.T) {
	teardownTestStores()
	tests := []struct {
		name     string
		lat, lon float64
		city     string
		state    string
	}{
		{"Delhi", 28.6139, 77.2090, "New Delhi", "Delhi"},
		{"Mumbai", 19.0760, 72.8777, "Mumbai", "Maharashtra"},
		{"Bengaluru", 12.9716, 77.5946, "Bengaluru", "Karnataka"},
		{"Kolkata", 22.5726, 88.3639, "Kolkata", "West Bengal"},
		{"Chennai", 13.0827, 80.2707, "Chennai Corporation", "Tamil Nadu"},
		{"Hyderabad", 17.3850, 78.4867, "Hyderabad", "Telangana"},
		{"Itanagar", 27.0844, 93.6053, "Itanagar", "Arunachal Pradesh"},
		{"Tawang", 27.5860, 91.8590, "Tawang", "Arunachal Pradesh"},
		{"Leh", 34.1526, 77.5771, "Leh", "Ladakh"},
		{"Port Blair", 11.6234, 92.7265, "Sri Vijaya Puram", "Andaman and Nicobar Islands"},
		{"Gandhidham", 23.0753, 70.1337, "Gandhidham", "Gujarat"},
		{"Kathmandu", 27.7172, 85.3240, "", ""},
		{"Dhaka", 23.8103, 90.4125, "", ""},
		{"Arabian Sea", 15.0, 65.0, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Geocode(tt.lat, tt.lon, nil)
			if tt.city == "" {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil || got.City != tt.city || got.State != tt.state {
				t.Fatalf("got %+v, want %s, %s", got, tt.city, tt.state)
			}
		})
	}
}

func TestGeocodeRejectsInvalidCoordinates(t *testing.T) {
	teardownTestStores()
	for _, p := range [][2]float64{
		{999, 999}, {90.000001, 77}, {28, -180.000001},
		{28.6139, 77.2090 + 360}, {180 - 28.6139, 77.2090 - 180},
		{math.NaN(), 77}, {28, math.NaN()}, {math.Inf(1), 77}, {28, math.Inf(-1)},
	} {
		if got := Geocode(p[0], p[1], nil); got != nil {
			t.Errorf("Geocode(%v, %v) = %+v, want nil", p[0], p[1], got)
		}
	}
}

func TestBundledDataRoundTrip(t *testing.T) {
	teardownTestStores()
	for res := minResolution; res <= maxResolution; res++ {
		store := mustDecodeStore(res)
		if len(store) == 0 {
			t.Fatalf("bundled store r%d is empty", res)
		}
		for key, want := range store {
			got := GeocodeH3(key, &GeocodeOptions{Fallback: boolOption(false)})
			if got == nil || got.MatchedH3 != key || got.MatchedResolution != res || !reflect.DeepEqual(got.LocationDetails, want) {
				t.Fatalf("GeocodeH3(%s) = %+v, want %+v at r%d", key, got, want, res)
			}
		}
	}
}

func TestBundledDataQuality(t *testing.T) {
	plainName := regexp.MustCompile(`^[ -~]+$`)
	pincode := regexp.MustCompile(`^[1-9][0-9]{5}$`)
	for res := minResolution; res <= maxResolution; res++ {
		for key, v := range mustDecodeStore(res) {
			names := []string{v.City, v.State}
			if v.District != nil {
				names = append(names, *v.District)
			}
			for _, name := range names {
				if !plainName.MatchString(name) {
					t.Errorf("r%d %s: name %q is empty or not plain ASCII", res, key, name)
				}
			}
			if v.State == "Unknown" {
				t.Errorf("r%d %s: unknown state", res, key)
			}
			if v.Pincode != nil && !pincode.MatchString(*v.Pincode) {
				t.Errorf("r%d %s: invalid pincode %q", res, key, *v.Pincode)
			}
		}
	}
}

func TestResultDoesNotAliasStore(t *testing.T) {
	teardownTestStores()
	first := Geocode(12.9716, 77.5946, nil)
	if first == nil || first.City != "Bengaluru" || first.State != "Karnataka" || first.District == nil || first.Pincode == nil {
		t.Fatalf("expected Bengaluru, Karnataka with district and pincode, got %+v", first)
	}
	district, pincode := *first.District, *first.Pincode
	*first.District, *first.Pincode = "mutated", "mutated"

	second := Geocode(12.9716, 77.5946, nil)
	if *second.District != district || *second.Pincode != pincode {
		t.Fatalf("store was mutated through a result: got %q %q, want %q %q", *second.District, *second.Pincode, district, pincode)
	}
}

func TestConcurrentGeocodeAndClearCache(t *testing.T) {
	teardownTestStores()
	done := make(chan struct{})
	clearerDone := make(chan struct{})
	go func() {
		defer close(clearerDone)
		for {
			select {
			case <-done:
				return
			default:
				GetDataLoader().ClearStoreCache()
				time.Sleep(time.Millisecond)
			}
		}
	}()

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 300 {
				if r := Geocode(12.9716, 77.5946, nil); r == nil || r.City != "Bengaluru" {
					t.Errorf("unexpected result: %+v", r)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(done)
	<-clearerDone
}
