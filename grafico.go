package main

import "fmt"

func ChartSVG(routes []Route) string {
	mx := 1.0
	for _, r := range routes {
		if r.Km > mx {
			mx = r.Km
		}
	}
	h := 100 + len(routes)*44
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"980\" height=\"%d\" viewBox=\"0 0 980 %d\">", h, h)
	s += fmt.Sprintf("<rect width=\"980\" height=\"%d\" rx=\"24\" fill=\"#0b1220\"/>", h)
	s += "<text x=\"30\" y=\"44\" font-size=\"24\" font-weight=\"800\" fill=\"#f8fafc\">ARA 1896 · route distance (km)</text>"
	for i, r := range routes {
		y := 70 + i*44
		bw := int(560 * r.Km / mx)
		s += fmt.Sprintf("<text x=\"30\" y=\"%d\" font-size=\"16\" fill=\"#e2e8f0\">%s %s</text>", y+20, r.Highway, r.Name)
		s += fmt.Sprintf("<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"13\" fill=\"#4ade80\"/>", y, bw)
		s += fmt.Sprintf("<text x=\"%d\" y=\"%d\" font-size=\"16\" font-weight=\"700\" fill=\"#f8fafc\">%.0f km</text>", 312+bw, y+20, r.Km)
	}
	return s + "</svg>\n"
}
