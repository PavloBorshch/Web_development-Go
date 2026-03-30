package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

const tmplStr = `
<!DOCTYPE html>
<html>
<head>
    <title>Калькулятор струмів КЗ та вибору кабелів</title>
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
        <h1>Електротехнічний веб-калькулятор</h1>

        <h2>Ч. 1. Вибір кабелів 10 кВ</h2>
        <form method="POST" action="/task1">
            <div class="form-group"><label>Струм КЗ, I_k (кА):</label><input type="text" name="ik" value="2.5"></div>
            <div class="form-group"><label>Час вимикання КЗ, t_ф (с):</label><input type="text" name="tf" value="2.5"></div>
            <div class="form-group"><label>Потужність ТП, S_m (кВ·А):</label><input type="text" name="sm" value="1300"></div>
            <div class="form-group"><label>Екон. густина струму, j_ек (А/мм²):</label><input type="text" name="jek" value="1.4"></div>
            <div class="form-group"><label>Термічний коеф., C_t:</label><input type="text" name="ct" value="92"></div>
            <div class="form-group"><label>Ном. напруга, U_nom (кВ):</label><input type="text" name="unom" value="10"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task1Result}}<div class="result"><pre>{{.Task1Result}}</pre></div>{{end}}

        <h2>Ч. 2. Струми КЗ на шинах 10 кВ ГПП</h2>
        <form method="POST" action="/task2">
            <div class="form-group"><label>Потужність КЗ, S_k (МВ·А):</label><input type="text" name="sk" value="200"></div>
            <div class="form-group"><label>Напруга точки КЗ, U_c.h (кВ):</label><input type="text" name="uch" value="10.5"></div>
            <div class="form-group"><label>Ном. потужність ТП, S_nom.t (МВ·А):</label><input type="text" name="snomt" value="6.3"></div>
            <div class="form-group"><label>Напруга КЗ трансформ., U_k (%):</label><input type="text" name="uk" value="10.5"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task2Result}}<div class="result"><pre>{{.Task2Result}}</pre></div>{{end}}

        <h2>Ч.3. Струми КЗ для ХПнЕМ</h2>
        <form method="POST" action="/task3">
            <div class="form-group"><label>Напруга висока, U_v.n (кВ):</label><input type="text" name="uvn" value="115"></div>
            <div class="form-group"><label>Напруга низька, U_n.n (кВ):</label><input type="text" name="unn" value="11"></div>
            <div class="form-group"><label>Ном. потужність ТП, S_nom.t (МВ·А):</label><input type="text" name="snomt3" value="6.3"></div>
            <div class="form-group"><label>Напруга КЗ трансформ., U_k.max (%):</label><input type="text" name="ukmax" value="11.1"></div>
            <div class="form-group"><label>Нормальний R_c.n / X_c.n (Ом):</label>
                <input type="text" name="rcn" value="10.65" style="width:45px;"> / <input type="text" name="xcn" value="24.02" style="width:45px;">
            </div>
            <div class="form-group"><label>Мінімальний R_c.min / X_c.min (Ом):</label>
                <input type="text" name="rcmin" value="34.88" style="width:45px;"> / <input type="text" name="xcmin" value="65.68" style="width:45px;">
            </div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task3Result}}<div class="result"><pre>{{.Task3Result}}</pre></div>{{end}}
    </div>
</body>
</html>
`

type PageData struct {
	Task1Result string
	Task2Result string
	Task3Result string
}

func parse(s string) float64 {
	val, _ := strconv.ParseFloat(s, 64)
	return val
}

func task1Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	ik := parse(r.FormValue("ik"))
	tf := parse(r.FormValue("tf"))
	sm := parse(r.FormValue("sm"))
	jek := parse(r.FormValue("jek"))
	ct := parse(r.FormValue("ct"))
	unom := parse(r.FormValue("unom"))

	im := (sm / 2) / (math.Sqrt(3) * unom)
	impa := 2 * im
	sek := im / jek
	smin := (ik * 1000 * math.Sqrt(tf)) / ct

	res := fmt.Sprintf("Розрахунковий струм (норм. режим): %.1f А\n"+
		"Розрахунковий струм (післяавар. режим): %.1f А\n"+
		"Економічний переріз (s_ек): %.1f мм²\n"+
		"Мінімальний переріз за термічною стійкістю (s_min): %.1f мм²", im, impa, sek, smin)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task1Result: res})
}

func task2Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	sk := parse(r.FormValue("sk"))
	uch := parse(r.FormValue("uch"))
	snomt := parse(r.FormValue("snomt"))
	uk := parse(r.FormValue("uk"))

	xc := (uch * uch) / sk
	xt := (uk / 100) * (uch * uch) / snomt
	xsum := xc + xt
	ip0 := uch / (math.Sqrt(3) * xsum)

	res := fmt.Sprintf("Опір системи (X_c): %.2f Ом\n"+
		"Опір трансформатора (X_T): %.2f Ом\n"+
		"Сумарний опір (X_Σ): %.2f Ом\n"+
		"Початкове діюче значення струму трифазного КЗ (I_П0): %.2f кА", xc, xt, xsum, ip0)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task2Result: res})
}

func task3Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	uvn := parse(r.FormValue("uvn"))
	unn := parse(r.FormValue("unn"))
	snomt := parse(r.FormValue("snomt3"))
	ukmax := parse(r.FormValue("ukmax"))

	rcn := parse(r.FormValue("rcn"))
	xcn := parse(r.FormValue("xcn"))
	rcmin := parse(r.FormValue("rcmin"))
	xcmin := parse(r.FormValue("xcmin"))

	xt := (ukmax * uvn * uvn) / (100 * snomt)

	// Шини 110 кВ (Нормальний)
	rshN := rcn
	xshN := xcn + xt
	zshN := math.Sqrt(rshN*rshN + xshN*xshN)
	i3N_110 := (uvn * 1000) / (math.Sqrt(3) * zshN)
	i2N_110 := i3N_110 * (math.Sqrt(3) / 2)

	// Шини 110 кВ (Мінімальний)
	rshMin := rcmin
	xshMin := xcmin + xt
	zshMin := math.Sqrt(rshMin*rshMin + xshMin*xshMin)
	i3Min_110 := (uvn * 1000) / (math.Sqrt(3) * zshMin)
	i2Min_110 := i3Min_110 * (math.Sqrt(3) / 2)

	// Шини 10 кВ
	kpr := (unn * unn) / (uvn * uvn)

	rshN10 := rshN * kpr
	xshN10 := xshN * kpr
	zshN10 := math.Sqrt(rshN10*rshN10 + xshN10*xshN10)
	i3N_10 := (unn * 1000) / (math.Sqrt(3) * zshN10)
	i2N_10 := i3N_10 * (math.Sqrt(3) / 2)

	rshMin10 := rshMin * kpr
	xshMin10 := xshMin * kpr
	zshMin10 := math.Sqrt(rshMin10*rshMin10 + xshMin10*xshMin10)
	i3Min_10 := (unn * 1000) / (math.Sqrt(3) * zshMin10)
	i2Min_10 := i3Min_10 * (math.Sqrt(3) / 2)

	res := fmt.Sprintf(
		"Опір трансформатора X_T: %.0f Ом\n\n"+
			"На шинах 110 кВ\n"+
			"Нормальний режим: I(3) = %.0f А, I(2) = %.0f А\n"+
			"Мінімальний режим: I(3) = %.0f А, I(2) = %.0f А\n\n"+
			"На шинах 10 кВ (Коеф. приведення: %.3f)\n"+
			"Нормальний режим: I(3) = %.0f А, I(2) = %.0f А\n"+
			"Мінімальний режим: I(3) = %.0f А, I(2) = %.0f А",
		xt, i3N_110, i2N_110, i3Min_110, i2Min_110, kpr, i3N_10, i2N_10, i3Min_10, i2Min_10)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task3Result: res})
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{})
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/task1", task1Handler)
	http.HandleFunc("/task2", task2Handler)
	http.HandleFunc("/task3", task3Handler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
