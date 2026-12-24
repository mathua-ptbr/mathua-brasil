package precalculus

// Wave 25 precalculus: function analysis, exponential and logarithmic models,
// analytic geometry, trigonometry and sequences. Every family answers an
// integer and publishes the parameters it drew.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave25(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"precalc.func.domain":              "domain",
		"precalc.func.even_odd":            "parity",
		"precalc.func.monotonic":           "monotonic",
		"precalc.func.extrema":             "extrema",
		"precalc.func.end_behavior":        "end",
		"precalc.func.period":              "period",
		"precalc.func.inverse_graph":       "inverse",
		"precalc.func.sign_chart":          "signchart",
		"precalc.func.absolute":            "absolute",
		"precalc.exp.half_life":            "halflife",
		"precalc.exp.fitting":              "fitting",
		"precalc.exp.base_change":          "basechange",
		"precalc.exp.log_properties":       "logprops",
		"precalc.exp.richter":              "richter",
		"precalc.exp.ph":                   "ph",
		"precalc.exp.effective_rate":       "effective",
		"precalc.exp.inequality":           "expineq",
		"precalc.analytic.midpoint":        "midpoint",
		"precalc.analytic.slope":           "slope",
		"precalc.analytic.parallel":        "parallel",
		"precalc.analytic.line_forms":      "lineform",
		"precalc.analytic.point_line":      "pointline",
		"precalc.analytic.circle_complete": "circle",
		"precalc.trig.radians":             "radians",
		"precalc.trig.unit_circle":         "unitcircle",
		"precalc.trig.law_sines":           "sines",
		"precalc.trig.law_cosines":         "cosines",
		"precalc.trig.identities":          "identity",
		"precalc.trig.inverse":             "inverse_trig",
		"precalc.trig.graphs":              "triggraph",
		"precalc.trig.harmonic":            "harmonic",
		"precalc.seq.telescoping":          "telescoping",
		"precalc.seq.recurrence":           "recurrence",
		"precalc.seq.fibonacci":            "fibonacci",
		"precalc.seq.monotone":             "seqmonotone",
		"precalc.seq.geometric_mean":       "geomean",
		"precalc.seq.annuity":              "annuity",
		"precalc.seq.amortization":         "amortization",
		"precalc.seq.series_bound":         "seriesbound",
	} {
		reg.Register(id, &w25Gen{kind: kind})
	}
}

type w25Gen struct{ kind string }

func (g *w25Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "domain":
		return w25Domain(kp)
	case "parity":
		return w25Parity(kp)
	case "monotonic":
		return w25Monotonic(kp)
	case "extrema":
		return w25Extrema(kp)
	case "end":
		return w25End(kp)
	case "period":
		return w25Period(kp)
	case "inverse":
		return w25Inverse(kp)
	case "signchart":
		return w25SignChart(kp)
	case "absolute":
		return w25Absolute(kp)
	case "halflife":
		return w25HalfLife(kp)
	case "fitting":
		return w25Fitting(kp)
	case "basechange":
		return w25BaseChange(kp)
	case "logprops":
		return w25LogProps(kp)
	case "richter":
		return w25Richter(kp)
	case "ph":
		return w25PH(kp)
	case "effective":
		return w25Effective(kp)
	case "expineq":
		return w25ExpIneq(kp)
	case "midpoint":
		return w25Midpoint(kp)
	case "slope":
		return w25Slope(kp)
	case "parallel":
		return w25Parallel(kp)
	case "lineform":
		return w25LineForm(kp)
	case "pointline":
		return w25PointLine(kp)
	case "circle":
		return w25Circle(kp)
	case "radians":
		return w25Radians(kp)
	case "unitcircle":
		return w25UnitCircle(kp)
	case "sines":
		return w25Sines(kp)
	case "cosines":
		return w25Cosines(kp)
	case "identity":
		return w25Identity(kp)
	case "inverse_trig":
		return w25InverseTrig(kp)
	case "triggraph":
		return w25TrigGraph(kp)
	case "harmonic":
		return w25Harmonic(kp)
	case "telescoping":
		return w25Telescoping(kp)
	case "recurrence":
		return w25Recurrence(kp)
	case "fibonacci":
		return w25Fibonacci(kp)
	case "seqmonotone":
		return w25SeqMonotone(kp)
	case "geomean":
		return w25GeometricMean(kp)
	case "annuity":
		return w25Annuity(kp)
	case "amortization":
		return w25Amortization(kp)
	case "seriesbound":
		return w25SeriesBound(kp)
	}
	return w25P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w25N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w25P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w25I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w25Pow(b, e int) int {
	out := 1
	for i := 0; i < e; i++ {
		out *= b
	}
	return out
}

func w25Domain(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma função racional tem denominador (x-%d)(x+1). Quantos números reais são excluídos do seu domínio?", n), "2", "Cada fator linear contribui com um valor excluído.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma função raiz quadrada tem radicando x-%d. Qual é o menor inteiro do seu domínio?", n), strconv.Itoa(n), "O radicando deve ser não negativo.", f)
	case 3:
		return w25P(o, fmt.Sprintf("Um logaritmo tem argumento x-%d. Qual é o menor inteiro do seu domínio?", n), strconv.Itoa(n+1), "O argumento deve ser positivo.", f)
	}
	return w25P(o, fmt.Sprintf("Uma função racional tem denominador (x-%d)(x+1). Quantos números reais são excluídos do seu domínio?", n), "2", "Cada fator linear contribui com um valor excluído.", f)
}

func w25Parity(o int) generator.Problem {
	n := w25N(2, 60)
	m := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "m", m)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Classifique f(x)=x^%d quanto à paridade. Digite 1 quando a função for par e 0 quando for ímpar.", n), strconv.Itoa(1-n%2), "Uma potência é par exatamente quando seu expoente é par.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma função par é multiplicada por uma função ímpar. Se seus fatores de potência são x^%d e x^%d, digite 1 quando o produto for par e 0 quando for ímpar.", n, m), strconv.Itoa(1-(n+m)%2), "A paridade segue a paridade do expoente somado.", f)
	default:
		return w25P(o, fmt.Sprintf("O produto x^%d vezes x^%d tem expoente %d. Digite 1 quando esse expoente for par e 0 caso contrário.", n, m, n+m), strconv.Itoa(1-(n+m)%2), "Some os expoentes e teste a paridade.", f)
	}
}

func w25Monotonic(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma derivada muda de sinal em %d pontos distintos e está definida em todos os outros. Quantos intervalos de monotonicidade a função tem?", n), strconv.Itoa(n+1), "n mudanças de sinal dividem a reta em n+1 intervalos.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma função cresce até x=%d e decresce depois. Quantos pontos de virada ela tem?", n), "1", "Uma mudança de direção dá um ponto de virada.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma derivada é positiva em %d intervalos separados. Em quantos intervalos a função é crescente?", n), strconv.Itoa(n), "Um intervalo por trecho positivo.", f)
	}
}

func w25Extrema(o int) generator.Problem {
	n := w25N(3, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um polinômio de grau %d tem no máximo quantos extremos locais?", n), strconv.Itoa(n-1), "Um polinômio de grau n tem no máximo n-1 pontos de virada.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A derivada de um polinômio de grau %d é um polinômio de que grau?", n), strconv.Itoa(n-1), "A diferenciação diminui o grau em uma unidade.", f)
	default:
		return w25P(o, fmt.Sprintf("Um polinômio de grau %d tem no máximo quantos pontos críticos?", n), strconv.Itoa(n-1), "Os pontos críticos resolvem uma equação de grau n-1.", f)
	}
}

func w25End(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um polinômio tem grau %d. Digite 1 quando ambas as extremidades sobem e 0 quando elas caem em direções opostas.", n), strconv.Itoa((n+1)%2), "Grau par concorda em ambas as extremidades.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um polinômio tem grau %d com coeficiente líder positivo. Digite 1 quando a extremidade direita sobe e 0 caso contrário.", n), "1", "Um coeficiente líder positivo faz a extremidade direita subir.", f)
	default:
		return w25P(o, fmt.Sprintf("Um polinômio tem grau %d. Quantos comportamentos de extremidade seu gráfico tem?", n), "2", "Há uma extremidade esquerda e uma extremidade direita.", f)
	}
}

func w25Period(o int) generator.Problem {
	b := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "b", b)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A função sin(%d x) tem período 2 pi dividido por qual número?", b), strconv.Itoa(b), "O período é 2 pi sobre a frequência.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Quantos períodos completos de sin(%d x) cabem em um intervalo de comprimento 2 pi?", b), strconv.Itoa(b), "Cada período tem comprimento 2 pi sobre b.", f)
	default:
		return w25P(o, fmt.Sprintf("A função cos(%d x) completa quantos ciclos em 2 pi?", b), strconv.Itoa(b), "A frequência conta ciclos por 2 pi.", f)
	}
}

func w25Inverse(o int) generator.Problem {
	a := w25N(1, 30)
	b := w25N(1, 30)
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("O ponto (%d,%d) pertence a uma função injetora. Qual é a coordenada x do ponto correspondente na sua inversa?", a, b), strconv.Itoa(b), "A inversão troca as coordenadas.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma reta tem coeficiente angular %d sobre %d. Qual é o numerador do coeficiente angular de sua inversa, antes da simplificação?", b, a), strconv.Itoa(a), "O coeficiente angular da inversa é o recíproco.", f)
	default:
		return w25P(o, fmt.Sprintf("O gráfico de uma função contém %d pontos. Quantos pontos contém o gráfico de sua inversa?", n), strconv.Itoa(n), "A inversão troca cada ponto.", f)
	}
}

func w25SignChart(o int) generator.Problem {
	n := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma função contínua tem %d zeros reais distintos. Em quantos intervalos os zeros dividem a reta numérica?", n), strconv.Itoa(n+1), "n pontos dividem uma reta em n+1 intervalos.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um quadro de sinais tem %d intervalos. Quantos sinais possíveis cada intervalo pode assumir?", n), "2", "Um sinal é positivo ou negativo.", f)
	default:
		return w25P(o, fmt.Sprintf("Um polinômio fatorado tem %d fatores lineares distintos. Quantos zeros ele tem?", n), strconv.Itoa(n), "Cada fator fornece um zero.", f)
	}
}

func w25Absolute(o int) generator.Problem {
	a := w25N(1, 60)
	n := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A equação |x-%d|=c com c positivo tem quantas soluções?", a), "2", "O valor absoluto se divide em dois casos.", f)
	case 2:
		return w25P(o, fmt.Sprintf("O gráfico de |x-%d| tem seu vértice em qual coordenada x?", a), strconv.Itoa(a), "O vértice fica onde a expressão é zero.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma soma de %d termos de valor absoluto pode mudar de coeficiente angular em quantos pontos, no máximo?", n), strconv.Itoa(n), "Cada termo contribui com um vértice.", f)
	}
}

func w25HalfLife(o int) generator.Problem {
	k := w25N(1, 20)
	f := map[string]string{}
	w25I(f, "k", k)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma substância passou por %d meias-vidas. Qual é o denominador da fração restante?", k), strconv.Itoa(w25Pow(2, k)), "Cada meia-vida dobra o denominador.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Após %d reduções pela metade, a fração restante é 1 sobre 2 elevado a qual potência?", k), strconv.Itoa(k), "O expoente conta as reduções pela metade.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma amostra mantém 1 sobre 2 elevado a %d após %d meias-vidas. Qual é o numerador da fração restante?", k, k), "1", "O numerador permanece um.", f)
	}
}

func w25Fitting(o int) generator.Problem {
	b := w25N(2, 12)
	k := w25N(1, 12)
	f := map[string]string{}
	w25I(f, "b", b)
	w25I(f, "k", k)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um modelo exponencial multiplica por uma constante a cada passo. Após %d passos, o valor foi multiplicado por 2 elevado a qual potência?", k), strconv.Itoa(k), "Cada passo adiciona um ao expoente.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um modelo multiplica por %d a cada passo. Após %d passos, o multiplicador é %d elevado a qual potência?", b, k, b), strconv.Itoa(k), "O expoente conta os passos.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma quantidade dobra %d vezes. Por qual fator ela cresceu?", k), strconv.Itoa(w25Pow(2, k)), "Dobrar k vezes dá 2^k.", f)
	}
}

func w25BaseChange(o int) generator.Problem {
	b := w25N(2, 20)
	k := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "b", b)
	w25I(f, "k", k)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Qual é o log de base %d de %d elevado a %d?", b, b, k), strconv.Itoa(k), "Um logaritmo retorna o expoente.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Mudar o log de base %d para logaritmos naturais divide por ln de qual número?", b), strconv.Itoa(b), "A fórmula de mudança de base divide pelo logaritmo da nova base.", f)
	default:
		return w25P(o, fmt.Sprintf("A expressão log de base %d de %d elevado a %d é igual a qual inteiro?", b, b, k), strconv.Itoa(k), "O expoente é a resposta.", f)
	}
}

func w25LogProps(o int) generator.Problem {
	n := w25N(2, 60)
	k := w25N(2, 30)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "k", k)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um produto tem %d fatores. Em quantos termos de logaritmo a regra do produto o divide?", n), strconv.Itoa(n), "Um termo por fator.", f)
	case 2:
		return w25P(o, fmt.Sprintf("O logaritmo de x elevado a %d move o expoente para um coeficiente de qual valor?", k), strconv.Itoa(k), "A regra da potência traz o expoente para baixo.", f)
	default:
		return w25P(o, fmt.Sprintf("Um quociente de duas potências é expandido. O expoente %d aparece com qual sinal na frente do logaritmo do denominador?", k), strconv.Itoa(k), "A divisão subtrai o logaritmo.", f)
	}
}

func w25Richter(o int) generator.Problem {
	m := w25N(1, 9)
	r := w25N(0, m-1)
	d := w25N(1, 40)
	stations := w25N(2, 40)
	f := map[string]string{}
	w25I(f, "m", m)
	w25I(f, "r", r)
	w25I(f, "d", d)
	w25I(f, "stations", stations)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um terremoto de magnitude %d é comparado com um terremoto de magnitude %d. As amplitudes diferem por um fator de dez elevado a qual potência?", m, r), strconv.Itoa(m-r), "Subtraia as magnitudes.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um terremoto de magnitude %d é registrado em %d estações, cada uma com fator de amplitude dez elevado a qual potência?", m, stations), strconv.Itoa(m), "A escala é logarítmica na amplitude.", f)
	default:
		return w25P(o, fmt.Sprintf("Dois terremotos diferem em %d unidades de magnitude. As amplitudes diferem por um fator de dez elevado a qual potência?", d), strconv.Itoa(d), "As diferenças de magnitude somam no expoente.", f)
	}
}
func w25PH(o int) generator.Problem {
	p := w25N(1, 14)
	f := map[string]string{}
	w25I(f, "p", p)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma solução tem pH %d. A concentração de íons hidrogênio é dez elevado a qual potência negativa?", p), strconv.Itoa(p), "O pH é o logaritmo negativo da concentração.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma concentração de dez elevado a menos %d tem qual pH?", p), strconv.Itoa(p), "Tome o logaritmo negativo.", f)
	default:
		d := w25N(1, 60)
		w25I(f, "d", d)
		return w25P(o, fmt.Sprintf("Uma variação de pH de %d unidades multiplica a concentração por dez elevado a qual potência?", d), strconv.Itoa(d), "Cada unidade de pH é um fator de dez.", f)
	}
}

func w25Effective(o int) generator.Problem {
	n := w25N(2, 60)
	r := w25N(1, 9)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "r", r)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Os juros são capitalizados %d vezes por ano. Quantos períodos de capitalização ocorrem em um ano?", n), strconv.Itoa(n), "Um período por capitalização.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma taxa anual de %d por cento é dividida entre %d períodos de capitalização. Qual é o denominador da taxa por período?", r, n), strconv.Itoa(n), "Divida a taxa anual pelo número de períodos.", f)
	default:
		return w25P(o, fmt.Sprintf("Capitalizar %d vezes por ano eleva o fator de crescimento a qual expoente?", n), strconv.Itoa(n), "O fator é elevado ao número de períodos.", f)
	}
}

func w25ExpIneq(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma inequação exponencial de base 2 e expoente %d é resolvida. O sentido da inequação se inverte quando ambos os lados são divididos por um número positivo? Digite 1 para sim.", n), "0", "Dividir por um número positivo preserva o sentido.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma inequação tem base um meio e expoente %d. Digite 1 quando o sentido se inverte porque a base é menor que um.", n), "1", "Uma base menor que um inverte a inequação.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma exponencial de base %d é crescente. Quantas vezes seu gráfico cruza uma reta horizontal?", n), "1", "Uma exponencial crescente cruza uma vez.", f)
	}
}

func w25Midpoint(o int) generator.Problem {
	a := w25N(1, 60)
	b := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um segmento tem extremidades com coordenadas x %d e %d. Qual é a soma das coordenadas antes de dividir por dois?", a, b), strconv.Itoa(a+b), "O ponto médio faz a média das coordenadas.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A fórmula do ponto médio divide a soma das coordenadas x %d e %d por qual número?", a, b), "2", "Um ponto médio é a média de dois valores.", f)
	default:
		return w25P(o, fmt.Sprintf("Um segmento tem extremidades %d e %d em uma reta numérica. Qual é o dobro do ponto médio?", a, b), strconv.Itoa(a+b), "O dobro do ponto médio é a soma.", f)
	}
}

func w25Slope(o int) generator.Problem {
	rise := w25N(1, 60)
	run := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "rise", rise)
	w25I(f, "run", run)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma reta sobe %d unidades em um avanço de %d unidades. Qual é o numerador de seu coeficiente angular?", rise, run), strconv.Itoa(rise), "O coeficiente angular é a variação vertical sobre a variação horizontal.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma reta sobe %d unidades em um avanço de %d unidades. Qual é o denominador de seu coeficiente angular?", rise, run), strconv.Itoa(run), "O coeficiente angular é a variação vertical sobre a variação horizontal.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma reta horizontal cobre um avanço de %d unidades. Qual é o seu coeficiente angular multiplicado pelo avanço?", run), "0", "Uma reta horizontal tem coeficiente angular zero.", f)
	}
}

func w25Parallel(o int) generator.Problem {
	m := w25N(2, 60)
	b := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "m", m)
	w25I(f, "b", b)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma reta tem coeficiente angular %d. Qual é o produto de seu coeficiente angular e o coeficiente angular de uma reta perpendicular?", m), "-1", "Coeficientes angulares perpendiculares multiplicam-se por menos um.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma reta tem coeficiente angular %d. Uma reta perpendicular tem coeficiente angular menos um sobre %d. Qual é o numerador desse coeficiente angular?", m, m), "-1", "O recíproco negativo tem numerador menos um.", f)
	default:
		return w25P(o, fmt.Sprintf("Duas retas paralelas têm coeficientes angulares %d e %d. Qual é a diferença entre seus coeficientes angulares?", m, b), "0", "Retas paralelas têm coeficientes angulares iguais.", f)
	}
}

func w25LineForm(o int) generator.Problem {
	m := w25N(2, 60)
	b := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "m", m)
	w25I(f, "b", b)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma reta y=%dx+%d é reescrita na forma geral. Quantos termos variáveis a equação tem?", m, b), "2", "Uma equação linear tem um termo em x e um termo em y.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma reta y=%dx+%d cruza o eixo y em qual valor?", m, b), strconv.Itoa(b), "O intercepto é o termo constante.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma reta y=%dx+%d tem coeficiente angular %d. Qual é o produto do seu coeficiente angular pelo seu intercepto em y dividido por %d?", m, b, m, m), strconv.Itoa(b), "O coeficiente angular vezes o intercepto dividido pelo coeficiente angular é o intercepto.", f)
	}
}

func w25PointLine(o int) generator.Problem {
	a := w25N(1, 12)
	b := w25N(1, 12)
	d := w25N(1, 60)
	x0 := w25N(0, 20)
	y0 := w25N(0, 20)
	c := d*w25Pow(a*a+b*b, 1) - a*x0 - b*y0
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	w25I(f, "d", d)
	w25I(f, "c", c)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A distância de (0,0) à reta %dx+%dy+%d=0 é igual a uma constante vezes a raiz quadrada de %d. Qual é essa constante?", a, b, c, a*a+b*b), strconv.Itoa(d), "O numerador é a constante vezes a raiz.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A reta %dx+%dy+%d=0 tem forma de distância com denominador igual à raiz quadrada de qual número?", a, b, c), strconv.Itoa(a*a+b*b), "O denominador é a norma do vetor normal.", f)
	default:
		return w25P(o, fmt.Sprintf("O vetor normal (%d,%d) tem comprimento ao quadrado igual a qual valor?", a, b), strconv.Itoa(a*a+b*b), "Eleve ao quadrado e some as componentes.", f)
	}
}

func w25Circle(o int) generator.Problem {
	h := w25N(1, 30)
	k := w25N(1, 30)
	r := w25N(1, 30)
	f := map[string]string{}
	w25I(f, "h", h)
	w25I(f, "k", k)
	w25I(f, "r", r)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma circunferência tem equação (x-%d)^2+(y-%d)^2=%d. Qual é a soma das coordenadas do centro?", h, k, r*r), strconv.Itoa(h+k), "O centro é (h,k).", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma circunferência tem equação (x-%d)^2+(y-%d)^2=%d. Qual é o quadrado do seu raio?", h, k, r*r), strconv.Itoa(r*r), "O lado direito é r ao quadrado.", f)
	default:
		return w25P(o, fmt.Sprintf("Completando quadrados, obtém-se (x-%d)^2+(y-%d)^2=%d. Qual é o raio?", h, k, r*r), strconv.Itoa(r), "Tire a raiz quadrada.", f)
	}
}

func w25Radians(o int) generator.Problem {
	d := 15 * w25N(1, 12)
	f := map[string]string{}
	w25I(f, "d", d)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Converta %d graus para radianos. Qual é o numerador sobre 180?", d), strconv.Itoa(d), "Graus vezes pi sobre 180.", f)
	case 2:
		return w25P(o, fmt.Sprintf("%d graus é %d pi sobre qual número?", d, d), "180", "A conversão divide por 180.", f)
	default:
		return w25P(o, fmt.Sprintf("Um ângulo de %d graus é quantas vezes 15 graus?", d), strconv.Itoa(d/15), "Divida por 15.", f)
	}
}

func w25UnitCircle(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Para %d pontos no círculo trigonométrico, a identidade cosseno ao quadrado mais seno ao quadrado é igual a qual valor?", n), "1", "O ponto está no círculo trigonométrico.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um ponto do círculo trigonométrico é amostrado em %d ângulos e refletido em relação ao eixo x. O seno muda de sinal, resultando em quantos sinais possíveis para o seno no total?", n), "2", "O seno é positivo ou negativo.", f)
	default:
		return w25P(o, fmt.Sprintf("Um ponto em cada um de %d ângulos no círculo trigonométrico tem coordenadas (cos theta, sin theta). Quantas coordenadas cada ponto tem?", n), "2", "Um ponto no plano tem duas coordenadas.", f)
	}
}

func w25Sines(o int) generator.Problem {
	r := w25N(1, 60)
	a := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "r", r)
	w25I(f, "a", a)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A lei estendida dos senos escreve a sobre sen A como duas vezes o raio da circunferência circunscrita. Para raio %d, qual é essa razão?", r), strconv.Itoa(2*r), "A razão é igual a 2R.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um lado de comprimento %d é oposto ao ângulo A em um triângulo com raio da circunferência circunscrita %d. Qual é o coeficiente de 2 na razão?", a, r), "1", "A razão é 2R, então o coeficiente é um.", f)
	default:
		return w25P(o, fmt.Sprintf("Em um triângulo com raio da circunferência circunscrita %d, a razão a sobre sen A é igual a qual número inteiro?", r), strconv.Itoa(2*r), "A razão é o diâmetro.", f)
	}
}

func w25Cosines(o int) generator.Problem {
	a := w25N(1, 60)
	b := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Para um triângulo retângulo com catetos %d e %d, qual é o quadrado da hipotenusa?", a, b), strconv.Itoa(a*a+b*b), "A lei dos cossenos se reduz ao teorema de Pitágoras.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A lei dos cossenos para um triângulo com lado %d subtrai um termo com coeficiente igual a que número vezes ab cos C?", a), "2", "O termo subtraído é 2ab cos C.", f)
	default:
		return w25P(o, fmt.Sprintf("Para um triângulo retângulo com catetos %d e %d, a hipotenusa ao quadrado é %d. Qual é o coeficiente do termo cruzado na expansão?", a, b, a*a+b*b), "0", "Um ângulo reto tem cosseno zero.", f)
	}
}

func w25Identity(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A identidade 1 mais tangente ao quadrado de teta é igual a secante ao quadrado de teta vale para %d ângulos. Que constante aparece no lado esquerdo?", n), "1", "A identidade pitagórica começa com um.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Para %d ângulos, dividir a identidade pitagórica por cosseno ao quadrado, por seno ao quadrado e por um dá quantas identidades relacionadas?", n), "3", "Cada divisão dá uma identidade.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma identidade é testada em %d ângulos. Quantos deles podem falhar?", n), "0", "Uma identidade vale para todo ângulo em seu domínio.", f)
	}
}

func w25InverseTrig(o int) generator.Problem {
	n := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Avaliado em %d ângulos de entrada, o valor principal de arcsin(1) é pi sobre que número?", n), "2", "O seno atinge um em pi sobre dois.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Avaliado em %d ângulos de entrada, o valor principal de arccos(1) é pi sobre que número?", n), "1", "O cosseno atinge um em zero.", f)
	default:
		return w25P(o, fmt.Sprintf("O contradomínio de arctan tem %d assíntotas horizontais. Quantas?", n), "2", "O contradomínio é limitado por dois limites.", f)
	}
}

func w25TrigGraph(o int) generator.Problem {
	a := w25N(1, 20)
	b := w25N(1, 20)
	d := w25N(0, 20)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	w25I(f, "d", d)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("O gráfico de y=%d sin(%dx)+%d tem qual amplitude?", a, b, d), strconv.Itoa(a), "A amplitude é o coeficiente do seno.", f)
	case 2:
		return w25P(o, fmt.Sprintf("O gráfico de y=%d sin(%dx)+%d completa %d ciclos ao longo de 2 pi. Qual é a frequência?", a, b, d, b), strconv.Itoa(b), "A frequência é o coeficiente de x.", f)
	default:
		return w25P(o, fmt.Sprintf("O gráfico de y=%d sin(%dx)+%d é deslocado verticalmente em qual valor?", a, b, d), strconv.Itoa(d), "O termo constante desloca o gráfico.", f)
	}
}

func w25Harmonic(o int) generator.Problem {
	w := w25N(1, 30)
	a := w25N(1, 20)
	f := map[string]string{}
	w25I(f, "w", w)
	w25I(f, "a", a)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um oscilador harmônico tem deslocamento %d cos(%d t). Qual é sua frequência angular?", a, w), strconv.Itoa(w), "A frequência angular multiplica t.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um oscilador harmônico tem período 2 pi sobre %d. Qual é o numerador do período?", w), "2", "O período é 2 pi sobre a frequência.", f)
	default:
		return w25P(o, fmt.Sprintf("Um oscilador harmônico completa %d ciclos por 2 pi. Quantos ciclos por 2 pi?", w), strconv.Itoa(w), "A frequência conta os ciclos.", f)
	}
}

func w25Telescoping(o int) generator.Problem {
	n := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A soma telescópica de k=1 até %d de 1/(k(k+1)) é igual a %d dividido por que número?", n, n), strconv.Itoa(n+1), "A soma se reduz a n sobre n+1.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A soma telescópica de k=1 até %d de 1/(k(k+1)) tem qual numerador sobre %d?", n, n+1), strconv.Itoa(n), "O numerador é n.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma soma telescópica tem %d termos que se cancelam em pares. Quantos termos sobrevivem nas extremidades?", n), "2", "Apenas o primeiro e o último sobrevivem.", f)
	}
}

func w25Recurrence(o int) generator.Problem {
	r := w25N(2, 20)
	c := w25N(1, 30)
	n := w25N(1, 30)
	f := map[string]string{}
	w25I(f, "r", r)
	w25I(f, "c", c)
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma recorrência de primeira ordem multiplica o termo anterior por %d. Qual é o multiplicador?", r), strconv.Itoa(r), "O multiplicador é o coeficiente.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma recorrência de primeira ordem a(n+1)=%d a(n)+%d tem qual termo constante?", r, c), strconv.Itoa(c), "A constante é adicionada a cada passo.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma recorrência começa no termo 1 e é iterada %d vezes. Quantos termos são gerados após o início?", n), strconv.Itoa(n), "Um termo por iteração.", f)
	}
}

func w25Fibonacci(o int) generator.Problem {
	n := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Em uma sequência de Fibonacci de %d termos, cada termo após o segundo é a soma de quantos termos anteriores?", n), "2", "F(n)=F(n-1)+F(n-2).", f)
	case 2:
		return w25P(o, fmt.Sprintf("A soma dos primeiros %d números de Fibonacci é igual a F(%d) menos qual constante?", n, n+2), "1", "A soma é uma unidade menor que um termo posterior.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma sequência do tipo Fibonacci tem %d termos iniciais antes de a recorrência começar. Quantos valores iniciais são necessários?", n), "2", "Dois valores iniciais determinam a sequência.", f)
	}
}

func w25SeqMonotone(o int) generator.Problem {
	n := w25N(1, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma sequência tem diferença a(n+1)-a(n)=%d. Digite 1 quando ela for crescente.", n), "1", "Uma diferença positiva significa crescente.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma sequência aumenta %d a cada passo. Quantos passos são necessários para subir %d?", n, n), "1", "Um passo adiciona todo o incremento.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma sequência monótona tem %d termos. Quantas vezes ela pode mudar de direção?", n), "0", "Monótona significa que não há mudança de direção.", f)
	}
}

func w25GeometricMean(o int) generator.Problem {
	a := w25N(1, 12)
	b := w25N(1, 12)
	n := w25N(2, 30)
	f := map[string]string{}
	w25I(f, "a", a)
	w25I(f, "b", b)
	w25I(f, "n", n)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("A média geométrica de %d e %d é a raiz quadrada de qual número?", a*a, b*b), strconv.Itoa(a*a*b*b), "A média é a raiz quadrada do produto.", f)
	case 2:
		return w25P(o, fmt.Sprintf("A média geométrica de %d e %d é a raiz quadrada de %d. Qual é a média?", a*a, b*b, a*a*b*b), strconv.Itoa(a*b), "Tire a raiz quadrada.", f)
	default:
		return w25P(o, fmt.Sprintf("A média geométrica de %d números é o produto deles elevado ao expoente recíproco. Quantos fatores entram no produto?", n), strconv.Itoa(n), "Um fator por número.", f)
	}
}

func w25Annuity(o int) generator.Problem {
	n := w25N(2, 60)
	r := w25N(1, 9)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "r", r)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Uma anuidade faz %d pagamentos iguais. Quantos pagamentos são somados?", n), strconv.Itoa(n), "Um pagamento por período.", f)
	case 2:
		return w25P(o, fmt.Sprintf("O fator de valor futuro para %d períodos eleva (1+r) a qual expoente?", n), strconv.Itoa(n), "O crescimento composto eleva ao número de períodos.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma anuidade paga %d vezes por ano durante um ano. Quantos pagamentos são feitos?", n), strconv.Itoa(n), "Um pagamento por período.", f)
	}
}

func w25Amortization(o int) generator.Problem {
	n := w25N(2, 60)
	m := w25N(1, 12)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "m", m)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um empréstimo dura %d anos. Quantos pagamentos anuais ele faz?", n), strconv.Itoa(n), "Um pagamento por ano.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Um empréstimo é pago mensalmente durante %d anos. Quantos meses de pagamentos há?", n), strconv.Itoa(12*n), "Doze meses por ano.", f)
	default:
		return w25P(o, fmt.Sprintf("Um empréstimo tem %d pagamentos por ano durante %d anos. Quantos pagamentos no total?", m, n), strconv.Itoa(m*n), "Multiplique os pagamentos por ano pelos anos.", f)
	}
}

func w25SeriesBound(o int) generator.Problem {
	n := w25N(1, 60)
	r := w25N(2, 60)
	f := map[string]string{}
	w25I(f, "n", n)
	w25I(f, "r", r)
	switch o {
	case 1:
		return w25P(o, fmt.Sprintf("Um limitante de cauda geométrica tem razão 1/%d elevada a %d. Qual é o expoente?", r, n), strconv.Itoa(n), "O expoente conta os termos já somados.", f)
	case 2:
		return w25P(o, fmt.Sprintf("Uma série geométrica tem razão 1/%d. Qual é o denominador 1-r escrito como numerador de fração sobre %d?", r, r), strconv.Itoa(r-1), "1 menos 1/r é igual a (r-1)/r.", f)
	default:
		return w25P(o, fmt.Sprintf("Uma cauda geométrica começa após %d termos. Quantos termos foram somados antes da cauda?", n), strconv.Itoa(n), "A cauda começa no próximo termo.", f)
	}
}
