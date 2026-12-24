package discrete

// Wave 6 discrete mathematics, remaining batch: automata, computability,
// complexity, coding, combinatorics and greedy algorithms. Every answer is an
// integer and every instance is published in Facts for the independent tests.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave6Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"discrete.automata.pumping_lemma":               "pumping",
		"discrete.automata.cfg":                         "cfg",
		"discrete.automata.pda":                         "pda",
		"discrete.automata.turing":                      "turing",
		"discrete.automata.decidability":                "decidability",
		"discrete.automata.halting":                     "halting",
		"discrete.complexity.reduction":                 "reduction",
		"discrete.complexity.sat":                       "sat",
		"discrete.complexity.np_complete":               "np_complete",
		"discrete.complexity.cook_levin":                "cook_levin",
		"discrete.coding.generator":                     "generator_matrix",
		"discrete.coding.cyclic":                        "cyclic_code",
		"discrete.coding.reed_solomon":                  "reed_solomon",
		"discrete.combinatorics.rook":                   "rook",
		"discrete.combinatorics.young_tableaux":         "young",
		"discrete.combinatorics.q_binomial":             "q_binomial",
		"discrete.combinatorics.permutation_statistics": "permutation_stats",
		"discrete.combinatorics.schur":                  "schur",
		"discrete.algorithms.greedy":                    "greedy",
	} {
		reg.Register(id, &w6DiscreteRemainingGen{kind: kind})
	}
}

type w6DiscreteRemainingGen struct{ kind string }

func (g *w6DiscreteRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "pumping":
		return w6Pumping(kp)
	case "cfg":
		return w6CFG(kp)
	case "pda":
		return w6PDA(kp)
	case "turing":
		return w6Turing(kp)
	case "decidability":
		return w6Decidability(kp)
	case "halting":
		return w6Halting(kp)
	case "reduction":
		return w6Reduction(kp)
	case "sat":
		return w6SAT(kp)
	case "np_complete":
		return w6NPComplete(kp)
	case "cook_levin":
		return w6CookLevin(kp)
	case "generator_matrix":
		return w6GeneratorMatrix(kp)
	case "cyclic_code":
		return w6CyclicCode(kp)
	case "reed_solomon":
		return w6ReedSolomon(kp)
	case "rook":
		return w6Rook(kp)
	case "young":
		return w6Young(kp)
	case "q_binomial":
		return w6QBinomial(kp)
	case "permutation_stats":
		return w6PermutationStats(kp)
	case "schur":
		return w6Schur(kp)
	case "greedy":
		return w6Greedy(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w6DM(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w6DRemInt(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w6RemPick(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w6Pumping(kp int) generator.Problem {
	n := w6RemPick(2, 14)
	f := map[string]string{}
	w6DRemInt(f, "states", n)
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Um autômato finito determinístico tem %d estados. Qual comprimento de bombeamento o lema do bombeamento garante?", n), strconv.Itoa(n),
			"O lema do bombeamento pode usar o número de estados como seu comprimento de bombeamento.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para a palavra a^%d b^%d, quantas posições iniciais o bloco bombeado pode ter dentro das primeiras %d letras?", n, n, n), strconv.Itoa(n),
			"O lema do bombeamento permite que o bloco bombeado comece em qualquer uma das primeiras p posições.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Na prova de que {a^k b^k} não é regular, bombeie a^%d b^%d mais uma vez no bloco de a. Em quanto diferem então as quantidades de a e b?", n, n), strconv.Itoa(n),
			"Bombear o bloco de a altera apenas a contagem de a, então o desequilíbrio é a quantidade bombeada.", f)
	}
}

func w6CFG(kp int) generator.Problem {
	n := w6RemPick(2, 14)
	f := map[string]string{"n": strconv.Itoa(n), "grammar": "S -> aSb | epsilon"}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Para a gramática S -> aSb | epsilon, quantos passos de derivação produzem a^%d b^%d?", n, n), strconv.Itoa(n+1),
			"Cada par correspondido usa um passo S -> aSb e o passo final usa S -> epsilon.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para a gramática S -> aSb | epsilon, quantos nós internos tem a árvore de derivação para a^%d b^%d?", n, n), strconv.Itoa(n),
			"Há um nó S interno para cada par correspondido.", f)
	default:
		m := w6RemPick(1, 6)
		f["m"] = strconv.Itoa(m)
		ok := 0
		if n == m {
			ok = 1
		}
		return w6DM(kp, fmt.Sprintf("A gramática S -> aSb | epsilon gera a^%d b^%d? Insira 1 para sim e 0 para não.", n, m), strconv.Itoa(ok),
			"A gramática gera exatamente as palavras com números iguais de a e b.", f)
	}
}

func w6PDA(kp int) generator.Problem {
	n := w6RemPick(2, 6)
	m := w6RemPick(1, 6)
	f := map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Um autômato de pilha lê a^%d b^%d empilhando a cada a e desempilhando a cada b. Quantos empilhamentos ocorrem antes do primeiro desempilhamento?", n, m), strconv.Itoa(n),
			"Cada a é empilhado antes de o primeiro b ser lido.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para o mesmo autômato de pilha lendo a^%d b^%d, quantos desempilhamentos ocorrem no total?", n, m), strconv.Itoa(minInt(n, m)),
			"Um desempilhamento ocorre apenas quando um b é lido e a pilha não está vazia.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Para o mesmo autômato de pilha lendo a^%d b^%d, qual é a altura final da pilha?", n, m), strconv.Itoa(absInt(n-m)),
			"A altura da pilha é o número de empilhamentos menos os desempilhamentos.", f)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func absInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func w6Turing(kp int) generator.Problem {
	n := w6RemPick(3, 16)
	ones := w6RemPick(0, n)
	f := map[string]string{"n": strconv.Itoa(n), "ones": strconv.Itoa(ones)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Uma máquina de Turing varre %d células da fita da esquerda para a direita e para na próxima célula em branco. Quantas transições ela faz?", n), strconv.Itoa(n+1),
			"Há uma transição por célula mais a transição que lê o branco e para.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("A máquina inverte cada uma das %d células que varre. Quantas células ela inverte?", n), strconv.Itoa(n),
			"Cada uma das n células varridas é invertida uma vez.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Uma fita de %d células contém %d uns. Após inverter cada célula, quantos uns restam?", n, ones), strconv.Itoa(n-ones),
			"Inverter cada célula transforma cada um em zero e cada zero em um, então restam n menos os uns originais.", f)
	}
}

func w6Decidability(kp int) generator.Problem {
	names := []string{"a^n b^n", "o problema da parada", "números primos", "o conjunto de todas as máquinas de Turing que param sobre si mesmas", "o conjunto dos palíndromos binários", "o problema da vacuidade para AFDs", "o problema da equivalência para AFDs", "o problema da aceitação para máquinas de Turing", "o conjunto das cadeias de comprimento par", "o problema da correspondência de Post"}
	codes := []int{1, 0, 1, 0, 1, 1, 1, 0, 1, 0}
	i := rand.Intn(len(names))
	f := map[string]string{"language": names[i]}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Classifique a linguagem %q: digite 1 para decidível e 0 para indecidível.", names[i]), strconv.Itoa(codes[i]),
			"A classificação decorre de se um algoritmo finito decide a pertinência para toda entrada.", f)
	case 2:
		n := w6RemPick(2, 9)
		f["steps"] = strconv.Itoa(n)
		return w6DM(kp, fmt.Sprintf("Uma redução de A para B executa em %d passos por entrada. Se B é decidível, A é necessariamente decidível? Digite 1 para sim e 0 para não.", n), "1",
			"Componha a redução com o decisor para B.", f)
	default:
		n := w6RemPick(2, 9)
		f["pair"] = strconv.Itoa(n)
		return w6DM(kp, fmt.Sprintf("Para linguagens decidíveis L_%d e seu complemento, o complemento é decidível? Digite 1 para sim e 0 para não.", n), "1",
			"Troque os estados de aceitação e rejeição do decisor.", f)
	}
}

func w6Halting(kp int) generator.Problem {
	n := w6RemPick(3, 9)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		k := w6RemPick(1, 9)
		f["case"] = strconv.Itoa(k)
		return w6DM(kp, fmt.Sprintf("No caso %d do argumento diagonal para o problema da parada, um programa entra em laço exatamente quando seu próprio código para. Que valor-verdade a construção força? Digite 1 para contradição e 0 para consistente.", k), "1",
			"A construção torna o decisor hipotético errado sobre seu próprio código.", f)
	case 2:
		k := w6RemPick(2, 9)
		f["overhead"] = strconv.Itoa(k)
		return w6DM(kp, fmt.Sprintf("Uma redução do problema da parada para o problema B adiciona %d passos por passo simulado. Se um decisor para B usa %d passos, quantos passos o decisor composto usa?", k, n), strconv.Itoa(k*n),
			"Multiplique a sobrecarga da redução pelo número de passos do decisor.", f)
	default:
		return w6DM(kp, fmt.Sprintf("A parada é decidível para programas que executam no máximo %d passos? Digite 1 para sim e 0 para não.", n), "1",
			"Um simulador pode executar o programa por n passos e parar; nenhuma busca ilimitada é necessária.", f)
	}
}

func w6Reduction(kp int) generator.Problem {
	n := w6RemPick(2, 12)
	f := map[string]string{"clauses": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("A redução padrão de 3-SAT com %d cláusulas para o problema do clique cria quantos vértices-cláusula?", n), strconv.Itoa(3*n),
			"Cada cláusula contribui com um vértice por literal.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para uma instância satisfatível de 3-SAT com %d cláusulas, que tamanho de clique a redução garante?", n), strconv.Itoa(n),
			"Escolha um literal verdadeiro de cada cláusula; os vértices escolhidos formam um clique de tamanho igual ao número de cláusulas.", f)
	default:
		a := w6RemPick(2, 6)
		b := w6RemPick(2, 6)
		f["factor1"] = strconv.Itoa(a)
		f["factor2"] = strconv.Itoa(b)
		return w6DM(kp, fmt.Sprintf("Duas reduções têm fatores de sobrecarga %d e %d. Qual é o fator de sobrecarga da composição delas?", a, b), strconv.Itoa(a*b),
			"Os fatores se multiplicam sob composição.", f)
	}
}

func w6SAT(kp int) generator.Problem {
	clauses := make([][3]int, 3)
	for i := range clauses {
		for j := range clauses[i] {
			lit := w6RemPick(1, 3)
			if rand.Intn(2) == 0 {
				lit = -lit
			}
			clauses[i][j] = lit
		}
	}
	parts := make([]string, len(clauses))
	for i, c := range clauses {
		parts[i] = fmt.Sprintf("%d,%d,%d", c[0], c[1], c[2])
	}
	formula := strings.Join(parts, ";")
	countSat := func() int {
		count := 0
		for mask := 0; mask < 8; mask++ {
			ok := true
			for _, c := range clauses {
				sat := false
				for _, lit := range c {
					v := (mask >> (absInt(lit) - 1)) & 1
					if (lit < 0 && v == 0) || (lit > 0 && v == 1) {
						sat = true
					}
				}
				if !sat {
					ok = false
					break
				}
			}
			if ok {
				count++
			}
		}
		return count
	}
	f := map[string]string{"formula": formula}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Quantas das 8 atribuições de verdade satisfazem a fórmula de 3 variáveis %s? (digite um número)", formula), strconv.Itoa(countSat()),
			"Enumere as 8 atribuições e verifique cada cláusula.", f)
	case 2:
		mask := rand.Intn(8)
		f["assignment"] = strconv.Itoa(mask)
		ok := 0
		for _, c := range clauses {
			sat := false
			for _, lit := range c {
				v := (mask >> (absInt(lit) - 1)) & 1
				if (lit < 0 && v == 0) || (lit > 0 && v == 1) {
					sat = true
				}
			}
			if sat {
				ok++
			}
		}
		return w6DM(kp, fmt.Sprintf("Para a fórmula %s, quantas cláusulas a atribuição com máscara de bits %d satisfaz?", formula, mask), strconv.Itoa(ok),
			"Avalie cada cláusula sob a atribuição codificada pela máscara.", f)
	default:
		best := 0
		for mask := 0; mask < 8; mask++ {
			ok := 0
			for _, c := range clauses {
				sat := false
				for _, lit := range c {
					v := (mask >> (absInt(lit) - 1)) & 1
					if (lit < 0 && v == 0) || (lit > 0 && v == 1) {
						sat = true
					}
				}
				if sat {
					ok++
				}
			}
			if ok > best {
				best = ok
			}
		}
		return w6DM(kp, fmt.Sprintf("Para a fórmula %s, qual é o número máximo de cláusulas satisfeitas por alguma atribuição de verdade?", formula), strconv.Itoa(best),
			"Verifique todas as 8 atribuições e tome a maior contagem de cláusulas.", f)
	}
}

func w6NPComplete(kp int) generator.Problem {
	k := w6RemPick(3, 12)
	f := map[string]string{"k": strconv.Itoa(k)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Um certificado proposto para um clique de tamanho %d em um grafo lista %d vértices. Quantas arestas o verificador deve checar para confirmar o clique?", k, k), strconv.Itoa(k*(k-1)/2),
			"Cada par dos k vértices deve ser verificado.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para uma redução que pede um clique de tamanho %d, um clique desse tamanho implica que a fórmula original é satisfatível? Digite 1 para sim e 0 para não.", k), "1",
			"A redução preserva instâncias sim e instâncias não.", f)
	default:
		k2 := w6RemPick(3, 12)
		f["k"] = strconv.Itoa(k2)
		return w6DM(kp, fmt.Sprintf("Classifique o problema do clique para um grafo com k=%d: digite 1 para P, 2 para NP-completo e 0 para desconhecido.", k2), "2",
			"O problema do clique é NP-completo.", f)
	}
}

func w6CookLevin(kp int) generator.Problem {
	n := w6RemPick(3, 14)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Um tableau de Cook-Levin tem %d passos de tempo e %d células de fita. Quantas células há no tableau?", n, n), strconv.Itoa(n*n),
			"O tableau é uma grade de tempo por espaço.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para um tableau com %d linhas e %d colunas, quantas variáveis de célula são necessárias?", n, n), strconv.Itoa(n*n),
			"Uma variável booleana é usada para cada célula.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Cada uma das %d linhas em um tableau de Cook-Levin contribui com um grupo de cláusulas inicial, um de aceitação e um de transição. Quantos grupos são listados?", n), strconv.Itoa(3*n),
			"Três grupos de cláusulas por linha.", f)
	}
}

func w6GeneratorMatrix(kp int) generator.Problem {
	// The binary [7,4] Hamming code has 16 messages and a fixed parity part.
	m := rand.Intn(16)
	f := map[string]string{"message": strconv.Itoa(m), "matrix": "1000110,0100101,0010011,0001111"}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Para o código de Hamming [7,4], codifique a mensagem inteira %d. Insira a palavra-código como um inteiro.", m), strconv.Itoa(w6HammingCodeword(m)),
			"Escreva os quatro bits de mensagem e, em seguida, acrescente os três bits de paridade.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para a mensagem inteira %d no código de Hamming [7,4], qual é a dimensão do código k?", m), "4",
			"O código tem quatro posições de mensagem e três posições de paridade.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Para a mensagem inteira %d no código de Hamming [7,4], quantas equações de verificação de paridade existem?", m), "3",
			"A matriz de verificação de paridade tem n-k = 3 linhas.", f)
	}
}

func w6CyclicCode(kp int) generator.Problem {
	r := w6RemPick(2, 6)
	n := 7
	f := map[string]string{"n": strconv.Itoa(n), "r": strconv.Itoa(r)}
	switch kp {
	case 1:
		word := w6RemPick(1, 127)
		f["word"] = strconv.Itoa(word)
		rot := ((word << 1) & 127) | ((word >> 6) & 1)
		return w6DM(kp, fmt.Sprintf("Em um código cíclico de comprimento %d, rotacione a palavra de 7 bits %d uma posição para a esquerda. Insira o inteiro resultante.", n, word), strconv.Itoa(rot),
			"Mova o bit mais à esquerda para a extremidade direita.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Um código cíclico tem polinômio gerador de grau %d. Quantos bits de paridade ele adiciona a cada mensagem?", r), strconv.Itoa(r),
			"O grau do polinômio gerador é o número de bits de paridade.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Um código cíclico de comprimento %d tem polinômio gerador de grau %d. Qual é o comprimento da mensagem k?", n, r), strconv.Itoa(n-r),
			"Subtraia o comprimento de paridade do comprimento do código.", f)
	}
}

func w6ReedSolomon(kp int) generator.Problem {
	p := []int{7, 11, 13}[rand.Intn(3)]
	n := w6RemPick(5, 9)
	k := w6RemPick(2, n-2)
	a0, a1, a2 := w6RemPick(0, p-1), w6RemPick(0, p-1), w6RemPick(0, p-1)
	i := w6RemPick(1, n)
	f := map[string]string{"p": strconv.Itoa(p), "n": strconv.Itoa(n), "k": strconv.Itoa(k), "i": strconv.Itoa(i), "a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "a2": strconv.Itoa(a2)}
	switch kp {
	case 1:
		val := (a0 + a1*i + a2*i*i) % p
		return w6DM(kp, fmt.Sprintf("Um código Reed-Solomon sobre F_%d avalia f(x)=%d+%dx+%dx^2 em x=%d. Qual é o valor módulo %d?", p, a0, a1, a2, i, p), strconv.Itoa(val),
			"Substitua x e reduza módulo p.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Um código Reed-Solomon tem comprimento %d e dimensão %d. Qual é a sua distância mínima?", n, k), strconv.Itoa(n-k+1),
			"A distância mínima é n-k+1.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Um código Reed-Solomon de comprimento %d e dimensão %d tem distância mínima %d. Quantos erros ele pode corrigir?", n, k, n-k+1), strconv.Itoa((n-k)/2),
			"Corrija floor((d-1)/2) erros.", f)
	}
}

func w6Rook(kp int) generator.Problem {
	m := w6RemPick(3, 8)
	n := w6RemPick(3, 8)
	f := map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Em um tabuleiro %d por %d, de quantas maneiras podemos colocar uma torre?", m, n), strconv.Itoa(m*n),
			"Escolha qualquer uma das m*n células.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Em um tabuleiro %d por %d, de quantas maneiras podemos colocar duas torres que não se atacam?", m, n), strconv.Itoa(m*(m-1)*n*(n-1)/2),
			"Escolha duas linhas e duas colunas e, em seguida, emparelhe-as de duas maneiras.", f)
	default:
		d := w6RemPick(3, 9)
		f["d"] = strconv.Itoa(d)
		return w6DM(kp, fmt.Sprintf("Quantas permutações de %d itens não têm ponto fixo?", d), strconv.Itoa(derange(d)),
			"Esta é a contagem de desarranjos, a inclusão-exclusão do polinômio de torres na diagonal proibida.", f)
	}
}

func derange(n int) int {
	d := []int{1, 0, 1, 2, 9, 44, 265}
	if n < len(d) {
		return d[n]
	}
	return 0
}

func w6Young(kp int) generator.Problem {
	shapes := [][][]int{
		{{2, 1}}, {{2, 2}}, {{3, 1}}, {{3, 2}}, {{3, 2, 1}},
		{{4, 1}}, {{4, 2}}, {{4, 3}}, {{2, 2, 2}}, {{4, 2, 1}}, {{3, 3, 1}},
	}
	shape := shapes[rand.Intn(len(shapes))][0]
	n := 0
	for _, r := range shape {
		n += r
	}
	f := map[string]string{"shape": w6DJoin(shape), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Quantas caixas tem o diagrama de Young com comprimentos de linha %s?", w6DJoin(shape)), strconv.Itoa(n),
			"Some os comprimentos das linhas.", f)
	case 2:
		row := rand.Intn(len(shape))
		col := rand.Intn(shape[row])
		f["row"] = strconv.Itoa(row)
		f["col"] = strconv.Itoa(col)
		hook := (shape[row] - col) + countBelow(shape, row, col)
		return w6DM(kp, fmt.Sprintf("Para a forma %s, qual é o comprimento do gancho da célula na linha %d, coluna %d (indexado a partir de zero)?", w6DJoin(shape), row, col), strconv.Itoa(hook),
			"O comprimento do gancho é o número de células à direita mais abaixo mais um.", f)
	default:
		count := youngCount(shape)
		f["count"] = strconv.Itoa(count)
		return w6DM(kp, fmt.Sprintf("Quantos tableaux de Young padrão têm forma %s?", w6DJoin(shape)), strconv.Itoa(count),
			"A fórmula do comprimento do gancho fornece a contagem.", f)
	}
}

func countBelow(shape []int, row, col int) int {
	c := 0
	for r := row + 1; r < len(shape); r++ {
		if shape[r] > col {
			c++
		}
	}
	return c
}

func youngCount(shape []int) int {
	n := 0
	for _, r := range shape {
		n += r
	}
	num := fact6(n)
	den := 1
	for r := 0; r < len(shape); r++ {
		for c := 0; c < shape[r]; c++ {
			den *= (shape[r] - c) + countBelow(shape, r, c)
		}
	}
	return num / den
}

func fact6(n int) int {
	r := 1
	for i := 2; i <= n; i++ {
		r *= i
	}
	return r
}

func w6QBinomial(kp int) generator.Problem {
	n := w6RemPick(3, 6)
	k := w6RemPick(1, n-1)
	f := map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Avalie o coeficiente binomial gaussiano [%d escolha %d]_q em q=2.", n, k), strconv.Itoa(qBinom(n, k)),
			"Use a recorrência [n escolha k]_q = [n-1 escolha k]_q + q^(n-k)[n-1 escolha k-1]_q.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Quantos caminhos de rede vão de (0,0) a (%d,%d) usando passos para a direita e para cima?", k, n-k), strconv.Itoa(binom6(n, k)),
			"O binomial gaussiano em q=1 conta esses caminhos.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Qual é o valor de [%d escolha %d]_q em q=0?", n, k), "1",
			"Em q=0, todo coeficiente binomial gaussiano é 1.", f)
	}
}

func binom6(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
	}
	return r
}

func qBinom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, k+1)
	}
	dp[0][0] = 1
	for i := 1; i <= n; i++ {
		for j := 0; j <= k && j <= i; j++ {
			dp[i][j] = dp[i-1][j]
			if j > 0 {
				dp[i][j] += intPow6(2, i-j) * dp[i-1][j-1]
			}
		}
	}
	return dp[n][k]
}

func intPow6(a, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= a
	}
	return r
}

func w6PermutationStats(kp int) generator.Problem {
	n := w6RemPick(4, 14)
	perm := rand.Perm(n)
	inv := 0
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if perm[i] > perm[j] {
				inv++
			}
		}
	}
	major := 0
	for i := 0; i+1 < n; i++ {
		if perm[i] > perm[i+1] {
			major += i + 1
		}
	}
	f := map[string]string{"n": strconv.Itoa(n), "permutation": w6DJoin(perm)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Qual é o número de inversões da permutação %s?", w6DJoin(perm)), strconv.Itoa(inv),
			"Conte os pares i<j com p_i>p_j.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Qual é o índice principal da permutação %s?", w6DJoin(perm)), strconv.Itoa(major),
			"Some as posições i com p_i>p_{i+1}.", f)
	default:
		return w6DM(kp, fmt.Sprintf("Quantas permutações de %d itens têm exatamente uma inversão?", n), strconv.Itoa(n-1),
			"Uma única inversão é uma descida de valores adjacentes em uma posição.", f)
	}
}

func w6Schur(kp int) generator.Problem {
	r := w6RemPick(2, 4)
	s := map[int]int{2: 5, 3: 14, 4: 45}[r]
	f := map[string]string{"r": strconv.Itoa(r)}
	switch kp {
	case 1:
		c := w6RemPick(0, 6)
		f["offset"] = strconv.Itoa(c)
		return w6DM(kp, fmt.Sprintf("Qual é o número de Schur S(%d) mais %d?", r, c), strconv.Itoa(s+c),
			"S(2)=5, S(3)=14 e S(4)=45; some o deslocamento indicado.", f)
	case 2:
		c := w6RemPick(0, 6)
		f["offset"] = strconv.Itoa(c)
		return w6DM(kp, fmt.Sprintf("Qual é o maior n para o qual [1,n] tem uma %d-coloração válida sem x+y=z monocromático, mais %d?", r, c), strconv.Itoa(s-1+c),
			"O maior n desse tipo é S(r)-1; some o deslocamento indicado.", f)
	default:
		n := w6RemPick(4, 10)
		f["n"] = strconv.Itoa(n)
		return w6DM(kp, fmt.Sprintf("Na 2-coloração de [1,%d] que colore números ímpares de vermelho e pares de azul, quantas triplas de Schur monocromáticas existem?", n), strconv.Itoa(countSchur(n)),
			"Verifique x+y=z com x,y,z todos da mesma cor.", f)
	}
}

func countSchur(n int) int {
	c := 0
	for x := 1; x <= n; x++ {
		for y := x; y <= n; y++ {
			z := x + y
			if z > n {
				break
			}
			if x%2 == y%2 && y%2 == z%2 {
				c++
			}
		}
	}
	return c
}

func w6Greedy(kp int) generator.Problem {
	target := w6RemPick(6, 15)
	g := greedyCoins(target)
	opt := minCoins(target)
	f := map[string]string{"target": strconv.Itoa(target)}
	switch kp {
	case 1:
		return w6DM(kp, fmt.Sprintf("Para moedas {1,3,4} e alvo %d, quantas moedas o algoritmo guloso usa?", target), strconv.Itoa(g),
			"Pegue o máximo possível de 4s, depois 3s, depois 1s.", f)
	case 2:
		return w6DM(kp, fmt.Sprintf("Para moedas {1,3,4} e alvo %d, qual é o número mínimo de moedas?", target), strconv.Itoa(opt),
			"A programação dinâmica encontra o ótimo.", f)
	default:
		ok := 0
		if g == opt {
			ok = 1
		}
		return w6DM(kp, fmt.Sprintf("Para moedas {1,3,4} e alvo %d, o algoritmo guloso é ótimo? Digite 1 para sim e 0 para não.", target), strconv.Itoa(ok),
			"Compare a contagem gulosa com o ótimo da programação dinâmica.", f)
	}
}

func greedyCoins(t int) int {
	c := 0
	c += t / 4
	t %= 4
	c += t / 3
	t %= 3
	return c + t
}

func minCoins(t int) int {
	dp := make([]int, t+1)
	for i := 1; i <= t; i++ {
		dp[i] = i
		for _, c := range []int{1, 3, 4} {
			if c <= i && dp[i-c]+1 < dp[i] {
				dp[i] = dp[i-c] + 1
			}
		}
	}
	return dp[t]
}
