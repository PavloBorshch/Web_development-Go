package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
)

// HTML-шаблон
const tmplStr = `
<!DOCTYPE html>
<html>
<head>
    <title>Калькулятор СЕС</title>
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
        <h1>Калькулятор прибутку СЕС</h1>
        <form method="POST" action="/calculate">
            <div class="form-group"><label>Середньодобова потужність, P_c (МВт):</label><input type="text" name="pc" value="5"></div>
            <div class="form-group"><label>Початкове відхилення, σ1 (МВт):</label><input type="text" name="sig1" value="1"></div>
            <div class="form-group"><label>Покращене відхилення, σ2 (МВт):</label><input type="text" name="sig2" value="0.25"></div>
            <div class="form-group"><label>Вартість електроенергії, B (грн/кВт·год):</label><input type="text" name="price" value="7"></div>
            <div class="form-group"><label>Допустима похибка прогнозу (%) :</label><input type="text" name="err" value="5"></div>
            <button type="submit">Розрахувати прибуток</button>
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

func normalCDF(x, mu, sigma float64) float64 {
	return 0.5 * (1 + math.Erf((x-mu)/(sigma*math.Sqrt2)))
}

func calcHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		tmpl := template.Must(template.New("index").Parse(tmplStr))
		tmpl.Execute(w, PageData{})
		return
	}

	r.ParseForm()
	pc := parse(r.FormValue("pc"))
	sig1 := parse(r.FormValue("sig1"))
	sig2 := parse(r.FormValue("sig2"))
	price := parse(r.FormValue("price")) // 7 грн/кВт*год = 7 тис. грн/МВт*год
	errPercent := parse(r.FormValue("err"))

	// Обчислення діапазону без небалансів
	delta := pc * (errPercent / 100)
	lowerBound := pc - delta
	upperBound := pc + delta

	// Частка енергії без небалансів
	dW1 := math.Round((normalCDF(upperBound, pc, sig1)-normalCDF(lowerBound, pc, sig1))*100) / 100
	dW2 := math.Round((normalCDF(upperBound, pc, sig2)-normalCDF(lowerBound, pc, sig2))*100) / 100

	// Розрахунки до вдосконалення
	W1 := pc * 24 * dW1
	P1 := W1 * price
	W2 := pc * 24 * (1 - dW1)
	Sh1 := W2 * price
	Profit1 := P1 - Sh1

	// Розрахунки після вдосконалення
	W3 := pc * 24 * dW2
	P2 := W3 * price
	W4 := pc * 24 * (1 - dW2)
	Sh2 := W4 * price
	Profit2 := P2 - Sh2

	result := fmt.Sprintf(
		"До вдосконалення (σ1 = %.2f):\n"+
			"Частка енергії без небалансів: %.0f%%\n"+
			"Прибуток: %.1f тис. грн.\n"+
			"Штраф: %.1f тис. грн.\n"+
			"Чистий результат: %.1f тис. грн.\n\n"+
			"Після вдосконалення (σ2 = %.2f):\n"+
			"Частка енергії без небалансів: %.0f%%\n"+
			"Прибуток: %.1f тис. грн.\n"+
			"Штраф: %.1f тис. грн.\n"+
			"Чистий результат: %.1f тис. грн.",
		sig1, dW1*100, P1, Sh1, Profit1, sig2, dW2*100, P2, Sh2, Profit2)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Result: result})
}

func main() {
	http.HandleFunc("/", calcHandler)
	http.HandleFunc("/calculate", calcHandler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
