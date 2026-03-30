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
    <title>Розрахунок навантажень цеху</title>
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
        table { width: 100%; border-collapse: collapse; margin-bottom: 20px; font-size: 14px; }
        th, td { border: 1px solid #dee2e6; padding: 8px; text-align: center; }
        th { background-color: #e9ecef; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Калькулятор (Метод упорядкованих діаграм)</h1>
        <form method="POST" action="/calculate">
            <h2>Дані для ШР1</h2>
            <table>
                <tr><th>ЕП</th><th>n</th><th>P_H (кВт)</th><th>K_B</th><th>tg φ</th></tr>
                <tr><td>Шліфувальний верстат</td><td><input type="text" name="n1" value="4"></td><td><input type="text" name="p1" value="23"></td><td><input type="text" name="k1" value="0.15"></td><td><input type="text" name="tg1" value="1.33"></td></tr>
                <tr><td>Свердлильний верстат</td><td><input type="text" name="n2" value="2"></td><td><input type="text" name="p2" value="14"></td><td><input type="text" name="k2" value="0.12"></td><td><input type="text" name="tg2" value="1"></td></tr>
                <tr><td>Фуговальний верстат</td><td><input type="text" name="n3" value="4"></td><td><input type="text" name="p3" value="42"></td><td><input type="text" name="k3" value="0.15"></td><td><input type="text" name="tg3" value="1.33"></td></tr>
                <tr><td>Циркулярна пила</td><td><input type="text" name="n4" value="1"></td><td><input type="text" name="p4" value="36"></td><td><input type="text" name="k4" value="0.3"></td><td><input type="text" name="tg4" value="1.58"></td></tr>
                <tr><td>Прес</td><td><input type="text" name="n5" value="1"></td><td><input type="text" name="p5" value="20"></td><td><input type="text" name="k5" value="0.5"></td><td><input type="text" name="tg5" value="0.75"></td></tr>
                <tr><td>Полірувальний верстат</td><td><input type="text" name="n6" value="1"></td><td><input type="text" name="p6" value="40"></td><td><input type="text" name="k6" value="0.24"></td><td><input type="text" name="tg6" value="1"></td></tr>
                <tr><td>Фрезерний верстат</td><td><input type="text" name="n7" value="2"></td><td><input type="text" name="p7" value="32"></td><td><input type="text" name="k7" value="0.2"></td><td><input type="text" name="tg7" value="1"></td></tr>
                <tr><td>Вентилятор</td><td><input type="text" name="n8" value="1"></td><td><input type="text" name="p8" value="20"></td><td><input type="text" name="k8" value="0.65"></td><td><input type="text" name="tg8" value="0.75"></td></tr>
            </table>

            <h2>Крупні ЕП (живлення від ТП)</h2>
            <table>
                <tr><th>ЕП</th><th>n</th><th>P_H (кВт)</th><th>K_B</th><th>tg φ</th></tr>
                <tr><td>Зварювальний трансф.</td><td><input type="text" name="nb1" value="2"></td><td><input type="text" name="pb1" value="100"></td><td><input type="text" name="kb1" value="0.2"></td><td><input type="text" name="tgb1" value="3"></td></tr>
                <tr><td>Сушильна шафа</td><td><input type="text" name="nb2" value="2"></td><td><input type="text" name="pb2" value="120"></td><td><input type="text" name="kb2" value="0.8"></td><td><input type="text" name="tgb2" value="0"></td></tr>
            </table>
            
            <div style="text-align: right; margin-bottom: 10px;">
                Коефіцієнт K_p для ШР: <input type="text" name="kp_shr" value="1.25"> | 
                Коефіцієнт K_p для цеху: <input type="text" name="kp_shop" value="0.75">
            </div>

            <button type="submit">Розрахувати навантаження</button>
        </form>
        {{if .Result}}<div class="result">{{.Result}}</div>{{end}}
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

	// Змінні для ШР1
	var sumP, sumPK, sumPKtg, sumP2 float64
	for i := 1; i <= 8; i++ {
		idx := strconv.Itoa(i)
		n := parse(r.FormValue("n" + idx))
		p := parse(r.FormValue("p" + idx))
		k := parse(r.FormValue("k" + idx))
		tg := parse(r.FormValue("tg" + idx))

		sumP += n * p
		sumPK += n * p * k
		sumPKtg += n * p * k * tg
		sumP2 += n * p * p
	}

	// Обчислення ШР1
	kv_shr := sumPK / sumP
	ne_shr := (sumP * sumP) / sumP2
	kp_shr := parse(r.FormValue("kp_shr"))

	p_calc_shr := kp_shr * sumPK
	q_calc_shr := 1.0 * sumPKtg // для ne > 10
	s_calc_shr := math.Sqrt(p_calc_shr*p_calc_shr + q_calc_shr*q_calc_shr)
	i_calc_shr := p_calc_shr / 0.38 // Формула з методички

	// Змінні для крупних ЕП
	var sumP_b, sumPK_b, sumPKtg_b, sumP2_b float64
	for i := 1; i <= 2; i++ {
		idx := strconv.Itoa(i)
		n := parse(r.FormValue("nb" + idx))
		p := parse(r.FormValue("pb" + idx))
		k := parse(r.FormValue("kb" + idx))
		tg := parse(r.FormValue("tgb" + idx))

		sumP_b += n * p
		sumPK_b += n * p * k
		sumPKtg_b += n * p * k * tg
		sumP2_b += n * p * p
	}

	// Всього по цеху
	totalP := 3*sumP + sumP_b
	totalPK := 3*sumPK + sumPK_b
	totalPKtg := 3*sumPKtg + sumPKtg_b
	totalP2 := 3*sumP2 + sumP2_b

	kv_shop := totalPK / totalP
	ne_shop := (totalP * totalP) / totalP2
	kp_shop := parse(r.FormValue("kp_shop"))

	p_calc_shop := kp_shop * totalPK
	q_calc_shop := kp_shop * totalPKtg
	s_calc_shop := math.Sqrt(p_calc_shop*p_calc_shop + q_calc_shop*q_calc_shop)
	i_calc_shop := p_calc_shop / 0.38

	res := fmt.Sprintf(
		"Результати розрахунку:\n\n"+
			"Для одного шинопроводу (ШР1 = ШР2 = ШР3)\n"+
			"Сумарна номінальна потужність: %.2f кВт\n"+
			"Груповий коефіцієнт використання (K_в): %.4f\n"+
			"Ефективна кількість ЕП (n_e): %.0f\n"+
			"Розрахунковий коефіцієнт (K_p): %.2f\n"+
			"Розрахункова активна потужність (P_p): %.2f кВт\n"+
			"Розрахункова реактивна потужність (Q_p): %.2f квар\n"+
			"Повна потужність (S_p): %.2f кВ·А\n"+
			"Розрахунковий груповий струм (I_p): %.2f А\n\n"+
			"Всього по цеху (ТП)\n"+
			"Сумарна номінальна потужність: %.2f кВт\n"+
			"Коефіцієнт використання цеху в цілому: %.4f\n"+
			"Ефективна кількість ЕП цеху: %.0f\n"+
			"Розрахунковий коефіцієнт цеху (K_p): %.2f\n"+
			"Розрахункова активна потужність (P_p): %.2f кВт\n"+
			"Розрахункова реактивна потужність (Q_p): %.2f квар\n"+
			"Повна потужність (S_p): %.2f кВ·А\n"+
			"Розрахунковий груповий струм (I_p): %.2f А",
		sumP, kv_shr, ne_shr, kp_shr, p_calc_shr, q_calc_shr, s_calc_shr, i_calc_shr,
		totalP, kv_shop, ne_shop, kp_shop, p_calc_shop, q_calc_shop, s_calc_shop, i_calc_shop)

	tmpl := template.Must(template.New("index").Parse(tmplStr))
	tmpl.Execute(w, PageData{Result: res})
}

func main() {
	http.HandleFunc("/", calcHandler)
	http.HandleFunc("/calculate", calcHandler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
