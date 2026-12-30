package calculus

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// calc3BridgeGen serves the calculus III concepts added by the content
// expansion. The kind selects the concept and KPOrdinal selects the lesson
// section.
type calc3BridgeGen struct{ kind string }

func (g *calc3BridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch g.kind {
	case "quadric_surfaces":
		switch o {
		case 1:
			type entry struct {
				eq  string
				yes bool
			}
			pool := []entry{
				{"\\(x^2+y^2+z^2=1\\)", true},
				{"\\(x^2/4+y^2/9+z^2=1\\)", true},
				{"\\(x^2/9+y^2+z^2/4=1\\)", true},
				{"\\(x^2+y^2/4+z^2/9=4\\)", true},
				{"\\(x^2+y^2-z^2=1\\)", false},
				{"\\(z=x^2+y^2\\)", false},
				{"\\(z=x^2-y^2\\)", false},
				{"\\(x^2+y^2=z^2\\)", false},
			}
			perm := rand.Perm(len(pool))[:4]
			count := 0
			parts := make([]string, 0, 4)
			for i, j := range perm {
				if pool[j].yes {
					count++
				}
				parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, pool[j].eq))
			}
			return calcBridgeProblem(o,
				fmt.Sprintf("Quantas dessas equações representam um elipsoide?\n%s\n(digite um número)", strings.Join(parts, "\n")),
				strconv.Itoa(count),
				fmt.Sprintf("Exatamente %d das quatro equações representam um elipsoide; as outras são hiperboloides, paraboloides ou um cone.", count),
				map[string]string{"kind": "contagem-elipsoide"})
		case 2:
			type entry struct {
				eq  string
				yes bool
			}
			pool := []entry{
				{"\\(z=x^2+y^2\\)", true},
				{"\\(z=x^2/4+y^2/9\\)", true},
				{"\\(z=2x^2+3y^2\\)", true},
				{"\\(z=x^2+y^2+1\\)", true},
				{"\\(z=x^2-y^2\\)", false},
				{"\\(x^2+y^2-z^2=1\\)", false},
				{"\\(x^2+y^2=z^2\\)", false},
				{"\\(x^2+y^2+z^2=1\\)", false},
			}
			perm := rand.Perm(len(pool))[:4]
			count := 0
			parts := make([]string, 0, 4)
			for i, j := range perm {
				if pool[j].yes {
					count++
				}
				parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, pool[j].eq))
			}
			return calcBridgeProblem(o,
				fmt.Sprintf("Quantas dessas equações representam um paraboloide elíptico?\n%s\n(digite um número)", strings.Join(parts, "\n")),
				strconv.Itoa(count),
				fmt.Sprintf("Exatamente %d das quatro equações representam um paraboloide elíptico; o paraboloide hiperbólico não é uma delas.", count),
				map[string]string{"kind": "contagem-paraboloide"})
		default:
			a := 1 + rand.Intn(3)
			b := 1 + rand.Intn(3)
			p := rand.Intn(5) - 2
			q := rand.Intn(5) - 2
			ans := a*p*p + b*q*q
			return calcBridgeProblem(o,
				fmt.Sprintf("Para o paraboloide elíptico \\(z=%d x^2+%d y^2\\), qual é o valor de \\(z\\) em \\((x,y)=(%d,%d)\\)? (digite um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("Substitua o ponto: z = %d(%d)^2 + %d(%d)^2 = %d.", a, p, b, q, ans),
				map[string]string{"kind": "evaluate"})
		}
	case "triple_integral_region":
		switch o {
		case 1:
			a := 2 + rand.Intn(5)
			b := 2 + rand.Intn(5)
			c := 2 + rand.Intn(5)
			ans := a * b * c
			return calcBridgeProblem(o,
				fmt.Sprintf("Qual é o volume da caixa \\(0\\le x\\le %d\\), \\(0\\le y\\le %d\\), \\(0\\le z\\le %d\\)? (digite um número)", a, b, c),
				strconv.Itoa(ans),
				fmt.Sprintf("O volume de uma caixa é o produto de seus comprimentos laterais: %d x %d x %d = %d.", a, b, c, ans),
				map[string]string{"kind": "box"})
		case 2:
			m := 1 + rand.Intn(3)
			a := 6 * m
			b := 2 + rand.Intn(4)
			c := 2 + rand.Intn(4)
			ans := a * b * c / 6
			return calcBridgeProblem(o,
				fmt.Sprintf("Encontre o volume do tetraedro no primeiro octante limitado por \\(x/%d+y/%d+z/%d=1\\) e pelos planos coordenados. (digite um número)", a, b, c),
				strconv.Itoa(ans),
				fmt.Sprintf("O volume desse tetraedro é abc/6 = (%d)(%d)(%d)/6 = %d.", a, b, c, ans),
				map[string]string{"kind": "tetrahedron"})
		default:
			a := 2 + rand.Intn(4)
			b := 2 + rand.Intn(4)
			c := 2 + rand.Intn(4)
			d := 2 + rand.Intn(4)
			ans := d * a * b * c
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma caixa \\(0\\le x\\le %d\\), \\(0\\le y\\le %d\\), \\(0\\le z\\le %d\\) tem densidade constante %d. Qual é a sua massa? (digite um número)", a, b, c, d),
				strconv.Itoa(ans),
				fmt.Sprintf("A massa é a densidade vezes o volume: %d x %d x %d x %d = %d.", d, a, b, c, ans),
				map[string]string{"kind": "mass"})
		}
	case "vector_field":
		switch o {
		case 1:
			a := 1 + rand.Intn(4)
			b := 1 + rand.Intn(4)
			c := 1 + rand.Intn(4)
			ans := a + b + c
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\mathbf F=\\langle %d x,%d y,%d z\\rangle\\), qual é o divergente? (digite um número)", a, b, c),
				strconv.Itoa(ans),
				fmt.Sprintf("O divergente é a soma das derivadas parciais: %d + %d + %d = %d.", a, b, c, ans),
				map[string]string{"kind": "divergence"})
		case 2:
			a := 1 + rand.Intn(4)
			b := 1 + rand.Intn(4)
			c := 1 + rand.Intn(4)
			vals := []int{-b, -c, -a}
			names := []string{"x", "y", "z"}
			k := rand.Intn(3)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\mathbf F=\\langle %d y,%d z,%d x\\rangle\\), qual é a componente %s do rotacional? (digite um número)", a, b, c, names[k]),
				strconv.Itoa(vals[k]),
				fmt.Sprintf("O rotacional é \\(\\langle %d,%d,%d\\rangle\\), então a componente %s é %d.", -b, -c, -a, names[k], vals[k]),
				map[string]string{"kind": "curl"})
		default:
			a := 1 + rand.Intn(4)
			b := 1 + rand.Intn(4)
			c := 1 + rand.Intn(4)
			p := rand.Intn(5) - 2
			q := rand.Intn(5) - 2
			r := rand.Intn(5) - 2
			vals := []int{a * q, b * r, c * p}
			names := []string{"x", "y", "z"}
			k := rand.Intn(3)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\mathbf F=\\langle %d y,%d z,%d x\\rangle\\), qual é a componente %s em \\((%d,%d,%d)\\)? (digite um número)", a, b, c, names[k], p, q, r),
				strconv.Itoa(vals[k]),
				fmt.Sprintf("Substitua o ponto na componente %s, obtendo %d.", names[k], vals[k]),
				map[string]string{"kind": "evaluate"})
		}
	case "surface_tangent":
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(3)
		p := rand.Intn(4) - 1
		q := rand.Intn(4) - 1
		switch o {
		case 1:
			ans := 2 * a * p
			return calcBridgeProblem(o,
				fmt.Sprintf("Para a superfície \\(z=%d x^2+%d y^2\\), qual é a componente x de um vetor normal em \\((x,y)=(%d,%d)\\)? (digite um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("Um vetor normal é \\(\\langle f_x,f_y,-1\\rangle\\), e f_x = %d x, então em x=%d a componente x é %d.", 2*a, p, ans),
				map[string]string{"kind": "normal-x"})
		case 2:
			ans := 2 * b * q
			return calcBridgeProblem(o,
				fmt.Sprintf("Para a superfície \\(z=%d x^2+%d y^2\\), qual é a componente y de um vetor normal em \\((x,y)=(%d,%d)\\)? (insira um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("Uma normal é \\(\\langle f_x,f_y,-1\\rangle\\), e f_y = %d y, então em y=%d a componente y é %d.", 2*b, q, ans),
				map[string]string{"kind": "normal-y"})
		default:
			z0 := a*p*p + b*q*q
			ans := z0 + 2*a*p
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(z=%d x^2+%d y^2\\), use o plano tangente em \\((x,y)=(%d,%d)\\) para estimar \\(z\\) em \\((%d,%d)\\). (insira um número)", a, b, p, q, p+1, q),
				strconv.Itoa(ans),
				fmt.Sprintf("A estimativa pelo plano tangente é f(%d,%d)+f_x(%d,%d) = %d + %d = %d.", p, q, p, q, z0, 2*a*p, ans),
				map[string]string{"kind": "estimate"})
		}
	case "multi_continuity":
		switch o {
		case 1:
			a := rand.Intn(5) - 2
			b := rand.Intn(5) - 2
			ans := a*a + b*b
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(f(x,y)=x^2+y^2\\), qual é \\(\\lim_{(x,y)\\to(%d,%d)} f(x,y)\\)? (insira um número)", a, b),
				strconv.Itoa(ans),
				fmt.Sprintf("A função é um polinômio, então substitua o ponto: %d^2 + %d^2 = %d.", a, b, ans),
				map[string]string{"kind": "polynomial"})
		case 2:
			m := []int{0, 2, 3, 4, 5}[rand.Intn(5)]
			ans := calcBridgeDecimal(float64(1-m*m) / float64(1+m*m))
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(f(x,y)=(x^2-y^2)/(x^2+y^2)\\), qual é o limite ao longo do caminho \\(y=%d x\\) quando \\((x,y)\\to(0,0)\\)? (insira um decimal)", m),
				ans,
				fmt.Sprintf("Substituindo y=%dx obtém-se (1-%d^2)/(1+%d^2) = %s.", m, m, m, ans),
				map[string]string{"kind": "path"})
		default:
			items := []string{
				"\\(x^2+y^2\\)", "\\(xy\\)", "\\(3x+2y\\)", "\\(x^2y/(x^2+y^2)\\) com valor 0 na origem",
				"\\(xy/(x^2+y^2)\\) com valor 0 na origem", "\\((x-y)/(x+y)\\) com valor 0 na origem",
				"\\(x^2/(x^2+y^2)\\) com valor 0 na origem", "\\(|x|/(|x|+|y|)\\) com valor 0 na origem",
			}
			perm := rand.Perm(len(items))[:5]
			count := 0
			parts := make([]string, 0, 5)
			for i, j := range perm {
				if j < 4 {
					count++
				}
				parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, items[j]))
			}
			return calcBridgeProblem(o,
				fmt.Sprintf("Quantas dessas funções são contínuas na origem?\n%s\n(insira um número)", strings.Join(parts, "\n")),
				strconv.Itoa(count),
				fmt.Sprintf("Exatamente %d das cinco funções são contínuas na origem; as outras têm limites que dependem do caminho.", count),
				map[string]string{"kind": "count"})
		}
	case "moments_3d":
		a := 2 + rand.Intn(4)
		b := 2 + rand.Intn(4)
		switch o {
		case 1:
			c := 2 + rand.Intn(4)
			d := 2 + rand.Intn(4)
			ans := d * a * b * c
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma caixa tem lados de comprimentos %d, %d e %d e densidade constante %d. Qual é a sua massa? (insira um número)", a, b, c, d),
				strconv.Itoa(ans),
				fmt.Sprintf("A massa é a densidade vezes o volume: %d x %d x %d x %d = %d.", d, a, b, c, ans),
				map[string]string{"kind": "mass"})
		case 2:
			c := 2 * (1 + rand.Intn(3))
			d := 2 + rand.Intn(4)
			ans := d * a * b * c * c / 2
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma caixa tem lados de comprimentos %d, %d e %d e densidade constante %d. Qual é o seu momento de primeira ordem em relação ao plano xy? (insira um número)", a, b, c, d),
				strconv.Itoa(ans),
				fmt.Sprintf("A coordenada z do centroide é %d/2, então o momento é a massa vezes essa altura: %d.", c, ans),
				map[string]string{"kind": "momento-primeira-ordem"})
		default:
			p := 1 + rand.Intn(3)
			q := 1 + rand.Intn(3)
			x := 6 * p
			y := 6 * q
			z := 2 + rand.Intn(4)
			d := 2 + rand.Intn(4)
			ans := d * x * y * z * (x*x + y*y) / 12
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma caixa tem lados de comprimentos %d, %d e %d e densidade constante %d. Qual é o seu momento de inércia em relação ao eixo z? (insira um número)", x, y, z, d),
				strconv.Itoa(ans),
				fmt.Sprintf("O momento é a densidade vezes o volume vezes (a^2+b^2)/12: %d x %d x %d x %d x (%d^2+%d^2)/12 = %d.", d, x, y, z, x, y, ans),
				map[string]string{"kind": "inertia"})
		}
	default: // normal_line
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(3)
		p := rand.Intn(4) - 1
		q := rand.Intn(4) - 1
		switch o {
		case 1:
			ans := 2 * a * p
			return calcBridgeProblem(o,
				fmt.Sprintf("Para a superfície \\(z=%d x^2+%d y^2\\), qual é a componente x da direção da reta normal em \\((x,y)=(%d,%d)\\)? (insira um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("A direção normal é \\(\\langle 2ax,2by,-1\\rangle\\); em x=%d a componente x é %d.", p, ans),
				map[string]string{"kind": "direção-x"})
		case 2:
			ans := q * (1 + 2*b)
			return calcBridgeProblem(o,
				fmt.Sprintf("A reta normal a \\(z=%d x^2+%d y^2\\) em \\((x,y)=(%d,%d)\\) é parametrizada com \\(t=0\\) no ponto da superfície. Qual é a sua coordenada y em \\(t=1\\)? (insira um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("A coordenada y é %d + (2 x %d x %d) = %d.", q, b, q, ans),
				map[string]string{"kind": "y-em-um"})
		default:
			z0 := a*p*p + b*q*q
			ans := z0 - 1
			return calcBridgeProblem(o,
				fmt.Sprintf("A reta normal a \\(z=%d x^2+%d y^2\\) em \\((x,y)=(%d,%d)\\) é parametrizada com \\(t=0\\) no ponto da superfície. Qual é a sua coordenada z em \\(t=1\\)? (insira um número)", a, b, p, q),
				strconv.Itoa(ans),
				fmt.Sprintf("A coordenada z é f(%d,%d) - 1 = %d - 1 = %d.", p, q, z0, ans),
				map[string]string{"kind": "z-em-um"})
		}
	}
}
