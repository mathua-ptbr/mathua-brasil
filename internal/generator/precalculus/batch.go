package precalculus

// The 2026-10-18 precalculus batch: nine concepts that take the domain from 41
// to the target of 50 and complete the thousand-concept milestone.
//
// The survey found the domain's unreachable concepts were all standard
// precalculus (conics, sequences and series, vectors, the binomial theorem,
// induction, parametric and polar graphs), so the wiring covers the subject
// rather than leaving it half-taught. The batch itself fills nine remaining
// gaps: continuous compounding, Newton's law of cooling, logarithmic scales,
// polynomial and rational inequalities, holes in rational graphs, the
// discriminant of a general conic, projectile motion, resultant vectors, and
// decomposition of a function.
//
// Several obvious additions were already taught and were not repeated:
// half-life in the growth lesson, logarithm properties in the logarithm
// lessons, eccentricity in the conic lessons, unit vectors in the vectors
// lesson, the midpoint in the distance lesson, even and odd functions in the
// functions lessons, and one-to-one functions in the inverse lesson.
//
// Six concepts are numeric, one is an expression, and two are multiple choice.
// Every numeric generator publishes the facts its answer follows from, so the
// tests recompute the answer from those facts.

import (
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("precalc.exp.continuous", &continuousCompoundingGen{})
	reg.Register("precalc.exp.cooling", &coolingGen{})
	reg.Register("precalc.log.scale", &logScaleGen{})
	reg.Register("precalc.poly.inequality", &polyInequalityGen{})
	reg.Register("precalc.rational.holes", &rationalHoleGen{})
	reg.Register("precalc.conic.general", &generalConicGen{})
	reg.Register("precalc.parametric.projectile", &projectileGen{})
	reg.Register("precalc.vector.resultant", &resultantGen{})
	reg.Register("precalc.func.decomposition", &decompositionGen{})
}

// ---------------------------------------------------------------------------
// 1. Continuous compounding
// ---------------------------------------------------------------------------

type continuousCompoundingGen struct{}

func (g *continuousCompoundingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return continuousCompoundingProblem(ctx)
}

// ---------------------------------------------------------------------------
// 2. Newton's law of cooling
// ---------------------------------------------------------------------------

type coolingGen struct{}

func (g *coolingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return coolingTemperatureProblem(ctx)
}

// ---------------------------------------------------------------------------
// 3. Logarithmic scales (numeric)
// ---------------------------------------------------------------------------

type logScaleGen struct{}

func (g *logScaleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		kind     string
		e        int
		reason   string
	}
	claims := []claim{
		{
			question: "O pH de uma solução é -log10[H+]. Qual é o pH quando [H+] = 10^-3? (insira um número)",
			answer:   "3", kind: "ph", e: 3,
			reason: "pH = -log10(10^-3) = 3.",
		},
		{
			question: "O pH de uma solução é -log10[H+]. Qual é o pH quando [H+] = 10^-5? (insira um número)",
			answer:   "5", kind: "ph", e: 5,
			reason: "pH = -log10(10^-5) = 5.",
		},
		{
			question: "O pH de uma solução é -log10[H+]. Qual é o pH quando [H+] = 10^-7? (insira um número)",
			answer:   "7", kind: "ph", e: 7,
			reason: "pH = -log10(10^-7) = 7.",
		},
		{
			question: "A magnitude de Richter de um terremoto é log10(A/A0). Qual é a magnitude quando A/A0 = 10^4? (insira um número)",
			answer:   "4", kind: "richter", e: 4,
			reason: "log10(10^4) = 4.",
		},
		{
			question: "O nível sonoro em decibéis é 10 log10(I/I0). Qual é o nível quando I/I0 = 10^6? (insira um número)",
			answer:   "60", kind: "db", e: 6,
			reason: "10 log10(10^6) = 10(6) = 60.",
		},
		{
			question: "O nível sonoro em decibéis é 10 log10(I/I0). Qual é o nível quando I/I0 = 10^3? (insira um número)",
			answer:   "30", kind: "db", e: 3,
			reason: "10 log10(10^3) = 10(3) = 30.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       map[string]string{"kind": c.kind, "e": strconv.Itoa(c.e), "answer": c.answer},
	}
}

// ---------------------------------------------------------------------------
// 4. Polynomial and rational inequalities (numeric)
// ---------------------------------------------------------------------------

type polyInequalityGen struct{}

func (g *polyInequalityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		p, q     int
		reason   string
	}
	claims := []claim{
		{
			question: "Resolva (x - 1)(x - 3) < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "2", p: 1, q: 3,
			reason: "O produto é negativo entre as raízes, então o intervalo é (1,3) e sua largura é 2.",
		},
		{
			question: "Resolva (x + 2)(x - 4) < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "6", p: -2, q: 4,
			reason: "O intervalo é (-2,4), cuja largura é 6.",
		},
		{
			question: "Resolva x^2 - 4 < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "4", p: -2, q: 2,
			reason: "As raízes são -2 e 2, então o intervalo é (-2,2) com largura 4.",
		},
		{
			question: "Resolva (x - 2)(x - 5) < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "3", p: 2, q: 5,
			reason: "O intervalo é (2,5), cuja largura é 3.",
		},
		{
			question: "Resolva (x + 3)(x - 1) < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "4", p: -3, q: 1,
			reason: "O intervalo é (-3,1), cuja largura é 4.",
		},
		{
			question: "Resolva x^2 - 9 < 0. A solução é o intervalo aberto (a, b). Quanto é b - a? (insira um número)",
			answer:   "6", p: -3, q: 3,
			reason: "As raízes são -3 e 3, então o intervalo é (-3,3) com largura 6.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       map[string]string{"p": strconv.Itoa(c.p), "q": strconv.Itoa(c.q), "answer": c.answer},
	}
}

// ---------------------------------------------------------------------------
// 5. Holes in rational graphs (numeric)
// ---------------------------------------------------------------------------

type rationalHoleGen struct{}

func (g *rationalHoleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		root     int
		reason   string
	}
	claims := []claim{
		{
			question: "A função f(x) = (x^2 - 4)/(x - 2) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "2", root: 2,
			reason: "O numerador fatora como (x-2)(x+2), então x-2 se cancela e deixa um furo em x = 2.",
		},
		{
			question: "A função f(x) = (x^2 - 9)/(x - 3) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "3", root: 3,
			reason: "O numerador fatora como (x-3)(x+3), então o fator cancelado dá um furo em x = 3.",
		},
		{
			question: "A função f(x) = (x^2 - 1)/(x + 1) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "-1", root: -1,
			reason: "O numerador fatora como (x+1)(x-1), então o fator cancelado dá um furo em x = -1.",
		},
		{
			question: "A função f(x) = (x^2 - 16)/(x - 4) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "4", root: 4,
			reason: "O numerador fatora como (x-4)(x+4), então x-4 se cancela e deixa um furo em x = 4.",
		},
		{
			question: "A função f(x) = (x^2 - 25)/(x + 5) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "-5", root: -5,
			reason: "O numerador fatora como (x+5)(x-5), então o fator cancelado dá um furo em x = -5.",
		},
		{
			question: "A função f(x) = (x^2 - 36)/(x - 6) tem um furo em x = a. Quanto é a? (insira um número)",
			answer:   "6", root: 6,
			reason: "O numerador fatora como (x-6)(x+6), então x-6 se cancela e deixa um furo em x = 6.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       map[string]string{"root": strconv.Itoa(c.root), "answer": c.answer},
	}
}

// ---------------------------------------------------------------------------
// 6. Classifying a general conic (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 7. Projectile motion (numeric)
// ---------------------------------------------------------------------------

type projectileGen struct{}

func (g *projectileGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		v        int
		reason   string
	}
	claims := []claim{
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 20 m/s. Tomando g = 10 m/s^2, sua altura é y = 20t - 5t^2. Qual é sua altura máxima? (insira um número)",
			answer:   "20", v: 20,
			reason: "O vértice está em t = v/g = 2, e y(2) = 40 - 20 = 20.",
		},
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 10 m/s. Tomando g = 10 m/s^2, sua altura é y = 10t - 5t^2. Qual é sua altura máxima? (insira um número)",
			answer:   "5", v: 10,
			reason: "A altura máxima é v^2/(2g) = 100/20 = 5.",
		},
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 30 m/s. Tomando g = 10 m/s^2, sua altura é y = 30t - 5t^2. Qual é a altura máxima? (insira um número)",
			answer:   "45", v: 30,
			reason: "A altura máxima é v^2/(2g) = 900/20 = 45.",
		},
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 40 m/s. Tomando g = 10 m/s^2, sua altura é y = 40t - 5t^2. Qual é a altura máxima? (insira um número)",
			answer:   "80", v: 40,
			reason: "A altura máxima é v^2/(2g) = 1600/20 = 80.",
		},
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 5 m/s. Tomando g = 10 m/s^2, sua altura é y = 5t - 5t^2. Qual é a altura máxima? (insira um decimal)",
			answer:   "1.25", v: 5,
			reason: "A altura máxima é v^2/(2g) = 25/20 = 1,25.",
		},
		{
			question: "Um projétil é lançado verticalmente com velocidade inicial de 15 m/s. Tomando g = 10 m/s^2, sua altura é y = 15t - 5t^2. Qual é a altura máxima? (insira um decimal)",
			answer:   "11.25", v: 15,
			reason: "A altura máxima é v^2/(2g) = 225/20 = 11,25.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       map[string]string{"v": strconv.Itoa(c.v), "answer": c.answer},
	}
}

// ---------------------------------------------------------------------------
// 8. Resultant vectors (numeric)
// ---------------------------------------------------------------------------

type resultantGen struct{}

func (g *resultantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		a, b     int
		reason   string
	}
	claims := []claim{
		{
			question: "Um vetor tem componentes perpendiculares 3 e 4. Qual é o seu módulo? (insira um número)",
			answer:   "5", a: 3, b: 4,
			reason: "O módulo é sqrt(3^2 + 4^2) = sqrt(25) = 5.",
		},
		{
			question: "Um vetor tem componentes perpendiculares 6 e 8. Qual é o seu módulo? (insira um número)",
			answer:   "10", a: 6, b: 8,
			reason: "O módulo é sqrt(36 + 64) = 10.",
		},
		{
			question: "Um vetor tem componentes perpendiculares 5 e 12. Qual é o seu módulo? (insira um número)",
			answer:   "13", a: 5, b: 12,
			reason: "O módulo é sqrt(25 + 144) = 13.",
		},
		{
			question: "Um vetor tem componentes perpendiculares 8 e 15. Qual é o seu módulo? (insira um número)",
			answer:   "17", a: 8, b: 15,
			reason: "O módulo é sqrt(64 + 225) = 17.",
		},
		{
			question: "Um vetor tem componentes perpendiculares 7 e 24. Qual é o seu módulo? (insira um número)",
			answer:   "25", a: 7, b: 24,
			reason: "O módulo é sqrt(49 + 576) = 25.",
		},
		{
			question: "Um vetor tem componentes perpendiculares 9 e 12. Qual é o seu módulo? (insira um número)",
			answer:   "15", a: 9, b: 12,
			reason: "O módulo é sqrt(81 + 144) = 15.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       map[string]string{"a": strconv.Itoa(c.a), "b": strconv.Itoa(c.b), "answer": c.answer},
	}
}

// ---------------------------------------------------------------------------
// 9. Decomposing a function (expression)
// ---------------------------------------------------------------------------
