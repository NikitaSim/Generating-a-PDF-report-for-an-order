package service

import (
	"html/template"
)

const tmp = `Заказ №{{.ID}}
Клиент: {{.Customer}}
Дата: {{.Date}}

+----------------+------------+---------+----------+
| Товар          | Кол-во     | Цена    | Сумма    |
+----------------+------------+---------+----------+
{{- range .Items}}
| {{printf "%-15s" .Name}} | {{printf "%-10d" .Quantity}} | {{printf "%-7.2f" .Price}} | {{printf "%-8.2f" (mul .Price (float64 .Quantity))}} |
{{- end}}
+----------------+------------+---------+----------+`

func HtmlRender() *template.Template {
	funcMap := template.FuncMap{
		"mul": func(price float64, qty int) float64 { return price * float64(qty) },
	}

	t := template.New("order_report.html").Funcs(funcMap)
	t = template.Must(t.ParseFiles("../order_report.html"))
	return t
	//t.Execute(os.Stdout, order)
}
