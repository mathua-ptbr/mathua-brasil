package numerical

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Backward error
// ---------------------------------------------------------------------------

type backwardErrorGen struct{}

func (g *backwardErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		residual := rand.Intn(15) + 1
		answer = residual
		question = fmt.Sprintf("Uma raiz calculada x̂ fornece o resíduo f(x̂) = %d. Qual é o erro reverso absoluto medido por esse resíduo? (insira um número)", residual)
		explanation = fmt.Sprintf("O erro reverso absoluto é o tamanho do resíduo, então é %d. Ele mede o quanto os dados tiveram que se deslocar para tornar x̂ uma raiz exata.", residual)

	case 2:
		derivative := rand.Intn(8) + 2
		forward := rand.Intn(9) + 1
		residual := derivative * forward
		answer = forward
		question = fmt.Sprintf("Perto de uma raiz calculada, o resíduo é %d e |f'(x̂)| = %d. Usando a estimativa linear, qual é o erro direto |x - x̂|? (insira um número)", residual, derivative)
		explanation = fmt.Sprintf("A estimativa linear fornece erro direto ≈ resíduo / |f'(x̂)| = %d / %d = %d.", residual, derivative, forward)

	default:
		backward := rand.Intn(5) + 1 // percent
		condition := []int{100, 200, 400, 500, 1000}[rand.Intn(5)]
		answer = backward * condition / 100
		question = fmt.Sprintf("Um problema tem número de condição %d. O erro reverso relativo é %d%%. Qual erro direto relativo o número de condição prevê, em porcentagem? (insira um número)", condition, backward)
		explanation = fmt.Sprintf("Erro direto ≈ número de condição × erro reverso = %d × %d%% = %d%%.", condition, backward, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Floating-point error
// ---------------------------------------------------------------------------

type floatingErrorGen struct{}

func (g *floatingErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		trueValue := rand.Intn(80) + 20
		err := rand.Intn(6) + 1
		answer = err
		question = fmt.Sprintf("O valor %d é aproximado por %d. Qual é o erro absoluto? (insira um número)", trueValue, trueValue+err)
		explanation = fmt.Sprintf("O erro absoluto é |%d - %d| = %d.", trueValue+err, trueValue, err)

	case 2:
		percent := []int{1, 2, 4, 5, 10}[rand.Intn(5)]
		trueValue := 100 / percent * (rand.Intn(8) + 2)
		err := trueValue * percent / 100
		answer = percent
		question = fmt.Sprintf("O valor %d é aproximado por %d. Qual é o erro relativo, em porcentagem? (insira um número)", trueValue, trueValue+err)
		explanation = fmt.Sprintf("O erro relativo é %d/%d = %d%%.", err, trueValue, percent)

	default:
		digits := 4 + rand.Intn(2) // 4..5 digits
		base := rand.Intn(9) + 1
		value := base
		for i := 1; i < digits; i++ {
			value = value*10 + rand.Intn(10)
		}
		sig := rand.Intn(3) + 2 // 2..4
		scale := pow10(digits - sig)
		answer = ((value + scale/2) / scale) * scale
		question = fmt.Sprintf("Arredonde %d para %d algarismos significativos. (insira um número)", value, sig)
		explanation = fmt.Sprintf("Mantenha os primeiros %d algarismos significativos e arredonde o próximo algarismo, obtendo %d.", sig, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}

func pow10(n int) int {
	out := 1
	for i := 0; i < n; i++ {
		out *= 10
	}
	return out
}

// ---------------------------------------------------------------------------
// Brent's method
// ---------------------------------------------------------------------------

type brentGen struct{}

func (g *brentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		steps := rand.Intn(5) + 1
		width := (rand.Intn(20) + 1) << steps
		answer = width >> steps
		noun := "steps"
		if steps == 1 {
			noun = "step"
		}
		question = fmt.Sprintf("O método de Brent começa com um intervalo de largura %d. Se forem realizadas %d bisseções %s, qual é a largura do intervalo depois? (digite um número)", width, steps, noun)
		explanation = fmt.Sprintf("Cada bisseção divide o intervalo pela metade, então após %d passos a largura é %d / 2^%d = %d.", steps, width, steps, answer)

	case 2:
		steps := rand.Intn(7) + 1
		width := (rand.Intn(10) + 1) << steps
		target := width >> steps
		answer = steps
		question = fmt.Sprintf("Um intervalo tem largura %d. Quantos passos de bisseção são necessários para que a largura seja no máximo %d? (digite um número)", width, target)
		explanation = fmt.Sprintf("Cada passo divide a largura pela metade. Após %d passos a largura é %d / 2^%d = %d, que é no máximo o alvo %d.", steps, width, steps, target, target)

	default:
		steps := rand.Intn(7) + 1
		answer = 1 << steps
		question = fmt.Sprintf("O recuo de bisseção do método de Brent divide o intervalo pela metade a cada passo. Por qual fator a largura do intervalo diminuiu após %d passos? (digite um número)", steps)
		explanation = fmt.Sprintf("Cada bisseção divide a largura pela metade, então após %d passos ela diminuiu por um fator de 2^%d = %d.", steps, steps, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}
