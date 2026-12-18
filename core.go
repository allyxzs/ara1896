package main

import (
	"fmt"
	"sort"
)

type Route struct {
	Name       string  `json:"name"`
	Highway    string  `json:"highway"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Region     string  `json:"region"`
	Km         float64 `json:"km"`
	Days       float64 `json:"days"`
	Highlights int     `json:"highlights"`
}
type Report struct {
	Route
	FuelLiters float64 `json:"fuel_liters"`
	FuelCost   float64 `json:"fuel_cost_brl"`
	KmPerDay   float64 `json:"km_per_day"`
	Pace       string  `json:"pace"`
}
type RegionTotal struct {
	Region string  `json:"region"`
	Km     float64 `json:"km"`
	Routes int     `json:"routes"`
}
type Card struct {
	Title  string `json:"title"`
	Sub    string `json:"sub"`
	Badge  string `json:"badge"`
	Value  string `json:"value"`
	Detail string `json:"detail"`
}
type Stat struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Summary struct {
	Count        int           `json:"count"`
	TotalKm      float64       `json:"total_km"`
	TotalDays    float64       `json:"total_days"`
	FuelLiters   float64       `json:"fuel_liters"`
	FuelCostBRL  float64       `json:"fuel_cost_brl"`
	Longest      string        `json:"longest"`
	RegionTotals []RegionTotal `json:"region_totals"`
	Reports      []Report      `json:"reports"`
	Stats        []Stat        `json:"stats"`
	Cards        []Card        `json:"cards"`
}

func DemoRoutes() []Route {
	return []Route{
		{"Litoral Nordestino", "BR-101", "Recife", "Salvador", "Nordeste", 840, 3, 6},
		{"Planalto Central", "BR-040", "Brasília", "Rio de Janeiro", "Centro-Oeste", 1170, 3, 5},
		{"Transamazônica", "BR-230", "Cabedelo", "Lábrea", "Norte", 4260, 14, 7},
		{"Amazônia Ocidental", "BR-319", "Manaus", "Porto Velho", "Norte", 880, 4, 4},
		{"Costa Catarinense-Gaúcha", "BR-101", "Florianópolis", "Porto Alegre", "Sul", 460, 2, 5},
		{"Sertão Baiano", "BR-116", "Fortaleza", "Feira de Santana", "Nordeste", 1020, 3, 4},
	}
}
func Pace(kmPerDay float64) string {
	if kmPerDay <= 300 {
		return "relaxed"
	} else if kmPerDay <= 550 {
		return "balanced"
	}
	return "intense"
}
func Analyze(routes []Route, fuelPrice, kmPerLiter float64) (Summary, error) {
	if len(routes) == 0 {
		return Summary{}, fmt.Errorf("no routes")
	}
	if fuelPrice <= 0 {
		fuelPrice = 6.0
	}
	if kmPerLiter <= 0 {
		kmPerLiter = 12
	}
	s := Summary{Count: len(routes)}
	maxKm := 0.0
	byRegion := map[string]*RegionTotal{}
	for _, r := range routes {
		if r.Km <= 0 || r.Days <= 0 {
			return Summary{}, fmt.Errorf("route %s needs km>0 and days>0", r.Name)
		}
		liters := r.Km / kmPerLiter
		rep := Report{Route: r, FuelLiters: liters, FuelCost: liters * fuelPrice,
			KmPerDay: r.Km / r.Days, Pace: Pace(r.Km / r.Days)}
		s.Reports = append(s.Reports, rep)
		s.TotalKm += r.Km
		s.TotalDays += r.Days
		s.FuelLiters += liters
		s.FuelCostBRL += rep.FuelCost
		if r.Km > maxKm {
			maxKm = r.Km
			s.Longest = r.Name
		}
		rt, ok := byRegion[r.Region]
		if !ok {
			rt = &RegionTotal{Region: r.Region}
			byRegion[r.Region] = rt
		}
		rt.Km += r.Km
		rt.Routes++
	}
	for _, rt := range byRegion {
		s.RegionTotals = append(s.RegionTotals, *rt)
	}
	sort.Slice(s.RegionTotals, func(i, j int) bool { return s.RegionTotals[i].Km > s.RegionTotals[j].Km })
	sort.Slice(s.Reports, func(i, j int) bool { return s.Reports[i].Km > s.Reports[j].Km })
	s.Stats = []Stat{
		{"stat_routes", fmt.Sprintf("%d", s.Count)},
		{"stat_km", fmt.Sprintf("%.0f", s.TotalKm)},
		{"stat_fuel", fmt.Sprintf("%.2f", s.FuelCostBRL)},
		{"stat_longest", s.Longest},
	}
	for _, r := range s.Reports {
		s.Cards = append(s.Cards, Card{
			Title: r.Highway + " · " + r.Name,
			Sub:   r.From + " → " + r.To + " · " + r.Region,
			Badge: r.Pace,
			Value: fmt.Sprintf("%.0f km", r.Km),
			Detail: fmt.Sprintf("%.0f d · %.0f km/day · %.1f L · R$ %.2f · %d highlights",
				r.Days, r.KmPerDay, r.FuelLiters, r.FuelCost, r.Highlights),
		})
	}
	return s, nil
}
func longestKm(reports []Report) float64 {
	mx := 0.0
	for _, r := range reports {
		if r.Km > mx {
			mx = r.Km
		}
	}
	return mx
}
