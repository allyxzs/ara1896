package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1896 — Brazil Road Trip Atlas (demo, 2026-12-18)",
		"pt": "ARA 1896 — Atlas de Viagens Rodoviárias pelo Brasil (demo, 2026-12-18)",
		"es": "ARA 1896 — Atlas de Viajes por Carretera en Brasil (demo, 2026-12-18)"}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %s %-26s %s → %s  %.0f km  %.0f d  %.0f km/day  %-8s %.1f L  R$ %.2f\n",
			r.Highway, r.Name, r.From, r.To, r.Km, r.Days, r.KmPerDay, r.Pace, r.FuelLiters, r.FuelCost)
	}
	fmt.Printf("%d routes · %.0f km · %.0f days · %.1f L · R$ %.2f · longest %s\n",
		s.Count, s.TotalKm, s.TotalDays, s.FuelLiters, s.FuelCostBRL, s.Longest)
	for _, rt := range s.RegionTotals {
		fmt.Printf("  region %-14s %.0f km (%d routes)\n", rt.Region, rt.Km, rt.Routes)
	}
}
func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1896 1.0.0")
	case "demo":
		s, err := Analyze(DemoRoutes(), 6.0, 12)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "atlas":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1896 atlas exemplo/routes.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req atlasRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Routes, req.FuelPriceBRL, req.KmPerLiter)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRoutes())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | atlas <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
