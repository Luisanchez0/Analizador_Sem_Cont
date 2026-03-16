package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type Type string

const (
	Money      Type = "Money"
	Percentage Type = "Percentage"
	Bool       Type = "Bool"
	Invalid    Type = "Invalid"
)

type Literal struct {
	Value string
	Type  Type
}

type BinaryExpr struct {
	Left     Literal
	Operator string
	Right    Literal
}

func detectType(value string) Type {

	value = strings.TrimSpace(value)

	if value == "true" || value == "false" {
		return Bool
	}

	if strings.Contains(value, ".") {
		f, err := strconv.ParseFloat(value, 64)
		if err == nil && f < 1 {
			return Percentage
		}
	}

	if _, err := strconv.Atoi(value); err == nil {
		return Money
	}

	return Invalid
}

func checkExpression(expr string) (string, error) {

	tokens := strings.Fields(expr)

	if len(tokens) != 3 {
		return "", fmt.Errorf("la expresión debe tener formato: valor operador valor")
	}

	left := tokens[0]
	operator := strings.ToUpper(tokens[1])
	right := tokens[2]

	leftType := detectType(left)
	rightType := detectType(right)

	if leftType == Invalid || rightType == Invalid {
		return "", fmt.Errorf("tipo de dato no reconocido")
	}

	switch operator {

	case "+":
		if leftType == Money && rightType == Money {
			return "Resultado válido: Money", nil
		}

	case "-":
		if leftType == Money && rightType == Money {
			return "Resultado válido: Money", nil
		}

	case "*":
		if leftType == Money && rightType == Percentage {
			return "Resultado válido: Money", nil
		}

	case "AND", "OR":
		if leftType == Bool && rightType == Bool {
			return "Resultado válido: Bool", nil
		}
	}

	return "", fmt.Errorf("error semántico: no se puede aplicar '%s' entre %s y %s",
		operator,
		leftType,
		rightType)
}

const page = `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Analizador Semántico Contable</title>

<style>

body{
font-family:Arial;
background:#f4f4f4;
padding:40px;
}

.container{
background:white;
padding:30px;
max-width:600px;
margin:auto;
border-radius:10px;
box-shadow:0px 0px 10px rgba(0,0,0,0.2);
}

h1{
text-align:center;
}

input{
width:100%;
padding:10px;
font-size:16px;
}

button{
margin-top:15px;
padding:10px;
width:100%;
font-size:16px;
background:#2d89ef;
color:white;
border:none;
cursor:pointer;
}

.result{
margin-top:20px;
font-size:18px;
font-weight:bold;
}

</style>
</head>

<body>

<div class="container">

<h1>Comprobación de Tipos</h1>

<p>Ingresa una expresión contable</p>
<p>Ejemplos correctos:</p>
<ul>
<li><code>100 + 50</code></li>
<li><code>0.1 * 1000</code></li>
<li><code>true AND false</code></li>
</ul>
<p>Ejemplos incorrectos:</p>
<ul>
<li><code>100 AND true</code></li>
<li><code>0.5 + 200</code></li>
<li><code>true * false</code></li>
</ul>

<form method="POST">

<input name="expr" placeholder="Ejemplo: 100 + 50">

<button type="submit">Analizar</button>

</form>

{{if .Resultado}}

<div class="result">
{{.Resultado}}
</div>

{{end}}

</div>

</body>
</html>
`

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		tmpl := template.Must(template.New("page").Parse(page))

		data := struct {
			Resultado string
		}{}

		if r.Method == http.MethodPost {

			expr := r.FormValue("expr")

			result, err := checkExpression(expr)

			if err != nil {
				data.Resultado = "❌ " + err.Error()
			} else {
				data.Resultado = "✅ " + result
			}

		}

		tmpl.Execute(w, data)

	})

	fmt.Println("Servidor iniciado en http://localhost:8080")

	http.ListenAndServe(":8080", nil)

}
