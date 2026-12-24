package trigonometry

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// trigBridgeGen serves the concepts added by the 2026 content expansion. Each
// knowledge point asks for a different kind of computation, so the generator
// switches on KPOrdinal rather than drawing one shape for the whole concept.
type trigBridgeGen struct{ kind string }

func trigOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func trigProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func trigDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func (g *trigBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	triples := [][2]int{{3, 4}, {5, 12}, {8, 15}, {7, 24}, {20, 21}, {9, 40}}
	switch g.kind {
	case "multiple_angle":
		switch o {
		case 1:
			t := triples[rand.Intn(len(triples))]
			a, b := t[0], t[1]
			sin2x := float64(2*a*b) / float64(a*a+b*b)
			return trigProb(o, fmt.Sprintf("Um ângulo x no primeiro quadrante tem sen x = %d/%d e cos x = %d/%d. Use a identidade do arco duplo para encontrar sen 2x. (insira um decimal)", a, a*a+b*b, b, a*a+b*b), trigDecimal(sin2x), fmt.Sprintf("sen 2x = 2 sen x cos x = 2 x %d/%d x %d/%d = %.2f.", a, a*a+b*b, b, a*a+b*b, sin2x))
		case 2:
			b := 2 + rand.Intn(5)
			fn := []string{"sin", "cos"}[rand.Intn(2)]
			return trigProb(o, fmt.Sprintf("Quantas soluções tem %s(%dx) = 0 no intervalo [0, 360) graus? (insira um número)", fn, b), strconv.Itoa(b), fmt.Sprintf("Uma volta completa contém %d períodos de %s(%dx), e cada período contribui com um zero no intervalo semiaberto, então há %d soluções.", b, fn, b, b))
		default:
			b := 2 + rand.Intn(5)
			c := 1 + rand.Intn(4)
			return trigProb(o, fmt.Sprintf("Quantas soluções tem sen(%dx) = %d no intervalo [0, 360) graus? (insira um número)", b, c), strconv.Itoa(b), fmt.Sprintf("A equação sen(u) = %d tem duas soluções em cada período completo quando |%d| < 1, e há %d períodos em [0, 360), então há %d soluções.", c, c, b, 2*b))
		}
	case "elevation":
		switch o {
		case 1:
			type scenario struct {
				text string
				ans  int
			}
			pool := []scenario{
				{"Uma escada está apoiada em uma parede. Você conhece seu comprimento e o ângulo com o chão, e quer a altura alcançada. Qual razão fornece a altura? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 1},
				{"Uma escada está apoiada em uma parede. Você conhece seu comprimento e o ângulo com o chão, e quer a distância da parede até o pé da escada. Qual razão fornece essa distância? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 2},
				{"Do chão, você conhece a distância horizontal até uma torre e sua altura, e quer o ângulo de elevação. Qual razão fornece o ângulo? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 3},
				{"Uma árvore projeta uma sombra e você conhece o ângulo de elevação do sol. Você quer a altura da árvore a partir da sombra. Qual razão fornece a altura? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 3},
				{"A linha de uma pipa forma um ângulo conhecido com o chão e você conhece a altura da pipa. Você quer o comprimento da linha. Qual razão fornece o comprimento? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 1},
				{"Uma rampa de comprimento conhecido sobe a um ângulo conhecido. Você quer seu avanço horizontal. Qual razão fornece o avanço? (insira 1 para seno, 2 para cosseno, 3 para tangente)", 2},
			}
			s := pool[rand.Intn(len(pool))]
			return trigProb(o, s.text, strconv.Itoa(s.ans), "Use seno para cateto oposto sobre hipotenusa, cosseno para cateto adjacente sobre hipotenusa e tangente para cateto oposto sobre cateto adjacente.")
		case 2:
			d := 3 + rand.Intn(15)
			return trigProb(o, fmt.Sprintf("Uma árvore projeta uma sombra de %d metros quando o ângulo de elevação do sol é 45 graus. Qual é a altura da árvore em metros? (insira um número)", d), strconv.Itoa(d), fmt.Sprintf("tan 45 = 1, então a altura é igual ao comprimento da sombra, %d metros.", d))
		default:
			d := 1 + rand.Intn(9)
			return trigProb(o, fmt.Sprintf("Uma torre vista a %d metros de distância tem um ângulo de elevação de 60 graus. Qual é sua altura dividida pela raiz quadrada de 3? (insira um número)", d), strconv.Itoa(d), fmt.Sprintf("tan 60 = sqrt(3), então altura = %d sqrt(3) e altura/sqrt(3) = %d.", d, d))
		}
	case "sinusoidal_model":
		switch o {
		case 1:
			lo := 2 + rand.Intn(20)
			hi := lo + 2*(2+rand.Intn(15))
			mid := (lo + hi) / 2
			return trigProb(o, fmt.Sprintf("Uma grandeza senoidal varia de %d a %d. Qual é seu valor de linha média? (insira um número)", lo, hi), strconv.Itoa(mid), fmt.Sprintf("A linha média é a média dos extremos: (%d + %d)/2 = %d.", lo, hi, mid))
		case 2:
			lo := 2 + rand.Intn(20)
			hi := lo + 2*(2+rand.Intn(15))
			amp := (hi - lo) / 2
			return trigProb(o, fmt.Sprintf("Uma grandeza senoidal varia de %d a %d. Qual é sua amplitude? (insira um número)", lo, hi), strconv.Itoa(amp), fmt.Sprintf("A amplitude é metade da variação: (%d - %d)/2 = %d.", hi, lo, amp))
		default:
			b := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12}[rand.Intn(10)]
			return trigProb(o, fmt.Sprintf("Um modelo senoidal é escrito y = A sen(%dx) + D com x em graus. Qual é seu período em graus? (insira um número)", b), strconv.Itoa(360/b), fmt.Sprintf("O período é 360/b = 360/%d = %d graus.", b, 360/b))
		}
	case "inverse_composition":
		switch o {
		case 1:
			angles := []int{0, 30, 45, 60, 90}
			a := angles[rand.Intn(len(angles))]
			return trigProb(o, fmt.Sprintf("Qual é o arco-seno(sen %d graus), calculado no intervalo principal do arco-seno? (insira um número de graus)", a), strconv.Itoa(a), fmt.Sprintf("Para um ângulo no intervalo principal, arco-seno(sen %d) = %d.", a, a))
		case 2:
			angles := []int{0, 30, 45, 60, 90, 120, 135, 150, 180}
			a := angles[rand.Intn(len(angles))]
			return trigProb(o, fmt.Sprintf("Qual é o arco-cosseno(cos %d graus), calculado no intervalo principal do arco-cosseno? (insira um número de graus)", a), strconv.Itoa(a), fmt.Sprintf("Para um ângulo no intervalo principal, arco-cosseno(cos %d) = %d.", a, a))
		default:
			pool := []struct {
				expr string
				yes  bool
			}{{"sen(arco-seno x) = x para x em [-1, 1]", true}, {"arco-seno(sen 200 graus) = 200 graus", false}, {"cos(arco-cosseno x) = x para x em [-1, 1]", true}, {"arco-cosseno(cos 60 graus) = 60 graus", true}, {"tan(arco-tangente x) = x para todo x real", true}, {"arco-seno(sen 150 graus) = 150 graus", false}, {"arco-cosseno(cos 240 graus) = 240 graus", false}}
			perm := rand.Perm(len(pool))[:5]
			count := 0
			var parts []string
			for i, j := range perm {
				parts = append(parts, fmt.Sprintf("(%s) %s", string(rune('a'+i)), pool[j].expr))
				if pool[j].yes {
					count++
				}
			}
			return trigProb(o, fmt.Sprintf("Quantas dessas afirmações são verdadeiras? %s (insira um número)", joinSpace(parts)), strconv.Itoa(count), fmt.Sprintf("%d das cinco afirmações são verdadeiras. Uma composição inversa retorna o valor original apenas quando esse valor está no intervalo principal da função inversa.", count))
		}
	case "vector_components":
		switch o {
		case 1:
			r := 2 + rand.Intn(19)
			angle := []int{0, 90, 180, 270}[rand.Intn(4)]
			x := 0
			switch angle {
			case 0:
				x = r
			case 180:
				x = -r
			}
			return trigProb(o, fmt.Sprintf("Um vetor de módulo %d aponta a %d graus do eixo x positivo. Qual é sua componente x? (insira um número)", r, angle), strconv.Itoa(x), fmt.Sprintf("A componente x é r cos(theta) = %d cos %d = %d.", r, angle, x))
		case 2:
			r := 2 + rand.Intn(19)
			angle := []int{0, 90, 180, 270}[rand.Intn(4)]
			y := 0
			switch angle {
			case 90:
				y = r
			case 270:
				y = -r
			}
			return trigProb(o, fmt.Sprintf("Um vetor de módulo %d aponta a %d graus do eixo x positivo. Qual é sua componente y? (insira um número)", r, angle), strconv.Itoa(y), fmt.Sprintf("A componente y é r sen(theta) = %d sen %d = %d.", r, angle, y))
		default:
			t := triples[rand.Intn(len(triples))]
			return trigProb(o, fmt.Sprintf("Um vetor tem componentes %d e %d. Qual é o seu módulo? (digite um número)", t[0], t[1]), strconv.Itoa(int(math.Sqrt(float64(t[0]*t[0]+t[1]*t[1])))), "O módulo é a raiz quadrada da soma dos quadrados; este é um triplo pitagórico.")
		}
	case "even_odd":
		switch o {
		case 1:
			fns := []struct {
				name string
				odd  bool
			}{{"sin", true}, {"cos", false}, {"tan", true}, {"sec", false}, {"csc", true}, {"cot", true}}
			f := fns[rand.Intn(len(fns))]
			k := 1
			word := "par"
			if f.odd {
				k = -1
				word = "ímpar"
			}
			return trigProb(o, fmt.Sprintf("A função %s é %s, então %s(-x) = k %s(x) para todo x em seu domínio. Qual é o valor de k? (digite -1 ou 1)", f.name, word, f.name, f.name), strconv.Itoa(k), fmt.Sprintf("%s é %s, então o coeficiente é %d.", f.name, word, k))
		case 2:
			pool := []struct {
				name string
				even bool
			}{{"cos", true}, {"sec", true}, {"sin", false}, {"tan", false}, {"csc", false}, {"cot", false}}
			perm := rand.Perm(len(pool))[:5]
			count := 0
			var names []string
			for _, i := range perm {
				names = append(names, pool[i].name)
				if pool[i].even {
					count++
				}
			}
			return trigProb(o, fmt.Sprintf("Quantas dessas funções são pares: %s? (digite um número)", joinComma(names)), strconv.Itoa(count), fmt.Sprintf("%d das cinco funções são pares. Cosseno e secante são pares; as outras quatro são ímpares.", count))
		default:
			p := 1 + rand.Intn(9)
			fn := []string{"sin", "tan", "csc", "cot"}[rand.Intn(4)]
			return trigProb(o, fmt.Sprintf("Suponha que %s(a) = %d/10. Qual é o valor de %s(-a)? (digite um decimal)", fn, p, fn), trigDecimal(-float64(p)/10), fmt.Sprintf("%s é ímpar, então %s(-a) = -%s(a) = -%.1f.", fn, fn, fn, float64(p)/10))
		}
	case "frequency":
		switch o {
		case 1:
			b := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12, 15, 18, 20, 24, 30}[rand.Intn(15)]
			return trigProb(o, fmt.Sprintf("Qual é o período em graus de y = sin(%dx)? (digite um número)", b), strconv.Itoa(360/b), fmt.Sprintf("O período é 360/%d = %d graus.", b, 360/b))
		case 2:
			p := []int{360, 180, 120, 90, 72, 60, 45, 40, 36, 30, 24, 20, 18, 15, 12}[rand.Intn(15)]
			return trigProb(o, fmt.Sprintf("Um gráfico de seno completa um ciclo a cada %d graus. Qual é o coeficiente b em y = sin(bx)? (digite um número)", p), strconv.Itoa(360/p), fmt.Sprintf("b = 360/período = 360/%d = %d.", p, 360/p))
		default:
			b := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12}[rand.Intn(10)]
			return trigProb(o, fmt.Sprintf("Quantos ciclos completos y = cos(%dx) realiza ao longo de 360 graus? (digite um número)", b), strconv.Itoa(b), fmt.Sprintf("O gráfico completa %d ciclos em 360 graus porque o coeficiente é %d.", b, b))
		}
	case "using_identities":
		// A Pythagorean triple fixes sin x and cos x together, so every branch
		// below computes its answer instead of reading one off a table.
		a, b, c := pythagoreanPair(9)
		switch o {
		case 1:
			return trigProb(o, fmt.Sprintf("Um ângulo x no primeiro quadrante tem sin x = %d/%d. Qual é o valor de cos x? (digite um decimal)", a, c), trigDecimal(float64(b)/float64(c)), fmt.Sprintf("cos x = sqrt(1 - sin^2 x) = %d/%d = %.2f.", b, c, float64(b)/float64(c)))
		case 2:
			return trigProb(o, fmt.Sprintf("Um ângulo x no primeiro quadrante tem sin x = %d/%d e cos x = %d/%d. Qual é o valor de tan x? (digite um decimal)", a, c, b, c), trigDecimal(float64(a)/float64(b)), fmt.Sprintf("tan x = sin x / cos x = %d/%d = %.2f.", a, b, float64(a)/float64(b)))
		default:
			if rand.Intn(2) == 0 {
				s := float64(a) / float64(c)
				v := 1 - 2*s*s
				return trigProb(o, fmt.Sprintf("Um ângulo x no primeiro quadrante tem sin x = %d/%d. Use cos 2x = 1 - 2 sin^2 x para encontrar cos 2x. (digite um decimal)", a, c), trigDecimal(v), fmt.Sprintf("cos 2x = 1 - 2(%d/%d)^2 = %.2f.", a, c, v))
			}
			cs := float64(b) / float64(c)
			v := 2*cs*cs - 1
			return trigProb(o, fmt.Sprintf("Um ângulo x no primeiro quadrante tem cos x = %d/%d. Use cos 2x = 2 cos^2 x - 1 para encontrar cos 2x. (digite um decimal)", b, c), trigDecimal(v), fmt.Sprintf("cos 2x = 2(%d/%d)^2 - 1 = %.2f.", b, c, v))
		}
	case "harmonic_motion":
		switch o {
		case 1:
			a := 2 + rand.Intn(15)
			return trigProb(o, fmt.Sprintf("Uma partícula se move conforme y = %d sin(3t). Qual é a sua amplitude? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("A amplitude é o coeficiente %d.", a))
		case 2:
			b := []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 12}[rand.Intn(10)]
			return trigProb(o, fmt.Sprintf("Uma partícula se move conforme y = 5 sin(%dt) com t em graus. Qual é o seu período? (digite um número)", b), strconv.Itoa(360/b), fmt.Sprintf("O período é 360/%d = %d.", b, 360/b))
		default:
			a := 2 + rand.Intn(15)
			d := 1 + rand.Intn(20)
			return trigProb(o, fmt.Sprintf("Uma partícula se move conforme y = %d + %d sin(2t). Qual é o seu deslocamento máximo? (digite um número)", d, a), strconv.Itoa(d+a), fmt.Sprintf("O máximo é o deslocamento somado à amplitude: %d + %d = %d.", d, a, d+a))
		}
	case "segment_area":
		switch o {
		case 1:
			r := 2 * (1 + rand.Intn(9))
			angle := []int{90, 180, 270}[rand.Intn(3)]
			ans := angle * r * r / 360
			return trigProb(o, fmt.Sprintf("Um setor de um círculo de raio %d tem ângulo central de %d graus. Qual é a sua área dividida por pi? (digite um número)", r, angle), strconv.Itoa(ans), fmt.Sprintf("A área é (theta/360) pi r^2, então o coeficiente é %d x %d^2 / 360 = %d.", angle, r, ans))
		case 2:
			r := 2 * (1 + rand.Intn(9))
			angle := []int{90, 180, 270}[rand.Intn(3)]
			// Area is (1/2) r^2 |sin(theta)|. The old code returned r^2/2 for
			// all three angles, so a triangle with a straight 180 degree angle
			// was credited with positive area. Report 456 answered 0 and was
			// marked wrong.
			ans := r * r / 2
			var reason string
			switch angle {
			case 180:
				ans = 0
				reason = "os lados se encontram em uma linha reta, então a altura é zero"
			case 270:
				reason = "sin(270) é -1 e a área usa o seu módulo"
			default:
				reason = "sin(90) é 1"
			}
			return trigProb(o, fmt.Sprintf("Um triângulo tem dois lados de comprimento %d que se encontram em %d graus. Qual é a sua área? (digite um número)", r, angle), strconv.Itoa(ans), fmt.Sprintf("A área é (1/2) r^2 |sin(theta)|; %s, resultando em %d.", reason, ans))
		default:
			r := 2 * (1 + rand.Intn(9))
			ans := r * r / 2
			return trigProb(o, fmt.Sprintf("Um segmento é cortado por um diâmetro de um círculo de raio %d. Qual é a área do segmento dividida por pi? (digite um número)", r), strconv.Itoa(ans), fmt.Sprintf("Um diâmetro corta um semicírculo, cuja área é (1/2) pi r^2, então o coeficiente é %d^2/2 = %d.", r, ans))
		}
	}
	return trigProb(o, "Quanto é 1 + 1? (digite um número)", "2", "Um mais um é dois.")
}

func joinSpace(parts []string) string {
	return strings.Join(parts, " ")
}

func joinComma(parts []string) string {
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " e " + parts[len(parts)-1]
}
