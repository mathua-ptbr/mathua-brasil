package machinelearning

// Wave 10 machine learning, part two. Every branch publishes a, b, c and answer.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave10Rest(reg *generator.Registry) {
	reg.Register("ml.optim.rmsprop", &w10gRMSPropGen{})
	reg.Register("ml.optim.adamw", &w10gAdamWGen{})
	reg.Register("ml.ensemble.stacking", &w10gStackingGen{})
	reg.Register("ml.ensemble.voting", &w10gVotingGen{})
	reg.Register("ml.unsupervised.spectral", &w10gSpectralGen{})
	reg.Register("ml.loss.hinge", &w10gHingeGen{})
	reg.Register("ml.loss.huber", &w10gHuberGen{})
}

func w10gP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10gI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w10gF(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

type w10gRMSPropGen struct{}

func (g *w10gRMSPropGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	g1 := 2 * (1 + rand.Intn(4))
	g2 := 2 * (1 + rand.Intn(4))
	eta := 1 + rand.Intn(5)
	v1 := 0.5 * float64(g1*g1)
	v2 := 0.5*float64(g2*g2) + 0.5*v1
	u1 := float64(eta*g1) / math.Sqrt(v1)
	u2 := float64(eta*g2) / math.Sqrt(v2)
	facts := map[string]string{}
	w10gI(facts, "a", g1)
	w10gI(facts, "b", g2)
	w10gI(facts, "c", eta)
	facts["v1"] = w10gF(v1)
	facts["v2"] = w10gF(v2)
	facts["u1"] = w10gF(u1)
	facts["u2"] = w10gF(u2)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("O RMSProp tem taxa de aprendizado %d, decaimento 0.5, acumulador inicial zero e primeiro gradiente %d. Qual é o tamanho da primeira atualização?", eta, g1), w10gF(u1), fmt.Sprintf("O acumulador é %s e sua raiz quadrada é %.3f. A atualização é %d x %d / %.3f = %s.", w10gF(v1), math.Sqrt(v1), eta, g1, math.Sqrt(v1), w10gF(u1)), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Uma execução do RMSProp tem decaimento 0.5, primeiro gradiente %d e segundo gradiente %d. Qual é o acumulador após o segundo passo?", g1, g2), w10gF(v2), fmt.Sprintf("Atualize a média com decaimento: 0.5 x %d^2 + 0.5 x %s = %s.", g2, w10gF(v1), w10gF(v2)), facts)
	default:
		return w10gP(o, fmt.Sprintf("Uma execução do RMSProp tem primeira atualização %s e segunda atualização %s. Quanto menor é a segunda atualização?", w10gF(u1), w10gF(u2)), w10gF(u1-u2), fmt.Sprintf("Subtraia: %s - %s = %s.", w10gF(u1), w10gF(u2), w10gF(u1-u2)), facts)
	}
}

type w10gAdamWGen struct{}

func (g *w10gAdamWGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	w0 := 100 * (1 + rand.Intn(3))
	eta := 1 + rand.Intn(5)
	lambda := 1 + rand.Intn(10)
	grad := 1 + rand.Intn(5)
	decay := w0 * eta * lambda / 100
	adaptive := eta * grad
	newW := w0 - adaptive - decay
	facts := map[string]string{}
	w10gI(facts, "a", w0)
	w10gI(facts, "b", eta)
	w10gI(facts, "c", lambda)
	w10gI(facts, "decay", decay)
	w10gI(facts, "adaptive", adaptive)
	w10gI(facts, "new", newW)
	w10gI(facts, "grad", grad)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("AdamW tem peso w = %d, taxa de aprendizado %d e decaimento de peso %d%%. Qual é o termo de decaimento de peso desacoplado?", w0, eta, lambda), strconv.Itoa(decay), fmt.Sprintf("Multiplique w pela taxa de aprendizado e pela taxa de decaimento: %d x %d x %d/100 = %d.", w0, eta, lambda, decay), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um passo do AdamW tem taxa de aprendizado %d e termo de gradiente adaptativo %d. Qual é a atualização adaptativa do Adam antes do decaimento de peso?", eta, grad), strconv.Itoa(adaptive), fmt.Sprintf("Multiplique a taxa de aprendizado pelo termo adaptativo: %d x %d = %d.", eta, grad, adaptive), facts)
	default:
		return w10gP(o, fmt.Sprintf("O AdamW começa em w = %d com taxa de aprendizado %d, termo adaptativo %d e decaimento de peso %d%%. Qual é o novo peso?", w0, eta, grad, lambda), strconv.Itoa(newW), fmt.Sprintf("Subtraia o passo adaptativo %d e o termo de decaimento %d: %d - %d - %d = %d.", adaptive, decay, w0, adaptive, decay, newW), facts)
	}
}

type w10gStackingGen struct{}

func (g *w10gStackingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	p1, p2 := rand.Intn(11), rand.Intn(11)
	w1, w2 := 1+rand.Intn(5), 1+rand.Intn(5)
	b := rand.Intn(6)
	meta := w1*p1 + w2*p2 + b
	target := rand.Intn(11)
	e1 := p1 - target
	if e1 < 0 {
		e1 = -e1
	}
	e2 := p2 - target
	if e2 < 0 {
		e2 = -e2
	}
	if e1 == e2 {
		target++
		e1 = p1 - target
		if e1 < 0 {
			e1 = -e1
		}
		e2 = p2 - target
		if e2 < 0 {
			e2 = -e2
		}
	}
	facts := map[string]string{}
	w10gI(facts, "a", p1)
	w10gI(facts, "b", p2)
	w10gI(facts, "c", meta)
	facts["w1"] = strconv.Itoa(w1)
	facts["w2"] = strconv.Itoa(w2)
	facts["bias"] = strconv.Itoa(b)
	facts["target"] = strconv.Itoa(target)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um ensemble de empilhamento tem previsões base %d e %d, meta-pesos %d e %d e viés %d. Qual é a meta-característica?", p1, p2, w1, w2, b), strconv.Itoa(meta), fmt.Sprintf("Combine as previsões ponderadas: %d x %d + %d x %d + %d = %d.", w1, p1, w2, p2, b, meta), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um ensemble de empilhamento tem previsões base %d e %d, meta-pesos %d e %d e viés %d. Qual é a meta-previsão menos a primeira previsão base?", p1, p2, w1, w2, b), strconv.Itoa(meta-p1), fmt.Sprintf("A meta-previsão é %d, então a diferença é %d - %d = %d.", meta, meta, p1, meta-p1), facts)
	default:
		e1 := p1 - target
		if e1 < 0 {
			e1 = -e1
		}
		e2 := p2 - target
		if e2 < 0 {
			e2 = -e2
		}
		better := 1
		if e2 < e1 {
			better = 2
		}
		return w10gP(o, fmt.Sprintf("Com alvo %d, o modelo base 1 prevê %d e o modelo base 2 prevê %d. Qual modelo tem o menor erro absoluto (1 ou 2)?", target, p1, p2), strconv.Itoa(better), fmt.Sprintf("Os erros absolutos são %d e %d, então o modelo %d está mais próximo.", e1, e2, better), facts)
	}
}

type w10gVotingGen struct{}

func (g *w10gVotingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	votes := make([]int, 5)
	ones := 0
	for i := range votes {
		votes[i] = rand.Intn(2)
		ones += votes[i]
	}
	if ones == 0 || ones == 5 {
		ones = 3
		votes = []int{1, 1, 1, 0, 0}
	}
	zeros := 5 - ones
	majority := 1
	if zeros > ones {
		majority = 0
	}
	margin := ones - zeros
	if margin < 0 {
		margin = -margin
	}
	facts := map[string]string{}
	w10gI(facts, "a", ones)
	w10gI(facts, "b", zeros)
	w10gI(facts, "c", margin)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Cinco classificadores votam %v. Quantos votos o rótulo 1 recebe?", votes), strconv.Itoa(ones), fmt.Sprintf("Conte os votos iguais a 1: %d.", ones), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Cinco classificadores votam %v. Qual é o rótulo majoritário (0 ou 1)?", votes), strconv.Itoa(majority), fmt.Sprintf("O rótulo 1 tem %d votos e o rótulo 0 tem %d, então a maioria é %d.", ones, zeros, majority), facts)
	default:
		hi, lo := ones, zeros
		if lo > hi {
			hi, lo = lo, hi
		}
		return w10gP(o, fmt.Sprintf("Cinco classificadores votam %v. Qual é a margem de vitória em votos?", votes), strconv.Itoa(margin), fmt.Sprintf("A margem é %d - %d = %d.", hi, lo, margin), facts)
	}
}

type w10gSpectralGen struct{}

func (g *w10gSpectralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	vals := make([]int, 4)
	for i := range vals {
		v := 1 + rand.Intn(4)
		if rand.Intn(2) == 0 {
			v = -v
		}
		vals[i] = v
	}
	if vals[0] < 0 && vals[1] < 0 && vals[2] < 0 && vals[3] < 0 {
		vals[0] = -vals[0]
	}
	if vals[0] > 0 && vals[1] > 0 && vals[2] > 0 && vals[3] > 0 {
		vals[0] = -vals[0]
	}
	// Path 0-1-2-3; a sign split crosses the middle edge when the first two are negative.
	negative := 0
	for _, v := range vals {
		if v < 0 {
			negative++
		}
	}
	cross := 0
	for i := 0; i < len(vals)-1; i++ {
		if (vals[i] < 0) != (vals[i+1] < 0) {
			cross++
		}
	}
	node := rand.Intn(4)
	cluster := 1
	if vals[node] > 0 {
		cluster = 2
	}
	facts := map[string]string{}
	w10gI(facts, "a", negative)
	w10gI(facts, "b", cross)
	w10gI(facts, "c", cluster)
	facts["vals"] = fmt.Sprintf("%d,%d,%d,%d", vals[0], vals[1], vals[2], vals[3])
	w10gI(facts, "node", node)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um vetor de Fiedler é (%d, %d, %d, %d). Quantas entradas são negativas?", vals[0], vals[1], vals[2], vals[3]), strconv.Itoa(negative), fmt.Sprintf("Conte as entradas negativas: %d.", negative), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um vetor de Fiedler é (%d, %d, %d, %d). Usando o sinal, qual agrupamento contém o nó %d (1 para negativo, 2 para positivo)?", vals[0], vals[1], vals[2], vals[3], node), strconv.Itoa(cluster), fmt.Sprintf("A entrada é %d, então o nó está no agrupamento %d.", vals[node], cluster), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um vetor de Fiedler é (%d, %d, %d, %d) no caminho 0-1-2-3. Quantas arestas do caminho cruzam a divisão de sinais?", vals[0], vals[1], vals[2], vals[3]), strconv.Itoa(cross), fmt.Sprintf("Verifique os sinais adjacentes; %d aresta(s) cruzam.", cross), facts)
	}
}

type w10gHingeGen struct{}

func (g *w10gHingeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	y := 1
	if rand.Intn(2) == 0 {
		y = -1
	}
	f := -2 + rand.Intn(6)
	margin := y * f
	loss := 1 - margin
	if loss < 0 {
		loss = 0
	}
	sub := 0
	if margin < 1 {
		sub = -y
	}
	facts := map[string]string{}
	w10gI(facts, "a", y)
	w10gI(facts, "b", f)
	w10gI(facts, "c", margin)
	w10gI(facts, "loss", loss)
	w10gI(facts, "sub", sub)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um exemplo de perda hinge tem rótulo y = %d e escore f = %d. Qual é a perda hinge max(0, 1 - yf)?", y, f), strconv.Itoa(loss), fmt.Sprintf("A margem é %d, então a perda é max(0, 1 - (%d)) = %d.", margin, margin, loss), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um classificador tem rótulo y = %d e escore f = %d. Qual é a margem yf?", y, f), strconv.Itoa(margin), fmt.Sprintf("Multiplique o rótulo pelo escore: (%d)(%d) = %d.", y, f, margin), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um exemplo de perda hinge tem rótulo y = %d e escore f = %d. Qual é o subgradiente em relação a f?", y, f), strconv.Itoa(sub), fmt.Sprintf("A margem é %d. O subgradiente é -y = %d quando a margem é menor que 1 e 0 caso contrário, então aqui é %d.", margin, -y, sub), facts)
	}
}

type w10gHuberGen struct{}

func (g *w10gHuberGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	delta := 6
	r := -12 + rand.Intn(25)
	if o == 1 {
		r = -delta + rand.Intn(2*delta+1)
	}
	if o == 2 {
		for {
			r = -12 + rand.Intn(25)
			if r > delta || r < -delta {
				break
			}
		}
	}
	abs := r
	if abs < 0 {
		abs = -abs
	}
	loss := 0.0
	if abs <= delta {
		loss = float64(r*r) / 2
	} else {
		loss = float64(delta) * (float64(abs) - float64(delta)/2)
	}
	mse := float64(r*r) / 2
	diff := mse - loss
	facts := map[string]string{}
	w10gI(facts, "a", delta)
	w10gI(facts, "b", r)
	facts["c"] = w10gF(loss)
	facts["mse"] = w10gF(mse)
	facts["diff"] = w10gF(diff)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Uma perda de Huber tem limiar delta = %d e resíduo %d, que está dentro do limiar. Qual é a perda?", delta, r), w10gF(loss), fmt.Sprintf("Abaixo do limiar a perda é 0.5r^2 = 0.5 x %d^2 = %s.", r, w10gF(loss)), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Uma perda de Huber tem limiar delta = %d e resíduo %d, que está além do limiar. Qual é a perda?", delta, r), w10gF(loss), fmt.Sprintf("Acima do limiar a perda é delta(|r| - delta/2) = %d(%d - %d) = %s.", delta, abs, delta/2, w10gF(loss)), facts)
	default:
		return w10gP(o, fmt.Sprintf("Para o resíduo %d, quanto a perda de erro quadrático é maior que a perda de Huber com delta = %d?", r, delta), w10gF(diff), fmt.Sprintf("A perda quadrática é %s e a perda de Huber é %s, então a diferença é %s.", w10gF(mse), w10gF(loss), w10gF(diff)), facts)
	}
}
