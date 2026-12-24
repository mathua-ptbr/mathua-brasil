package algebra

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// algBridgeGen serves the Algebra I and Algebra II concepts added in the
// 2026 content expansion. Each knowledge point gets its own numeric shape so
// the question matches the section of the lesson the learner is reading.
type algBridgeGen struct{ kind string }

func algOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func ordinal(n int) string {
	if n%100 >= 11 && n%100 <= 13 {
		return fmt.Sprintf("%dº", n)
	}
	switch n % 10 {
	case 1:
		return fmt.Sprintf("%dº", n)
	case 2:
		return fmt.Sprintf("%dº", n)
	case 3:
		return fmt.Sprintf("%dº", n)
	default:
		return fmt.Sprintf("%dº", n)
	}
}

func algProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func (g *algBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := algOrdinal(ctx)
	switch g.kind {
	case "rate_of_change":
		switch o {
		case 1:
			m := 2 + rand.Intn(8)
			a := rand.Intn(7) - 3
			b := a + 1 + rand.Intn(5)
			ans := m * (b - a)
			return algProb(o, fmt.Sprintf("Para f(x) = %dx, qual é a variação da saída f(b) - f(a) no intervalo de x = %d a x = %d? (digite um número)", m, a, b), strconv.Itoa(ans), fmt.Sprintf("As saídas são %d e %d, então a variação é %d.", m*a, m*b, ans))
		case 2:
			m := 2 + rand.Intn(8)
			c := rand.Intn(9) - 4
			a := rand.Intn(7) - 3
			b := a + 1 + rand.Intn(5)
			return algProb(o, fmt.Sprintf("Encontre a taxa de variação média de f(x) = %dx + %d no intervalo de x = %d a x = %d. (digite um número)", m, c, a, b), strconv.Itoa(m), fmt.Sprintf("Uma função afim tem a mesma taxa média em todo intervalo, ou seja, seu coeficiente angular %d.", m))
		default:
			pairs := [][2]int{{120, 3}, {150, 5}, {240, 4}, {180, 6}, {200, 8}, {300, 5}, {90, 2}}
			p := pairs[rand.Intn(len(pairs))]
			return algProb(o, fmt.Sprintf("Um carro percorre %d quilômetros em %d horas. Qual é sua velocidade média em quilômetros por hora? (digite um número)", p[0], p[1]), strconv.Itoa(p[0]/p[1]), fmt.Sprintf("A distância dividida pelo tempo é %d / %d = %d quilômetros por hora.", p[0], p[1], p[0]/p[1]))
		}
	case "poly_graph_zeros":
		switch o {
		case 1:
			r1 := rand.Intn(9) - 4
			r2 := r1 + 1 + rand.Intn(4)
			r3 := r2 + 1 + rand.Intn(4)
			return algProb(o, fmt.Sprintf("Um polinômio tem zeros em x = %d, x = %d e x = %d. Qual é o maior zero? (digite um número)", r1, r2, r3), strconv.Itoa(r3), fmt.Sprintf("O maior dos três zeros é %d.", r3))
		case 2:
			r := rand.Intn(9) - 4
			k := 1 + rand.Intn(4)
			cross := 0
			if k%2 == 1 {
				cross = 1
			}
			note := "par, então o gráfico toca o eixo e volta"
			if k%2 == 1 {
				note = "ímpar, então o gráfico cruza o eixo"
			}
			return algProb(o, fmt.Sprintf("Um polinômio tem o fator (x - %d)^%d. Em x = %d, digite 1 se o gráfico cruza o eixo e 0 se ele toca e volta. (digite um número)", r, k, r), strconv.Itoa(cross), fmt.Sprintf("O expoente %d é %s.", k, note))
		default:
			r1 := rand.Intn(7) - 3
			r2 := r1 + 1 + rand.Intn(4)
			m1 := 1 + rand.Intn(3)
			m2 := 1 + rand.Intn(3)
			deg := m1 + m2
			return algProb(o, fmt.Sprintf("Um polinômio é escrito como (x - %d)^%d (x - %d)^%d. Qual é o seu grau? (digite um número)", r1, m1, r2, m2), strconv.Itoa(deg), fmt.Sprintf("Some os expoentes: %d + %d = %d.", m1, m2, deg))
		}
	case "quadratic_form":
		switch o {
		case 1:
			a := 2 + rand.Intn(4)
			b := rand.Intn(9) - 4
			c := rand.Intn(9) - 4
			k := rand.Intn(9) - 4
			if k == c {
				k++
			}
			return algProb(o, fmt.Sprintf("Escreva %dx^2 + %dx = %d na forma geral. Qual é o termo constante c? (digite um número)", a, b, k), strconv.Itoa(-k), fmt.Sprintf("Subtraia %d de ambos os lados, então c = %d.", k, -k))
		case 2:
			a := 1 + rand.Intn(4)
			b := rand.Intn(11) - 5
			c := rand.Intn(7) - 3
			ans := b*b - 4*a*c
			return algProb(o, fmt.Sprintf("Para %dx^2 + %dx + %d = 0, qual é o discriminante b^2 - 4ac? (digite um número)", a, b, c), strconv.Itoa(ans), fmt.Sprintf("Substitua: (%d)^2 - 4(%d)(%d) = %d.", b, a, c, ans))
		default:
			a := 1 + rand.Intn(4)
			b := rand.Intn(11) - 5
			c := rand.Intn(7) - 3
			d := b*b - 4*a*c
			n := 2
			if d == 0 {
				n = 1
			} else if d < 0 {
				n = 0
			}
			return algProb(o, fmt.Sprintf("Quantas soluções reais distintas tem a equação %dx^2 + %dx + %d = 0? (digite um número)", a, b, c), strconv.Itoa(n), fmt.Sprintf("O discriminante é %d, então há %d soluções reais distintas.", d, n))
		}
	case "linear_programming":
		switch o {
		case 1:
			s := 6 + rand.Intn(10)
			d := rand.Intn(4) - 2
			if (s+d)%2 != 0 {
				d++
			}
			x := (s + d) / 2
			return algProb(o, fmt.Sprintf("Duas retas de fronteira são x + y = %d e x - y = %d. Qual é a coordenada x do ponto de interseção entre elas? (digite um número)", s, d), strconv.Itoa(x), fmt.Sprintf("Some as equações: 2x = %d, logo x = %d.", s+d, x))
		case 2:
			x := 1 + rand.Intn(6)
			y := 1 + rand.Intn(6)
			a := 2 + rand.Intn(5)
			b := 2 + rand.Intn(5)
			ans := a*x + b*y
			return algProb(o, fmt.Sprintf("Uma região viável tem um vértice em (%d, %d). Qual é o valor de P = %dx + %dy nesse ponto? (digite um número)", x, y, a, b), strconv.Itoa(ans), fmt.Sprintf("Substitua: %d(%d) + %d(%d) = %d.", a, x, b, y, ans))
		default:
			n := 4 + rand.Intn(8)
			a := 2 + rand.Intn(5)
			b := 2 + rand.Intn(5)
			best := a
			if b > a {
				best = b
			}
			ans := best * n
			return algProb(o, fmt.Sprintf("Maximize P = %dx + %dy sujeito a x >= 0, y >= 0 e x + y <= %d. Qual é o valor máximo? (digite um número)", a, b, n), strconv.Itoa(ans), fmt.Sprintf("O máximo é atingido no vértice sobre o eixo com o maior coeficiente, resultando em %d x %d = %d.", best, n, ans))
		}
	case "natural_base":
		switch o {
		case 1:
			k := 1 + rand.Intn(9)
			return algProb(o, fmt.Sprintf("Quanto é ln(e^%d)? (digite um número)", k), strconv.Itoa(k), fmt.Sprintf("O logaritmo natural desfaz a exponencial natural, então ln(e^%d) = %d.", k, k))
		case 2:
			k := 2 + rand.Intn(3)
			m := k * (2 + rand.Intn(4))
			x := m / k
			return algProb(o, fmt.Sprintf("Resolva e^(%dx) = e^%d para x. (digite um número)", k, m), strconv.Itoa(x), fmt.Sprintf("Bases iguais dão expoentes iguais: %dx = %d, logo x = %d.", k, m, x))
		default:
			k := 2 + rand.Intn(8)
			return algProb(o, fmt.Sprintf("Quanto é e^(ln %d)? (digite um número)", k), strconv.Itoa(k), fmt.Sprintf("A exponencial natural e o logaritmo natural se desfazem mutuamente, então e^(ln %d) = %d.", k, k))
		}
	case "point_slope":
		switch o {
		case 1:
			m := 2 + rand.Intn(7)
			x1 := rand.Intn(7) - 3
			y1 := rand.Intn(9) - 4
			return algProb(o, fmt.Sprintf("Uma reta é escrita como y - %d = %d(x - %d). Qual é o seu coeficiente angular? (digite um número)", y1, m, x1), strconv.Itoa(m), fmt.Sprintf("A forma ponto-inclinação é y - y1 = m(x - x1), então o coeficiente angular é o coeficiente %d.", m))
		case 2:
			m := 1 + rand.Intn(5)
			x1 := rand.Intn(5)
			y1 := rand.Intn(7) - 2
			x2 := x1 + 1 + rand.Intn(4)
			ans := y1 + m*(x2-x1)
			return algProb(o, fmt.Sprintf("Uma reta passa por (%d, %d) com coeficiente angular %d. Qual é o seu valor de y em x = %d? (digite um número)", x1, y1, m, x2), strconv.Itoa(ans), fmt.Sprintf("Avance %d passos em x e some %d a cada passo: %d + %d x %d = %d.", x2-x1, m, y1, m, x2-x1, ans))
		default:
			m := 2 + rand.Intn(5)
			x1 := rand.Intn(5)
			y1 := rand.Intn(9) - 3
			b := y1 - m*x1
			return algProb(o, fmt.Sprintf("A reta y - %d = %d(x - %d) é reescrita como y = mx + b. Qual é o valor de b? (digite um número)", y1, m, x1), strconv.Itoa(b), fmt.Sprintf("Distribua e some: b = %d - %d x %d = %d.", y1, m, x1, b))
		}
	case "seq_recursive":
		switch o {
		case 1:
			a1 := 2 + rand.Intn(8)
			k := 2 + rand.Intn(6)
			ans := a1 + 4*k
			return algProb(o, fmt.Sprintf("Uma sequência tem a1 = %d e a(n+1) = a(n) + %d. Qual é a5? (digite um número)", a1, k), strconv.Itoa(ans), fmt.Sprintf("Quatro passos de tamanho %d a partir de %d dão %d.", k, a1, ans))
		case 2:
			a1 := 1 + rand.Intn(4)
			r := 2 + rand.Intn(3)
			ans := a1 * r * r * r
			return algProb(o, fmt.Sprintf("Uma sequência tem a1 = %d e a(n+1) = %d a(n). Qual é a4? (digite um número)", a1, r), strconv.Itoa(ans), fmt.Sprintf("Três multiplicações por %d dão %d x %d^3 = %d.", r, a1, r, ans))
		default:
			a1 := 1 + rand.Intn(4)
			a2 := a1 + 1 + rand.Intn(4)
			a3 := a1 + a2
			a4 := a2 + a3
			a5 := a3 + a4
			return algProb(o, fmt.Sprintf("Uma sequência tem a1 = %d, a2 = %d e a(n+2) = a(n+1) + a(n). Qual é a5? (digite um número)", a1, a2), strconv.Itoa(a5), fmt.Sprintf("Os termos são %d, %d, %d, %d e %d.", a1, a2, a3, a4, a5))
		}
	case "nth_root":
		switch o {
		case 1:
			n := 2 + rand.Intn(4)
			k := 2 + rand.Intn(5)
			v := 1
			for i := 0; i < n; i++ {
				v *= k
			}
			return algProb(o, fmt.Sprintf("Qual é a raiz %s de %d? (digite um número)", ordinal(n), v), strconv.Itoa(k), fmt.Sprintf("%d^%d = %d, então a raiz é %d.", k, n, v, k))
		case 2:
			n := 3 + rand.Intn(3)
			k := 2 + rand.Intn(3)
			v := 1
			for i := 0; i < n; i++ {
				v *= k
			}
			m := 1 + rand.Intn(n-1)
			pow := 1
			for i := 0; i < m; i++ {
				pow *= k
			}
			return algProb(o, fmt.Sprintf("Reescreva a expressão %d^(%d/%d) como um número inteiro. (digite um número)", v, m, n), strconv.Itoa(pow), fmt.Sprintf("O denominador é a raiz e o numerador é a potência: a raiz %s de %d é %d, e %d^%d = %d.", ordinal(n), v, k, k, m, pow))
		default:
			n := 3 + 2*rand.Intn(2)
			k := 1 + rand.Intn(4)
			v := 1
			for i := 0; i < n; i++ {
				v *= k
			}
			return algProb(o, fmt.Sprintf("Qual é a raiz %s de -%d? (digite um número)", ordinal(n), v), strconv.Itoa(-k), fmt.Sprintf("Uma raiz ímpar de um número negativo é negativa, e %d^%d = %d, então a raiz é -%d.", k, n, v, k))
		}
	case "fundamental_theorem":
		switch o {
		case 1:
			n := 3 + rand.Intn(8)
			return algProb(o, fmt.Sprintf("Quantas raízes complexas tem um polinômio de grau %d, contadas com multiplicidade? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O teorema fundamental garante exatamente %d raízes no conjunto dos números complexos.", n))
		case 2:
			n := 3 + rand.Intn(7)
			k := 1 + rand.Intn(n-1)
			ans := n - k
			return algProb(o, fmt.Sprintf("Um polinômio real de grau %d tem exatamente %d raízes reais. Quantas raízes não reais ele tem, contadas com multiplicidade? (digite um número)", n, k), strconv.Itoa(ans), fmt.Sprintf("As %d - %d = %d raízes restantes são não reais.", n, k, ans))
		default:
			a := 1 + rand.Intn(4)
			b := 2 + rand.Intn(5)
			return algProb(o, fmt.Sprintf("Um polinômio real tem a raiz %d + %di. Qual é a parte imaginária da outra raiz não real? (digite um número)", a, b), strconv.Itoa(-b), fmt.Sprintf("Raízes não reais de um polinômio real vêm em pares conjugados, então a outra raiz é %d - %di.", a, b))
		}
	case "half_life":
		switch o {
		case 1:
			a0 := 2 * (10 + rand.Intn(40))
			return algProb(o, fmt.Sprintf("Uma amostra começa com %d gramas e tem meia-vida de 1 hora. Quantos gramas restam após 1 hora? (digite um número)", a0), strconv.Itoa(a0/2), fmt.Sprintf("Uma meia-vida deixa metade: %d / 2 = %d.", a0, a0/2))
		case 2:
			a0 := 64 * (1 + rand.Intn(4))
			k := 1 + rand.Intn(4)
			ans := a0
			for i := 0; i < k; i++ {
				ans /= 2
			}
			return algProb(o, fmt.Sprintf("Uma amostra começa com %d gramas. Quantos gramas restam após %d meias-vidas? (digite um número)", a0, k), strconv.Itoa(ans), fmt.Sprintf("Divida %d pela metade %d vezes para obter %d.", a0, k, ans))
		default:
			h := 1 + rand.Intn(6)
			p := 1 + rand.Intn(4)
			ans := h * p
			return algProb(o, fmt.Sprintf("Uma substância tem meia-vida de %d horas. Quantas horas até que reste 1/%d da quantidade original? (digite um número)", h, 1<<p), strconv.Itoa(ans), fmt.Sprintf("1/%d precisa de %d meias-vidas, então o tempo é %d x %d = %d horas.", 1<<p, p, p, h, ans))
		}
	case "rational_exponent":
		switch o {
		case 1:
			n := 2 + rand.Intn(3)
			k := 2 + rand.Intn(3)
			x := 1
			for i := 0; i < n; i++ {
				x *= k
			}
			return algProb(o, fmt.Sprintf("Resolva x^(1/%d) = %d para x. (digite um número)", n, k), strconv.Itoa(x), fmt.Sprintf("Eleve ambos os lados à potência %d: x = %d^%d = %d.", n, k, n, x))
		case 2:
			n := 2 + rand.Intn(3)
			x := 2 + rand.Intn(4)
			m := 1 + rand.Intn(n-1)
			k := 1
			for i := 0; i < m; i++ {
				k *= x
			}
			return algProb(o, fmt.Sprintf("Resolva a equação x^(%d/%d) = %d para x. (digite um número)", m, n, k), strconv.Itoa(x), fmt.Sprintf("Eleve ambos os lados à potência %d/%d: x = %d.", n, m, x))
		default:
			n := 2 + rand.Intn(2)
			k := 2 + rand.Intn(5)
			x := 1
			for i := 0; i < n; i++ {
				x *= k
			}
			return algProb(o, fmt.Sprintf("Resolva x^(-1/%d) = 1/%d para x. (digite um número)", n, k), strconv.Itoa(x), fmt.Sprintf("Um expoente negativo é um recíproco, então x^(1/%d) = %d e x = %d.", n, k, x))
		}
	case "rational_word":
		switch o {
		case 1:
			pairs := [][2]int{{2, 2}, {3, 6}, {4, 4}, {6, 3}, {5, 20}, {8, 8}, {10, 15}}
			p := pairs[rand.Intn(len(pairs))]
			ans := p[0] * p[1] / (p[0] + p[1])
			return algProb(o, fmt.Sprintf("Uma máquina termina um trabalho em %d horas e uma segunda em %d horas. Trabalhando juntas, quantas horas elas levam? (digite um número)", p[0], p[1]), strconv.Itoa(ans), fmt.Sprintf("A taxa combinada é 1/%d + 1/%d, então o tempo é %d x %d / (%d + %d) = %d horas.", p[0], p[1], p[0], p[1], p[0], p[1], ans))
		case 2:
			a := 2 + rand.Intn(5)
			b := 2 + rand.Intn(5)
			c := 1 + rand.Intn(b-1)
			x := a * b / c
			for x*c != a*b {
				b++
				x = a * b / c
			}
			return algProb(o, fmt.Sprintf("A proporção x/%d = %d/%d é verdadeira. Qual é o valor de x? (digite um número)", a, b, c), strconv.Itoa(x), fmt.Sprintf("Multiplique em cruz: %d x = %d x %d, então x = %d.", c, a, b, x))
		default:
			// Report 494: every pair here had the drain faster than the fill, so
			// the net rate was negative and the tank never filled. The drain must
			// take longer than the fill, and each pair divides exactly.
			pairs := [][2]int{{3, 6}, {4, 6}, {6, 8}, {4, 12}, {6, 12}, {10, 15}, {12, 20}}
			p := pairs[rand.Intn(len(pairs))]
			ans := p[0] * p[1] / (p[1] - p[0])
			return algProb(o, fmt.Sprintf("Um cano enche um tanque em %d horas e um ralo o esvazia em %d horas. Com ambos abertos, quantas horas o tanque leva para encher? (digite um número)", p[0], p[1]), strconv.Itoa(ans), fmt.Sprintf("A taxa líquida é 1/%d - 1/%d = 1/%d do tanque por hora, então o tanque leva %d horas para encher.", p[0], p[1], ans, ans))
		}
	case "composite_domain":
		switch o {
		case 1:
			a := rand.Intn(21) - 8 // -8..12
			return algProb(o, fmt.Sprintf("Seja f(x) = sqrt(x) e g(x) = x - %d. Qual é o menor inteiro no domínio de f(g(x))? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("A composta precisa de x - %d >= 0, então o menor inteiro é %d.", a, a))
		case 2:
			a := rand.Intn(15) // 0..14
			return algProb(o, fmt.Sprintf("Seja f(x) = sqrt(x) e g(x) = 1/(x - %d). Qual é o menor inteiro no domínio de f(g(x))? (digite um número)", a), strconv.Itoa(a+1), fmt.Sprintf("A função interna precisa de x > %d e sua imagem é positiva nesse intervalo, então o menor inteiro é %d.", a, a+1))
		default:
			a := rand.Intn(21) - 8 // -8..12
			return algProb(o, fmt.Sprintf("Seja f(x) = ln(x) e g(x) = x - %d. Qual é o menor inteiro no domínio de f(g(x))? (digite um número)", a), strconv.Itoa(a+1), fmt.Sprintf("O logaritmo precisa de x - %d > 0, então o menor inteiro é %d.", a, a+1))
		}
	case "linear_word":
		switch o {
		case 1:
			r1 := 2 + rand.Intn(5)
			r2 := r1 + 1 + rand.Intn(4)
			f1 := 10 * (1 + rand.Intn(6))
			f2 := f1 - (r2-r1)*(1+rand.Intn(5))
			if f2 < 0 {
				f2 += 20
			}
			x := (f1 - f2) / (r2 - r1)
			return algProb(o, fmt.Sprintf("O plano A custa %d mais %d por mês. O plano B custa %d mais %d por mês. Após quantos meses eles custam o mesmo? (digite um número)", f1, r1, f2, r2), strconv.Itoa(x), fmt.Sprintf("Iguale %d + %dx = %d + %dx e resolva: x = %d.", f1, r1, f2, r2, x))
		case 2:
			base := 10 * (1 + rand.Intn(8))
			rate := 2 + rand.Intn(9)
			q := 2 + rand.Intn(9)
			ans := base + rate*q
			return algProb(o, fmt.Sprintf("Um conserto cobra %d reais mais %d reais por hora. Qual é o custo para %d horas? (digite um número)", base, rate, q), strconv.Itoa(ans), fmt.Sprintf("Substitua: %d + %d x %d = %d.", base, rate, q, ans))
		default:
			k := 2 + rand.Intn(3)
			b := 3 + rand.Intn(9)
			s := (k + 1) * b
			return algProb(o, fmt.Sprintf("Um irmão mais velho tem %d vezes a idade de um mais novo. Suas idades somam %d. Qual é a idade do irmão mais novo? (digite um número)", k, s), strconv.Itoa(b), fmt.Sprintf("Se a idade do mais novo é x, então %dx + x = %d, logo x = %d.", k, s, b))
		}
	case "horizontal_vertical":
		switch o {
		case 1:
			x := rand.Intn(9) - 4
			y := rand.Intn(11) - 5
			return algProb(o, fmt.Sprintf("Uma reta horizontal passa por (%d, %d). Qual é o seu valor de y em todos os pontos? (digite um número)", x, y), strconv.Itoa(y), fmt.Sprintf("Uma reta horizontal mantém y constante, então a equação é y = %d.", y))
		case 2:
			x := rand.Intn(9) - 4
			y := rand.Intn(11) - 5
			return algProb(o, fmt.Sprintf("Uma reta vertical passa por (%d, %d). Qual é o seu valor de x em todos os pontos? (digite um número)", x, y), strconv.Itoa(x), fmt.Sprintf("Uma reta vertical mantém x constante, então a equação é x = %d.", x))
		default:
			y := rand.Intn(9) - 4
			x1 := rand.Intn(5)
			x2 := x1 + 1 + rand.Intn(4)
			return algProb(o, fmt.Sprintf("Os pontos (%d, %d) e (%d, %d) estão sobre uma mesma reta. Digite 0 se a reta for horizontal e 1 se for vertical. (digite um número)", x1, y, x2, y), "0", fmt.Sprintf("Ambos os pontos têm y = %d, então a reta é horizontal.", y))
		}
	}
	return algProb(o, "Calcule 2 + 2. (digite um número)", "4", "Dois mais dois é quatro.")
}
