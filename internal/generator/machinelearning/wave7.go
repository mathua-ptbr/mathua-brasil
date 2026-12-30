package machinelearning

// Wave 7 machine learning, first batch: lasso regression and gradient
// boosting. Every answer is an integer computed from published facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave7(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ml.reg.lasso":              "lasso",
		"ml.tree.gradient_boosting": "gradient_boosting",
	} {
		reg.Register(id, &w7MLGen{kind: kind})
	}
}

type w7MLGen struct{ kind string }

func (g *w7MLGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "lasso":
		return w7Lasso(kp)
	case "gradient_boosting":
		return w7GradientBoosting(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7M(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w7MI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w7MR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w7Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w7Lasso(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		lambda := w7MR(2, 5)
		w1 := w7MR(-3, 3)
		w2 := w7MR(-3, 3)
		for w1 == 0 {
			w1 = w7MR(-3, 3)
		}
		f["lambda"] = strconv.Itoa(lambda)
		f["w1"] = strconv.Itoa(w1)
		f["w2"] = strconv.Itoa(w2)
		ans := lambda * (w7Abs(w1) + w7Abs(w2))
		return w7M(kp, fmt.Sprintf("Um modelo lasso tem penalidade \\(\\lambda=%d\\) e pesos \\(w_1=%d\\), \\(w_2=%d\\). Qual é a penalidade L1 \\(\\lambda(|w_1|+|w_2|)\\)?", lambda, w1, w2), strconv.Itoa(ans),
			"Some os pesos absolutos e multiplique por lambda.", f)
	case 2:
		c := w7MR(-6, 6)
		lambda := w7MR(1, 6)
		f["c"] = strconv.Itoa(c)
		f["lambda"] = strconv.Itoa(lambda)
		ans := c - lambda
		if c < 0 {
			ans = c + lambda
		}
		if w7Abs(c) <= lambda {
			ans = 0
		}
		return w7M(kp, fmt.Sprintf("Em um problema lasso unidimensional, a correlação de mínimos quadrados é %d e a penalidade é \\(\\lambda=%d\\). Qual é o coeficiente com limiar suave?", c, lambda), strconv.Itoa(ans),
			"O coeficiente lasso é o limiar suave \\(\\operatorname{sign}(c)\\max(|c|-\\lambda,0)\\).", f)
	default:
		x := w7MR(1, 4)
		w := w7MR(-3, 3)
		y := w7MR(0, 10)
		lambda := w7MR(1, 4)
		f["x"] = strconv.Itoa(x)
		f["w"] = strconv.Itoa(w)
		f["y"] = strconv.Itoa(y)
		f["lambda"] = strconv.Itoa(lambda)
		r := y - x*w
		ans := r*r + 2*lambda*w7Abs(w)
		return w7M(kp, fmt.Sprintf("Um lasso unidimensional tem \\(x=%d\\), peso \\(w=%d\\), alvo \\(y=%d\\) e penalidade \\(\\lambda=%d\\). Qual é o dobro do objetivo \\(\\tfrac12(y-xw)^2+\\lambda|w|\\)?", x, w, y, lambda), strconv.Itoa(ans),
			"O dobro do objetivo é \\((y-xw)^2+2\\lambda|w|\\).", f)
	}
}

func w7GradientBoosting(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		y := w7MR(5, 15)
		pred := w7MR(0, 5)
		f["y"] = strconv.Itoa(y)
		f["pred"] = strconv.Itoa(pred)
		return w7M(kp, fmt.Sprintf("Um modelo de gradient boosting prevê %d para um valor alvo %d. Qual é o resíduo \\(y-\\hat y\\)?", pred, y), strconv.Itoa(y-pred),
			"O resíduo é o alvo menos a previsão atual.", f)
	case 2:
		y := w7MR(6, 16)
		pred := w7MR(0, 5)
		den := 2 + rand.Intn(2) // 2 or 3
		for (y-pred)%den != 0 {
			y = w7MR(6, 16)
		}
		f["y"] = strconv.Itoa(y)
		f["pred"] = strconv.Itoa(pred)
		f["den"] = strconv.Itoa(den)
		res := y - pred
		ans := pred + res/den
		return w7M(kp, fmt.Sprintf("Um modelo de gradient boosting tem previsão %d, alvo %d e taxa de aprendizado \\(1/%d\\). Qual é a previsão atualizada após ajustar o resíduo exatamente?", pred, y, den), strconv.Itoa(ans),
			"Some o resíduo dividido pelo denominador da taxa de aprendizado.", f)
	default:
		base := w7MR(0, 5)
		r1 := w7MR(-4, 4)
		r2 := w7MR(-4, 4)
		if (r1+r2)%2 != 0 {
			r2++
		}
		f["base"] = strconv.Itoa(base)
		f["r1"] = strconv.Itoa(r1)
		f["r2"] = strconv.Itoa(r2)
		ans := base + (r1+r2)/2
		return w7M(kp, fmt.Sprintf("Um modelo de gradient boosting começa em %d. Duas árvores ajustam resíduos %d e %d com taxa de aprendizado \\(1/2\\). Qual é a previsão final?", base, r1, r2), strconv.Itoa(ans),
			"Some metade de cada resíduo à previsão base.", f)
	}
}
