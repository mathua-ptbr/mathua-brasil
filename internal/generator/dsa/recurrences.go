package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func recurrenceProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(3) {
		case 0:
			n := pick(5, 20)
			c := pick(1, 5)
			d := pick(2, 7)
			answer := c + d*(n-1)
			return problem(
				fmt.Sprintf("Um algoritmo recursivo satisfaz T(1) = %d e T(n) = T(n-1) + %d. Dê T(%d).", c, d, n),
				num(answer),
				fmt.Sprintf("Desenrole a recorrência: T(n) = %d + %d(n-1). Em n = %d isso é %d + %d*%d = %d, que é Theta(n).", c, d, n, c, d, n-1, answer))
		case 1:
			n := pick(5, 20)
			answer := n * (n + 1) / 2
			return problem(
				fmt.Sprintf("Um algoritmo recursivo satisfaz T(1) = 1 e T(n) = T(n-1) + n. Dê T(%d).", n),
				num(answer),
				fmt.Sprintf("Desenrolar dá 1 + 2 + ... + %d = %d*%d/2 = %d, que é Theta(n^2).", n, n, n+1, answer))
		default:
			n := pick(5, 18)
			c := pick(2, 6)
			answer := c + (n*(n+1)/2 - 1)
			return problem(
				fmt.Sprintf("Um algoritmo recursivo satisfaz T(1) = %d e T(n) = T(n-1) + n. Dê T(%d).", c, n),
				num(answer),
				fmt.Sprintf("Os termos adicionados são 2 + 3 + ... + %d = %d*%d/2 - 1 = %d, e somando a base %d obtém-se %d. A classe é Theta(n^2).", n, n, n+1, n*(n+1)/2-1, c, answer))
		}

	case 2:
		b := choose(2, 3)
		d := pick(2, 4)
		offset := choose(-1, 0, 1)
		a := 1
		for i := 0; i < d+offset; i++ {
			a *= b
		}
		if a < 2 {
			a = b
			offset = 0
		}
		p := d
		logPart := d + offset
		if logPart > p {
			p = logPart
		}
		return problem(
			fmt.Sprintf("Para T(n) = %d T(n/%d) + n^%d, use o teorema mestre para dar o expoente p do polinômio dominante n^p (ignore qualquer fator log separado).", a, b, d),
			num(p),
			fmt.Sprintf("Aqui log_%d(%d) = %d e d = %d. O maior dos dois decide a classe, então p = %d. Quando os dois são iguais, o limitante também tem um fator log n, mas o expoente ainda é %d.", b, a, logPart, d, p, p))

	default:
		switch rand.Intn(4) {
		case 0:
			k := pick(3, 6)
			n := 1 << k
			answer := n * (k + 1)
			return problem(
				fmt.Sprintf("Para n = %d (uma potência de dois), resolva T(1) = 1 e T(n) = 2T(n/2) + n. Dê T(n).", n),
				num(answer),
				fmt.Sprintf("Cada um dos k+1 = %d níveis custa n = %d, então o total é %d*%d = %d. A classe é Theta(n log n).", k+1, n, n, k+1, answer))
		case 1:
			k := pick(2, 4)
			n := 1 << k
			answer := n * n * (k + 1)
			return problem(
				fmt.Sprintf("Para n = %d (uma potência de dois), resolva T(1) = 1 e T(n) = 4T(n/2) + n^2. Dê T(n).", n),
				num(answer),
				fmt.Sprintf("Há k+1 = %d níveis e cada um custa n^2 = %d, então o total é %d. O trabalho é equilibrado em todos os níveis, o que corresponde a log_2(4) = 2 = d.", k+1, n*n, answer))
		case 2:
			a := pick(2, 4)
			b := choose(2, 3)
			k := pick(2, 4)
			n := 1
			for i := 0; i < k; i++ {
				n *= b
			}
			leaves := 1
			for i := 0; i < k; i++ {
				leaves *= a
			}
			return problem(
				fmt.Sprintf("Uma árvore de recursão para T(n) = %d T(n/%d) tem %d níveis de chamadas recursivas acima das folhas. Quantas folhas a árvore tem quando n = %d?", a, b, k, n),
				num(leaves),
				fmt.Sprintf("Cada nível multiplica o número de nós por %d, então após %d níveis há %d^%d = %d folhas. A contagem de folhas determina a classe quando ela domina o custo de combinação.", a, k, a, k, leaves))
		default:
			k := pick(3, 5)
			n := 1 << k
			answer := 2*n*n - n
			return problem(
				fmt.Sprintf("Para n = %d (uma potência de dois), resolva T(1) = 1 e T(n) = 2T(n/2) + n^2. Dê T(n).", n),
				num(answer),
				fmt.Sprintf("Os custos por nível são n^2, n^2/2, n^2/4, ..., 1. A soma deles é n^2(2 - 1/n) = %d. O nível superior domina, então T(n) = Theta(n^2).", answer))
		}
	}
}
