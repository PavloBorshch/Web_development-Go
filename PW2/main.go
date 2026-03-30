package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

const tmplStr = `
<!DOCTYPE html>
<html>
<head>
    <title>Екологічний калькулятор викидів</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background-color: #f0f8ff;}
        .container { max-width: 800px; margin: auto; background: white; padding: 20px; border-radius: 8px; box-shadow: 0 0 10px rgba(0,0,0,0.1); }
        h1, h2 { color: #333; }
        .form-group { margin-bottom: 10px; }
        label { display: inline-block; width: 350px; }
        input[type="text"] { width: 100px; padding: 5px; }
        button { padding: 10px 15px; background: #ff8c00; color: white; border: none; border-radius: 4px; cursor: pointer; font-weight: bold; }
        button:hover { background: #e67e00; }
        .result { margin-top: 20px; padding: 15px; background: #fff3e0; border-radius: 4px; border-left: 5px solid #ff8c00; white-space: pre-wrap; font-family: monospace;}
    </style>
</head>
<body>
    <div class="container">
        <h1>Калькулятор викидів твердих частинок</h1>
        <form method="POST" action="/calculate">
            <h2>Вугілля</h2>
            <div class="form-group"><label>Витрата вугілля, B (т):</label><input type="text" name="b_coal" value="672419.96"></div>
            <div class="form-group"><label>Нижча теплота згоряння, Q^r_i (МДж/кг):</label><input type="text" name="q_coal" value="20.47"></div>
            <div class="form-group"><label>Зольність, A^r (%):</label><input type="text" name="a_coal" value="25.20"></div>
            <div class="form-group"><label>Частка леткої золи, a_вин:</label><input type="text" name="avin_coal" value="0.80"></div>
            <div class="form-group"><label>Горючі речовини в золі, Г_вин (%):</label><input type="text" name="gvin_coal" value="1.5"></div>
            <div class="form-group"><label>Ефективність золовловлення, n_зу:</label><input type="text" name="n_zu_coal" value="0.985"></div>

            <h2>Мазут</h2>
            <div class="form-group"><label>Витрата мазуту, B (т):</label><input type="text" name="b_mazut" value="111633.33"></div>
            <div class="form-group"><label>Нижча теплота згоряння, Q^r_i (МДж/кг):</label><input type="text" name="q_mazut" value="39.48"></div>
            <div class="form-group"><label>Зольність, A^r (%):</label><input type="text" name="a_mazut" value="0.15"></div>
            <div class="form-group"><label>Частка леткої золи, a_вин:</label><input type="text" name="avin_mazut" value="1.0"></div>
            <div class="form-group"><label>Ефективність золовловлення, n_зу:</label><input type="text" name="n_zu_mazut" value="0.985"></div>

            <h2>Природний газ</h2>
            <div class="form-group"><label>Витрата газу, B (м^3):</label><input type="text" name="b_gas" value="128674.68"></div>
            
            <button type="submit">Розрахувати викиди</button>
        </form>
        {{if .Result}}
        <div class="result">
            <pre>{{.Result}}</pre>
        </div>
        {{end}}
    </div>
</body>
</html>
`

type PageData struct {
	Result string
}

func parse(s string) float64 {
	val, _ := strconv.ParseFloat(s, 64)
	return val
}

func calcHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		tmpl := template.Must(template.New("index").Parse(tmplStr))
		tmpl.Execute(w, PageData{})
		return
	}

	r.ParseForm()
	// Вугілля
	bCoal := parse(r.FormValue("b_coal"))
	qCoal := parse(r.FormValue("q_coal"))
	aCoal := parse(r.FormValue("a_coal"))
	avinCoal := parse(r.FormValue("avin_coal"))
	gvinCoal := parse(r.FormValue("gvin_coal"))
	nZuCoal := parse(r.FormValue("n_zu_coal"))

	// Мазут
	bMazut := parse(r.FormValue("b_mazut"))
	qMazut := parse(r.FormValue("q_mazut"))
	aMazut := parse(r.FormValue("a_mazut"))
	avinMazut := parse(r.FormValue("avin_mazut"))
	nZuMazut := parse(r.FormValue("n_zu_mazut"))

	// Газ
	_ = parse(r.FormValue("b_gas")) // для газу викиди твердих = 0

	// Розрахунок для вугілля
	kCoal := (1e6 / qCoal) * avinCoal * (aCoal / (100 - gvinCoal)) * (1 - nZuCoal)
	eCoal := 1e-6 * kCoal * bCoal * qCoal

	// Розрахунок для мазуту (Г_вин = 0)
	kMazut := (1e6 / qMazut) * avinMazut * (aMazut / 100) * (1 - nZuMazut)
	eMazut := 1e-6 * kMazut * bMazut * qMazut

	result := fmt.Sprintf(
		"Результати розрахунку:\n\n"+
			"1. Вугілля:\n   - Показник емісії (k_тв): %.2f г/ГДж\n   - Валовий викид (E_тв): %.2f т\n\n"+
			"2. Мазут:\n   - Показник емісії (k_тв): %.2f г/ГДж\n   - Валовий викид (E_тв): %.2f т\n\n"+
			"3. Природний газ:\n   - Показник емісії (k_тв): 0.00 г/ГДж\n   - Валовий викид (E_тв): 0.00 т",
		kCoal, eCoal, kMazut, eMazut)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Result: result})
}

func main() {
	http.HandleFunc("/", calcHandler)
	http.HandleFunc("/calculate", calcHandler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// go run main.go
