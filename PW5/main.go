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
    <title>Надійність ЕПС та Збитки</title>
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
        <h1>Калькулятор надійності та збитків ЕПС</h1>

        <h2>Ч. 1. Надійність систем електропередачі</h2>
        <form method="POST" action="/task1">
            <div class="form-group"><label>Вимикач 110 кВ (ω / t_в):</label><input type="text" name="w_v110" value="0.01"> / <input type="text" name="tv_v110" value="30"></div>
            <div class="form-group"><label>ПЛ-110 кВ (ω на 1 км / довжина / t_в):</label><input type="text" name="w_pl110" value="0.007" style="width:60px;"> / <input type="text" name="len_pl" value="10" style="width:40px;"> / <input type="text" name="tv_pl110" value="10" style="width:40px;"></div>
            <div class="form-group"><label>Трансформатор 110/10 (ω / t_в):</label><input type="text" name="w_t" value="0.015"> / <input type="text" name="tv_t" value="100"></div>
            <div class="form-group"><label>Ввідний вимикач 10 кВ (ω / t_в):</label><input type="text" name="w_v10" value="0.02"> / <input type="text" name="tv_v10" value="15"></div>
            <div class="form-group"><label>Приєднання 10 кВ (ω / t_в / кількість):</label><input type="text" name="w_pr" value="0.03" style="width:60px;"> / <input type="text" name="tv_pr" value="2" style="width:40px;"> / <input type="text" name="n_pr" value="6" style="width:40px;"></div>
            <div class="form-group"><label>Макс. плановий простій t_п.max (год):</label><input type="text" name="kp_max" value="43"></div>
            <div class="form-group"><label>Секційний вимикач 10 кВ (ω):</label><input type="text" name="w_sv" value="0.02"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task1Result}}<div class="result">{{.Task1Result}}</div>{{end}}

        <h2>Ч. 2. Розрахунок збитків</h2>
        <form method="POST" action="/task2">
            <div class="form-group"><label>Питомі збитки аварійні З_пер.а (грн/кВт·год):</label><input type="text" name="z_a" value="23.6"></div>
            <div class="form-group"><label>Питомі збитки планові З_пер.п (грн/кВт·год):</label><input type="text" name="z_p" value="17.6"></div>
            <div class="form-group"><label>Частота відмов ТП, ω (рік⁻¹):</label><input type="text" name="w_tp" value="0.01"></div>
            <div class="form-group"><label>Середній час відновлення t_в (років):</label><input type="text" name="tv_tp" value="0.045"></div>
            <div class="form-group"><label>Коеф. планового простою k_п:</label><input type="text" name="kp_tp" value="0.004"></div>
            <div class="form-group"><label>Потужність P_м (кВт):</label><input type="text" name="pm" value="5120"></div>
            <div class="form-group"><label>Час використання T_м (год):</label><input type="text" name="tm" value="6451"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task2Result}}<div class="result">{{.Task2Result}}</div>{{end}}
    </div>
</body>
</html>
`

type PageData struct {
	Task1Result string
	Task2Result string
}

func parse(s string) float64 {
	val, _ := strconv.ParseFloat(s, 64)
	return val
}

func task1Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	w_v110 := parse(r.FormValue("w_v110"))
	tv_v110 := parse(r.FormValue("tv_v110"))
	w_pl110 := parse(r.FormValue("w_pl110"))
	len_pl := parse(r.FormValue("len_pl"))
	tv_pl110 := parse(r.FormValue("tv_pl110"))
	w_t := parse(r.FormValue("w_t"))
	tv_t := parse(r.FormValue("tv_t"))
	w_v10 := parse(r.FormValue("w_v10"))
	tv_v10 := parse(r.FormValue("tv_v10"))
	w_pr := parse(r.FormValue("w_pr"))
	tv_pr := parse(r.FormValue("tv_pr"))
	n_pr := parse(r.FormValue("n_pr"))
	kp_max := parse(r.FormValue("kp_max"))
	w_sv := parse(r.FormValue("w_sv"))

	// Одноколова система
	w_oc := w_v110 + (w_pl110 * len_pl) + w_t + w_v10 + (w_pr * n_pr)
	tv_oc := (w_v110*tv_v110 + (w_pl110*len_pl)*tv_pl110 + w_t*tv_t + w_v10*tv_v10 + (w_pr*n_pr)*tv_pr) / w_oc
	ka_oc := (w_oc * tv_oc) / 8760
	kp_oc := 1.2 * kp_max / 8760

	// Двоколова система
	w_dk := 2 * w_oc * (ka_oc + kp_oc)
	w_ds := w_dk + w_sv

	res := fmt.Sprintf(
		"Одноколова система\n"+
			"Частота відмов (ω_ос): %.3f рік⁻¹\n"+
			"Тривалість відновлення (t_в.ос): %.2f год\n"+
			"Коефіцієнт аварійного простою (k_a.ос): %.2e\n"+
			"Коефіцієнт планового простою (k_п.ос): %.2e\n\n"+
			"Двоколова система\n"+
			"Частота відмов двох кіл (ω_дк): %.2e рік⁻¹\n"+
			"Частота відмов з секційним вимикачем (ω_дс): %.4f рік⁻¹\n\n",
		w_oc, tv_oc, ka_oc, kp_oc, w_dk, w_ds)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task1Result: res})
}

func task2Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	za := parse(r.FormValue("z_a"))
	zp := parse(r.FormValue("z_p"))
	w_tp := parse(r.FormValue("w_tp"))
	tv_tp := parse(r.FormValue("tv_tp"))
	kp_tp := parse(r.FormValue("kp_tp"))
	pm := parse(r.FormValue("pm"))
	tm := parse(r.FormValue("tm"))

	mW_a := w_tp * tv_tp * pm * tm
	mW_p := kp_tp * pm * tm
	mZ := za*mW_a + zp*mW_p

	res := fmt.Sprintf(
		"Мат. сподівання аварійного недовідпуску: %.2f кВт·год\n"+
			"Мат. сподівання планового недовідпуску: %.2f кВт·год\n\n"+
			"Математичне сподівання загальних збитків: %.2f грн\n",
		mW_a, mW_p, mZ)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task2Result: res})
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{})
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/task1", task1Handler)
	http.HandleFunc("/task2", task2Handler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
