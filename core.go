
package main
import ("encoding/json"; "fmt"; "math"; "sort")
type Item struct { Name string `json:"name"`; Demand float64 `json:"demand"`; Capacity float64 `json:"capacity"`; Urgency float64 `json:"urgency"` }
type Row struct { Name string `json:"name"`; Demand float64 `json:"demand"`; Capacity float64 `json:"capacity"`; Urgency float64 `json:"urgency"`;
  Utilization float64 `json:"utilization"`; Headroom float64 `json:"headroom"`; Score float64 `json:"score"`; Status string `json:"status"` }
type Result struct { Items []Row `json:"items"`; TotalDemand float64 `json:"total_demand"`; TotalCapacity float64 `json:"total_capacity"`;
  Utilization float64 `json:"utilization"`; Alerts int `json:"alerts"`; TopPriority string `json:"top_priority"`; Recommendation string `json:"recommendation"` }
var demoJSON = `[{"name": "Unit R-1 hose", "demand": 780, "capacity": 800, "urgency": 5}, {"name": "Unit R-2 hose", "demand": 640, "capacity": 800, "urgency": 4}, {"name": "Tanker shuttle", "demand": 950, "capacity": 1200, "urgency": 3}, {"name": "Foam tender", "demand": 410, "capacity": 500, "urgency": 4}, {"name": "Cooling loop", "demand": 8.8, "capacity": 10.0, "urgency": 5}, {"name": "Hydrant feed", "demand": 1500, "capacity": 1600, "urgency": 4}]`
func demoItems() []Item { var it []Item; json.Unmarshal([]byte(demoJSON), &it); return it }
func r2(x float64) float64 { return math.Round((x+1e-9)*100) / 100 }
func plan(items []Item) (Result, error) {
  if len(items) == 0 { return Result{}, fmt.Errorf("items must be a non-empty array") }
  var rows []Row; var td, tc float64
  for _, it := range items {
    if it.Name == "" { return Result{}, fmt.Errorf("each item needs a name") }
    if it.Capacity <= 0 { return Result{}, fmt.Errorf("capacity must be > 0: %s", it.Name) }
    if it.Demand < 0 { return Result{}, fmt.Errorf("demand must be >= 0: %s", it.Name) }
    if it.Urgency < 1 || it.Urgency > 5 { return Result{}, fmt.Errorf("urgency must be 1-5: %s", it.Name) }
    u := r2(it.Demand / it.Capacity * 100); status := "ok"
    if u >= 95 || (it.Urgency >= 5 && u >= 85) { status = "critical" } else if u >= 75 { status = "watch" }
    rows = append(rows, Row{it.Name, it.Demand, it.Capacity, it.Urgency, u, r2(it.Capacity - it.Demand), r2(it.Urgency * math.Min(u, 150) / 10), status})
    td += it.Demand; tc += it.Capacity
  }
  sort.Slice(rows, func(i, j int) bool { return rows[i].Score > rows[j].Score })
  alerts := 0; crit := false
  for _, r := range rows { if r.Status != "ok" { alerts++ }; if r.Status == "critical" { crit = true } }
  rec := "monitor"; if crit { rec = "expand" } else if alerts > 0 { rec = "rebalance" }
  return Result{rows, r2(td), r2(tc), r2(td / tc * 100), alerts, rows[0].Name, rec}, nil
}
func grafico() string {
  s := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 400\"><rect width=\"900\" height=\"400\" rx=\"24\" fill=\"#070b14\"/><text x=\"20\" y=\"36\" font-family=\"sans-serif\" font-size=\"24\" fill=\"#ffffff\">ARA 2040 — Firefighting Robot Notebook utilization</text>\n"
  for i, it := range demoItems() {
    u := r2(it.Demand / it.Capacity * 100); w := math.Min(u, 120) / 120 * 560
    s += fmt.Sprintf("<text x=\"20\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#eef2ff\">%s</text><rect x=\"230\" y=\"%d\" width=\"560\" height=\"24\" rx=\"12\" fill=\"#ffffff22\"/><rect x=\"230\" y=\"%d\" width=\"%.2f\" height=\"24\" rx=\"12\" fill=\"#4ade80\"/><text x=\"800\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#eef2ff\">%.2f%%</text>\n", 70+i*52, it.Name, 52+i*52, 52+i*52, w, 70+i*52, u)
  }
  return s + "</svg>\n"
}
