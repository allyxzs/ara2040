
package main
import ("encoding/json"; "net/http/httptest"; "os"; "regexp"; "sort"; "strings"; "testing")
func TestDemo(t *testing.T) { r, err := plan(demoItems()); if err != nil { t.Fatal(err) }
  if r.TotalDemand != 4288.8 || r.TotalCapacity != 4910.0 || r.TopPriority != "Unit R-1 hose" || r.Recommendation != "expand" { t.Fatalf("bad demo: %+v", r) } }
func TestStatusBands(t *testing.T) { r, _ := plan([]Item{{"a",96,100,1},{"b",80,100,1},{"c",10,100,1}})
  var s []string; for _, i := range r.Items { s = append(s, i.Status) }; sort.Strings(s)
  if strings.Join(s, ",") != "critical,ok,watch" { t.Fatal(s) } }
func TestValidation(t *testing.T) { for _, bad := range [][]Item{{}, {{"x",1,0,1}}, {{"x",1,2,9}}} { if _, err := plan(bad); err == nil { t.Fatal("expected error") } } }
func TestMath(t *testing.T) { r, _ := plan([]Item{{"x",30,40,4}}); i := r.Items[0]
  if i.Utilization != 75 || i.Headroom != 10 || i.Score != 30 { t.Fatalf("bad math %+v", i) } }
func TestGrafico(t *testing.T) { if grafico() != grafico() || !strings.Contains(grafico(), "<svg") { t.Fatal("grafico") } }
func TestTrilingual(t *testing.T) {
  m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});`).FindStringSubmatch(pageHTML)
  if m == nil { t.Fatal("no I18N") }
  var d map[string]map[string]string; if json.Unmarshal([]byte(m[1]), &d) != nil { t.Fatal("bad I18N json") }
  keys := func(lang string) string { var k []string; for x := range d[lang] { k = append(k, x) }; sort.Strings(k); return strings.Join(k, ",") }
  if keys("en") != keys("pt") || keys("en") != keys("es") { t.Fatal("key mismatch") }
  if !strings.Contains(pageHTML, "localStorage") || !strings.Contains(pageHTML, `data-l="pt"`) || !strings.Contains(pageHTML, `data-l="es"`) { t.Fatal("selector") } }
func TestReadmes(t *testing.T) { for _, f := range []string{"README.md","README.pt-BR.md","README.es.md"} {
  b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
  for _, s := range []string{"README.pt-BR.md","README.es.md","demo.gif"} { if !strings.Contains(string(b), s) { t.Fatalf("%s missing %s", f, s) } } } }
func TestAPI(t *testing.T) {
  h := handler()
  rec := httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
  if !strings.Contains(rec.Body.String(), `"agente":"ara2040"`) || !strings.Contains(rec.Body.String(), `"porta":20400`) { t.Fatal(rec.Body.String()) }
  rec = httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil)); if rec.Code != 200 { t.Fatal(rec.Code) }
  rec = httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"items":[{"name":"x","demand":1,"capacity":2,"urgency":3}]}`)))
  if rec.Code != 200 { t.Fatal(rec.Code, rec.Body.String()) }
  rec = httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"items":[]}`)))
  if rec.Code != 400 { t.Fatal(rec.Code) }
  rec = httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
  if !strings.Contains(rec.Body.String(), "ARA 2040") { t.Fatal("home") } }
