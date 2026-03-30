package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

// HTML-шаблон для інтерфейсу
const tmplStr = `
<!DOCTYPE html>
<html>
<head>
    <title>Калькулятор палива</title>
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
        <h1>Калькулятор характеристик палива</h1>
        
        <h2>Завдання 1: Розрахунок складу твердого/рідкого палива</h2>
        <form method="POST" action="/task1">
            <div class="form-group"><label>H^P (%):</label><input type="text" name="hp" value="3.4"></div>
            <div class="form-group"><label>C (%):</label><input type="text" name="cp" value="70.6"></div>
            <div class="form-group"><label>S^P (%):</label><input type="text" name="sp" value="2.7"></div>
            <div class="form-group"><label>N^P (%):</label><input type="text" name="np" value="1.2"></div>
            <div class="form-group"><label>O^P (%):</label><input type="text" name="op" value="1.9"></div>
            <div class="form-group"><label>W^P (%):</label><input type="text" name="wp" value="5.0"></div>
            <div class="form-group"><label>A^P (%):</label><input type="text" name="ap" value="15.2"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task1Result}}
        <div class="result">
            <p><strong>Результати розрахунку (ч. 1):</strong></p>
            <pre>{{.Task1Result}}</pre>
        </div>
        {{end}}

        <hr>

        <h2>Завдання 2: Перерахунок мазуту на робочу масу</h2>
        <form method="POST" action="/task2">
            <div class="form-group"><label>C (%):</label><input type="text" name="cg" value="85.5"></div>
            <div class="form-group"><label>H^Г (%):</label><input type="text" name="hg" value="11.2"></div>
            <div class="form-group"><label>O^Г (%):</label><input type="text" name="og" value="0.8"></div>
            <div class="form-group"><label>S^Г (%):</label><input type="text" name="sg" value="2.5"></div>
            <div class="form-group"><label>Q_i^daf (МДж/кг):</label><input type="text" name="qdaf" value="40.4"></div>
            <div class="form-group"><label>W^P (%):</label><input type="text" name="wpt2" value="2.0"></div>
            <div class="form-group"><label>A^d (%):</label><input type="text" name="ad" value="0.15"></div>
            <div class="form-group"><label>V (мг/кг):</label><input type="text" name="v" value="333.3"></div>
            <button type="submit">Розрахувати</button>
        </form>
        {{if .Task2Result}}
        <div class="result">
            <p><strong>Результати розрахунку (ч. 2):</strong></p>
            <pre>{{.Task2Result}}</pre>
        </div>
        {{end}}
    </div>
</body>
</html>
`

type PageData struct {
	Task1Result string
	Task2Result string
}

// Допоміжна функція для парсингу float
func parse(s string) float64 {
	val, _ := strconv.ParseFloat(s, 64)
	return val
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{})
}

func task1Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	hp := parse(r.FormValue("hp"))
	cp := parse(r.FormValue("cp"))
	sp := parse(r.FormValue("sp"))
	np := parse(r.FormValue("np"))
	op := parse(r.FormValue("op"))
	wp := parse(r.FormValue("wp"))
	ap := parse(r.FormValue("ap"))

	// Коефіцієнти
	krs := 100 / (100 - wp)
	krg := 100 / (100 - wp - ap)

	// Суха маса
	hc, cc, sc, nc, oc, ac := hp*krs, cp*krs, sp*krs, np*krs, op*krs, ap*krs

	// Горюча маса
	hg, cg, sg, ng, og := hp*krg, cp*krg, sp*krg, np*krg, op*krg

	// Нижча теплота згоряння
	qrh_kj := 339*cp + 1030*hp - 108.8*(op-sp) - 25*wp
	qrh_mj := qrh_kj / 1000

	qsh_mj := (qrh_mj + 0.025*wp) * krs
	qgh_mj := (qrh_mj + 0.025*wp) * krg

	result := fmt.Sprintf(
		"Коефіцієнт переходу до сухої маси: %.4f\n"+
			"Коефіцієнт переходу до горючої маси: %.4f\n\n"+
			"Склад сухої маси (%%):\nH^C=%.2f, C^C=%.2f, S^C=%.2f, N^C=%.2f, O^C=%.2f, A^C=%.2f\n\n"+
			"Склад горючої маси (%%):\nH^Г=%.2f, C=%.2f, S^Г=%.2f, N^Г=%.2f, O^Г=%.2f\n\n"+
			"Нижча теплота згоряння:\nРобоча маса: %.4f МДж/кг\nСуха маса: %.4f МДж/кг\nГорюча маса: %.4f МДж/кг",
		krs, krg, hc, cc, sc, nc, oc, ac, hg, cg, sg, ng, og, qrh_mj, qsh_mj, qgh_mj)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task1Result: result})
}

func task2Handler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	cg := parse(r.FormValue("cg"))
	hg := parse(r.FormValue("hg"))
	og := parse(r.FormValue("og"))
	sg := parse(r.FormValue("sg"))
	qdaf := parse(r.FormValue("qdaf"))
	wp := parse(r.FormValue("wpt2"))
	ad := parse(r.FormValue("ad"))
	v := parse(r.FormValue("v"))

	factor := (100 - wp - ad) / 100
	factorAsh := (100 - wp) / 100

	// Робоча маса
	cp, hp, op_r, sp := cg*factor, hg*factor, og*factor, sg*factor
	ap := ad * factorAsh
	vp := v * factorAsh

	// Теплота згоряння на робочу масу
	qr := qdaf*factor - 0.025*wp

	result := fmt.Sprintf(
		"Склад робочої маси мазуту:\n"+
			"C=%.2f%%, H^P=%.2f%%, O^P=%.2f%%, S^P=%.2f%%, A^P=%.2f%%, V^P=%.2f мг/кг\n\n"+
			"Нижча теплота згоряння на робочу масу:\n%.2f МДж/кг",
		cp, hp, op_r, sp, ap, vp, qr)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Task2Result: result})
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/task1", task1Handler)
	http.HandleFunc("/task2", task2Handler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// go run main.go
