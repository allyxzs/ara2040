
package main
import ("encoding/json"; "fmt"; "net/http"; "os"; "strings")
const port = 20400
func demoText() string {
  r, _ := plan(demoItems()); var b strings.Builder
  fmt.Fprintf(&b, "ARA 2040 — Firefighting Robot Notebook (demo, 2026-12-18)\n")
  for _, i := range r.Items { fmt.Fprintf(&b, "- %-22s %v/%v L/min  %v%%  headroom %v  score %v  %s\n", i.Name, i.Demand, i.Capacity, i.Utilization, i.Headroom, i.Score, i.Status) }
  fmt.Fprintf(&b, "total %v/%v L/min · utilization %v%% · %d alerts · top %s · %s", r.TotalDemand, r.TotalCapacity, r.Utilization, r.Alerts, r.TopPriority, r.Recommendation)
  return b.String()
}
func handler() http.Handler {
  mux := http.NewServeMux()
  mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", "text/html; charset=utf-8"); fmt.Fprint(w, pageHTML) })
  mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", "application/json"); fmt.Fprintf(w, "{\"ok\":true,\"agente\":\"ara2040\",\"porta\":%d}", port) })
  mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { res, _ := plan(demoItems()); w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(res) })
  mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
    var in struct { Items []Item `json:"items"` }
    w.Header().Set("Content-Type", "application/json")
    if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&in) != nil { w.WriteHeader(400); fmt.Fprint(w, "{\"error\":\"bad json\"}"); return }
    res, err := plan(in.Items)
    if err != nil { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error": err.Error()}); return }
    json.NewEncoder(w).Encode(res)
  })
  return mux
}
func main() {
  var args []string
  for _, x := range os.Args[1:] { if !strings.HasPrefix(x, "--lang") { args = append(args, x) } }
  cmd := "demo"; if len(args) > 0 { cmd = args[0] }
  switch cmd {
  case "--version", "version": fmt.Println("ara2040 1.0.0")
  case "demo": fmt.Println(demoText())
  case "plan":
    data, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(2) }
    var in struct { Items []Item `json:"items"` }
    if json.Unmarshal(data, &in) != nil { fmt.Fprintln(os.Stderr, "error: bad json"); os.Exit(2) }
    res, err := plan(in.Items); if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(2) }
    out, _ := json.MarshalIndent(res, "", "  "); fmt.Println(string(out))
  case "grafico":
    if len(args) > 1 { os.WriteFile(args[1], []byte(grafico()), 0644) } else { fmt.Print(grafico()) }
  case "serve":
    fmt.Printf("http://127.0.0.1:%d\n", port)
    if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
  default:
    fmt.Fprintln(os.Stderr, "usage: demo | plan <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]"); os.Exit(2)
  }
}
