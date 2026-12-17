package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type Entry struct {
	Date     string  `json:"date"`
	Mood     float64 `json:"mood"`
	Sleep    float64 `json:"sleep"`
	Appetite float64 `json:"appetite"`
	Pain     float64 `json:"pain"`
}
type Diary struct {
	Entries []Entry `json:"entries"`
}
type Item struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type Result struct {
	Entries     int      `json:"entries"`
	MoodAvg     float64  `json:"mood_avg"`
	SleepAvg    float64  `json:"sleep_avg"`
	AppetiteAvg float64  `json:"appetite_avg"`
	PainAvg     float64  `json:"pain_avg"`
	MoodTrend   float64  `json:"mood_trend"`
	Flags       []string `json:"flags"`
	Items       []Item   `json:"items"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func Analyze(d Diary) Result {
	r := Result{Entries: len(d.Entries), Flags: []string{}}
	if len(d.Entries) == 0 {
		r.Flags = append(r.Flags, "no entries yet")
		return r
	}
	var mood, sleep, appetite, pain float64
	highPain := 0
	for _, e := range d.Entries {
		mood += e.Mood
		sleep += e.Sleep
		appetite += e.Appetite
		pain += e.Pain
		if e.Pain >= 7 {
			highPain++
		}
	}
	k := float64(len(d.Entries))
	r.MoodAvg, r.SleepAvg, r.AppetiteAvg, r.PainAvg = round1(mood/k), round1(sleep/k), round1(appetite/k), round1(pain/k)
	r.MoodTrend = round1(d.Entries[len(d.Entries)-1].Mood - d.Entries[0].Mood)
	if highPain >= 2 {
		r.Flags = append(r.Flags, "repeated high pain: consider talking to a health professional")
	}
	if r.SleepAvg < 6 {
		r.Flags = append(r.Flags, "average sleep below 6 hours")
	}
	r.Items = []Item{{"mood", fmt.Sprint(r.MoodAvg)}, {"sleep h", fmt.Sprint(r.SleepAvg)}, {"appetite", fmt.Sprint(r.AppetiteAvg)}, {"pain", fmt.Sprint(r.PainAvg)}}
	return r
}

func Demo() Result {
	return Analyze(Diary{Entries: []Entry{
		{"2026-12-10", 3, 6.5, 3, 4}, {"2026-12-11", 4, 7, 3, 3}, {"2026-12-12", 4, 6, 4, 3},
		{"2026-12-13", 5, 7.5, 4, 2}, {"2026-12-14", 5, 7, 4, 2},
	}})
}

func Grafico() string {
	r := Demo()
	labels := []string{"mood", "sleep", "appetite", "pain"}
	values := []float64{r.MoodAvg, r.SleepAvg, r.AppetiteAvg, r.PainAvg}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 290"><rect width="640" height="290" rx="20" fill="#201607"/><text x="32" y="40" fill="#fff" font-family="sans-serif" font-size="20" font-weight="bold">Senior Diary - demo averages</text>`)
	for i, v := range values {
		h := int(v / 8 * 180)
		x := 70 + i*140
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="72" height="%d" rx="10" fill="#fbbf24"/><text x="%d" y="%d" text-anchor="middle" fill="#fff" font-family="sans-serif" font-size="16">%v</text><text x="%d" y="258" text-anchor="middle" fill="#c9d2e0" font-family="sans-serif" font-size="13">%s</text>`, x, 230-h, h, x+36, 222-h, v, x+36, labels[i])
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func ParseDiary(data []byte) (Diary, error) {
	var d Diary
	err := json.Unmarshal(data, &d)
	return d, err
}
