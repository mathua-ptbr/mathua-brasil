package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genPopulations(kind string, kp int) generator.Problem {
	switch kind {
	case "pop_malthus_exp":
		N0 := limit(50, 900)
		r := limit(1, 30)
		t := limit(1, 20)
		rate := float64(r) / 100.0
		val := float64(N0) * math.Exp(rate*float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma cultura bacteriana começa com %d células e cresce exponencialmente com taxa de crescimento per capita constante de %d por cento ao dia. Qual é o tamanho da população após %d dias? Arredonde para duas casas decimais.", N0, r, t)
		ex := fmt.Sprintf("O crescimento exponencial dá $N(t)=N_0 e^{rt}=%d\\,e^{(%d/100)(%d)} = %s$.", N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "cells", "count", "população fechada com taxa per capita constante de natalidade menos mortalidade", "r -> 0 dá a população constante N0", map[string]int{"N0": N0, "r": r, "t": t})

	case "pop_malthus_doubling":
		N0 := limit(50, 900)
		r := limit(1, 40)
		rate := float64(r) / 100.0
		val := math.Ln2 / rate
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população laboratorial de %d células cresce exponencialmente com taxa de crescimento per capita de %d por cento ao dia. Qual é o seu tempo de duplicação em dias? Arredonde para duas casas decimais.", N0, r)
		ex := fmt.Sprintf("A duplicação exige $e^{rt}=2$, então $t_d=\\ln 2/r = 0.693147/(%d/100) = %s$ dias. A contagem inicial %d se cancela.", r, ans, N0)
		return emit(kind, kp, q, ans, ex, "days", "time", "taxa exponencial per capita constante sem dependência da densidade", "r -> 0 dá tempo de duplicação infinito", map[string]int{"N0": N0, "r": r})

	case "pop_malthus_discrete":
		N0 := limit(50, 900)
		r := limit(1, 30)
		t := limit(1, 15)
		factor := 1.0 + float64(r)/100.0
		val := float64(N0) * math.Pow(factor, float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população de %d indivíduos aumenta %d por cento por geração em um modelo geométrico discreto. Qual é a população após %d gerações? Arredonde para duas casas decimais.", N0, r, t)
		ex := fmt.Sprintf("Cada geração multiplica a contagem por $1+%d/100$, dando $N_t=%d(1+%d/100)^{%d}=%s$.", r, N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "gerações discretas com incremento proporcional constante", "r = 0 deixa a população inalterada", map[string]int{"N0": N0, "r": r, "t": t})

	case "pop_logistic_population":
		K := limit(10, 50) * 100
		N0 := limit(5, K/10)
		r := limit(1, 10)
		t := limit(1, 6)
		val := float64(K) / (1.0 + (float64(K-N0)/float64(N0))*math.Exp(-float64(r)*float64(t)))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população logística tem capacidade de suporte %d, tamanho inicial %d e taxa de crescimento intrínseca %d por unidade de tempo. Qual é o seu tamanho após %d unidades de tempo? Arredonde para duas casas decimais.", K, N0, r, t)
		ex := fmt.Sprintf("A solução logística é $N(t)=K/[1+((K-N_0)/N_0)e^{-rt}] = %d/[1+((%d-%d)/%d)e^{-%d\\cdot %d}] = %s$.", K, K, N0, N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "crescimento logístico com dependência linear da densidade e K constante", "t -> infinito dá N -> K", map[string]int{"K": K, "N0": N0, "r": r, "t": t})

	case "pop_logistic_time_fraction":
		K := limit(10, 60) * 100
		f := limit(20, 90)
		upper := K*f/100 - 5
		if upper < 10 {
			upper = 10
		}
		N0 := limit(5, upper)
		r := limit(1, 10)
		A := float64(K-N0) / float64(N0)
		ratio := float64(f) / float64(100-f)
		val := math.Log(A*ratio) / float64(r)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população logística com capacidade de suporte %d começa com tamanho %d e cresce à taxa intrínseca %d por unidade de tempo. Quanto tempo leva para atingir %d por cento da capacidade de suporte? Arredonde para duas casas decimais.", K, N0, r, f)
		ex := fmt.Sprintf("Resolver $f=1/[1+((K-N_0)/N_0)e^{-rt}]$ dá $t=\\frac{1}{r}\\ln\\!\\left(\\frac{K-N_0}{N_0}\\frac{f}{1-f}\\right) = %s$ unidades de tempo.", ans)
		return emit(kind, kp, q, ans, ex, "unidades de tempo", "time", "trajetória logística abaixo da capacidade de suporte", "tamanho inicial igual à fração alvo resulta em tempo zero", map[string]int{"K": K, "N0": N0, "r": r, "f": f})

	case "pop_logistic_growth_rate":
		K := limit(200, 2000)
		r := limit(1, 10)
		p := limit(10, K-10)
		val := float64(r) * float64(p) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um modelo logístico com capacidade de suporte %d e taxa intrínseca %d por unidade de tempo, qual é a taxa de crescimento instantânea dN/dt no tamanho populacional %d? Arredonde para duas casas decimais.", K, r, p)
		ex := fmt.Sprintf("Substituindo em $dN/dt=rN(1-N/K)$ obtém-se $%d\\cdot %d\\,(1-%d/%d) = %s$ indivíduos por unidade de tempo.", r, p, p, K, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos por unidade de tempo", "contagem por tempo", "crescimento logístico instantâneo com K constante", "N = K resulta em taxa de crescimento zero", map[string]int{"K": K, "r": r, "p": p})

	case "allee_total_growth":
		K := limit(200, 1000)
		A := limit(5, K/3)
		p := limit(2, K-2)
		r := limit(5, 50)
		val := (float64(r) / 100.0) * float64(p) * (float64(p)/float64(A) - 1.0) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("Um modelo de Allee forte tem taxa de crescimento de %d por cento por unidade de tempo, limiar de Allee %d, capacidade de suporte %d e população %d. Qual é dN/dt no modelo dN/dt = rN(N/A - 1)(1 - N/K)? Arredonde para duas casas decimais.", r, A, K, p)
		ex := fmt.Sprintf("Com $r=%d/100$, $N=%d$, $A=%d$ e $K=%d$, $dN/dt=%s$. Abaixo do limiar A o produto é negativo, então a população declina.", r, p, A, K, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos por unidade de tempo", "contagem por tempo", "crescimento de Allee forte com limiar instável A entre 0 e K", "N = A e N = K são equilíbrios", map[string]int{"r": r, "A": A, "K": K, "p": p})

	case "allee_per_capita":
		K := limit(200, 1000)
		A := limit(5, K/3)
		p := limit(2, K-2)
		r := limit(5, 50)
		val := (float64(r) / 100.0) * (float64(p)/float64(A) - 1.0) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("Para um modelo de Allee forte com taxa máxima per capita de %d por cento por unidade de tempo, limiar %d, capacidade de suporte %d e população %d, qual é a taxa de crescimento per capita (1/N)dN/dt? Arredonde para duas casas decimais.", r, A, K, p)
		ex := fmt.Sprintf("Dividindo $rN(N/A-1)(1-N/K)$ por $N$ obtém-se $(%d/100)(%d/%d-1)(1-%d/%d)=%s$.", r, p, A, p, K, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "crescimento per capita de Allee forte", "o crescimento per capita é zero em N = A e N = K", map[string]int{"r": r, "A": A, "K": K, "p": p})

	case "allee_max_growth_density":
		K := limit(200, 1000)
		A := limit(5, K/2)
		disc := float64(A*A) - float64(A*K) + float64(K*K)
		val := (float64(A) + float64(K) + math.Sqrt(disc)) / 3.0
		ans := fmt2(val)
		q := fmt.Sprintf("Para o modelo de Allee forte dN/dt = rN(N/A - 1)(1 - N/K) com limiar %d e capacidade de suporte %d, em qual densidade populacional o crescimento total é máximo? Arredonde para duas casas decimais.", A, K)
		ex := fmt.Sprintf("Igualando a derivada de $N(N/A-1)(1-N/K)$ a zero obtém-se $3N^2-2(A+K)N+AK=0$. A maior raiz é $[A+K+\\sqrt{A^2-AK+K^2}]/3 = %s$.", ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "recrutamento unimodal entre o limiar A e a capacidade de suporte K", "A -> 0 aproxima-se do pico logístico K/2", map[string]int{"A": A, "K": K})

	case "harvest_msy":
		K := limit(10, 100) * 10
		r := limit(10, 80)
		val := (float64(r) / 100.0) * float64(K) / 4.0
		ans := fmt2(val)
		q := fmt.Sprintf("Um estoque logístico tem capacidade de suporte %d e taxa intrínseca %d por cento por unidade de tempo. Qual é o rendimento máximo sustentável rK/4 em indivíduos por unidade de tempo? Arredonde para duas casas decimais.", K, r)
		ex := fmt.Sprintf("A curva de rendimento logístico atinge o pico em $N=K/2$, resultando em $MSY=rK/4=(%d/100)\\cdot %d/4 = %s$.", r, K, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos por unidade de tempo", "contagem por tempo", "colheita de rendimento constante de um estoque logístico", "colheita acima do MSY provoca um colapso do tipo sela-nó", map[string]int{"K": K, "r": r})

	case "harvest_surviving_eq":
		K := limit(10, 100) * 10
		h := limit(10, 90)
		r := limit(10, 80)
		val := float64(K) / 2.0 * (1.0 + math.Sqrt(1.0-float64(h)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("Um estoque logístico com taxa intrínseca %d por cento por unidade de tempo e capacidade de suporte %d é colhido a um rendimento constante igual a %d por cento de seu rendimento máximo sustentável. Qual é a maior população de equilíbrio positiva? Arredonde para duas casas decimais.", r, K, h)
		ex := fmt.Sprintf("Resolvendo $rN(1-N/K)=H$ com $H=%d/100\\cdot MSY$ obtém-se $N_+=K[1+\\sqrt{1-h}]/2=%s$.", h, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "colheita de rendimento constante abaixo do limiar de sela-nó", "h = 100 por cento funde os equilíbrios em K/2", map[string]int{"K": K, "r": r, "h": h})

	case "harvest_msy_effort":
		r := limit(10, 80)
		qcatch := limit(1, 20)
		val := float64(r) / (2.0 * float64(qcatch))
		ans := fmt2(val)
		q := fmt.Sprintf("Em uma pesca de Schaefer a taxa de crescimento intrínseca é %d por cento por unidade de tempo e o coeficiente de capturabilidade é %d por cento por unidade de esforço. Qual nível de esforço produz o rendimento máximo sustentável? Arredonde para duas casas decimais.", r, qcatch)
		ex := fmt.Sprintf("A biomassa de equilíbrio sob esforço $E$ é $K(1-qE/r)$, então o rendimento atinge o pico em $E_{MSY}=r/(2q)=(%d/100)/(2\\cdot %d/100)=%s$.", r, qcatch, ans)
		return emit(kind, kp, q, ans, ex, "unidades de esforço", "effort", "colheita de Schaefer proporcional ao esforço e à biomassa", "dobrar a capturabilidade reduz pela metade o esforço necessário para o MSY", map[string]int{"r": r, "q": qcatch})

	case "spruce_net_growth":
		K := limit(300, 1200)
		r := limit(5, 40)
		S := limit(20, 200)
		B := limit(10, 120)
		N := limit(2, K-2)
		val := (float64(r)/100.0)*float64(N)*(1.0-float64(N)/float64(K)) - float64(S)*float64(N)*float64(N)/(float64(B*B)+float64(N*N))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um modelo de lagarta do broto de abeto dN/dt = rN(1 - N/K) menos S vezes N ao quadrado dividido por (B ao quadrado + N ao quadrado) com r = %d por cento, K = %d, S = %d, B = %d e N = %d, qual é a taxa de crescimento líquida? Arredonde para duas casas decimais.", r, K, S, B, N)
		ex := fmt.Sprintf("Subtraindo a predação por aves do recrutamento logístico obtém-se $(%d/100)(%d)(1-%d/%d) - %d\\cdot %d^2/(%d^2+%d^2) = %s$.", r, N, N, K, S, N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos por unidade de tempo", "contagem por tempo", "crescimento logístico da lagarta do broto com predação aviária saturante", "B grande remove a predação e recupera o crescimento logístico", map[string]int{"r": r, "K": K, "S": S, "B": B, "N": N})

	case "spruce_per_capita":
		K := limit(300, 1200)
		r := limit(5, 40)
		S := limit(20, 200)
		B := limit(10, 120)
		N := limit(2, K-2)
		val := (float64(r)/100.0)*(1.0-float64(N)/float64(K)) - float64(S)*float64(N)/(float64(B*B)+float64(N*N))
		ans := fmt2(val)
		q := fmt.Sprintf("Para o modelo da lagarta-da-espiga com r = %d por cento, K = %d, S = %d, B = %d e população N = %d, qual é a taxa de crescimento per capita (1/N)dN/dt? Arredonde para duas casas decimais.", r, K, S, B, N)
		ex := fmt.Sprintf("Dividindo por N obtém-se $(%d/100)(1-%d/%d) - %d\\cdot %d/(%d^2+%d^2) = %s$.", r, N, K, S, N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "dinâmica per capita da lagarta-da-espiga", "o crescimento per capita cruza zero nos equilíbrios de surto e de refúgio", map[string]int{"r": r, "K": K, "S": S, "B": B, "N": N})

	case "spruce_saturation":
		B := limit(5, 150)
		N := limit(1, 300)
		S := limit(20, 200)
		val := 100.0 * float64(N*N) / float64(B*B+N*N)
		ans := fmt2(val)
		q := fmt.Sprintf("A predação por aves no modelo da lagarta-da-espiga é S vezes N ao quadrado dividido por (B ao quadrado + N ao quadrado) com S = %d e escala de meia saturação B = %d. Na densidade N = %d, qual porcentagem da taxa máxima de predação S é realizada? Arredonde para duas casas decimais.", S, B, N)
		ex := fmt.Sprintf("A fração é $N^2/(B^2+N^2)=%d^2/(%d^2+%d^2)$, que é %s por cento de S; o valor de S apenas define o teto.", N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "resposta de predação saturante do tipo III", "N = B dá 50 por cento da taxa máxima", map[string]int{"B": B, "N": N, "S": S})

	case "discrete_ricker_step":
		K := limit(200, 1500)
		N0 := limit(10, K)
		r := limit(10, 80)
		val := float64(N0) * math.Exp((float64(r)/100.0)*(1.0-float64(N0)/float64(K)))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população de Ricker tem capacidade de suporte %d, parâmetro de crescimento intrínseco %d por cento e tamanho atual %d. Qual é o tamanho da próxima geração N(t+1) = N(t) exp(r(1 - N(t)/K))? Arredonde para duas casas decimais.", K, r, N0)
		ex := fmt.Sprintf("Substituindo obtém-se $N_{t+1}=%d\\,e^{(%d/100)(1-%d/%d)} = %s$.", N0, r, N0, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "mapa de Ricker de geração única com sobrevivência dependente da densidade", "N0 = K mantém a população em K", map[string]int{"K": K, "N0": N0, "r": r})

	case "discrete_beverton_holt_step":
		K := limit(200, 1500)
		N0 := limit(10, K)
		R := limit(2, 10)
		val := float64(R*N0) / (1.0 + float64(R-1)*float64(N0)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("Um estoque de Beverton-Holt tem fator de multiplicação em baixa densidade R = %d, capacidade de suporte %d e tamanho atual %d. Qual é o tamanho da próxima geração R N/(1 + (R-1)N/K)? Arredonde para duas casas decimais.", R, K, N0)
		ex := fmt.Sprintf("A próxima geração é $%d\\cdot %d/(1+%d\\cdot %d/%d) = %s$.", R, N0, R-1, N0, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "competição compensatória de Beverton-Holt com capacidade de suporte fixa", "R = 1 deixa cada geração inalterada", map[string]int{"K": K, "N0": N0, "R": R})

	case "discrete_ricker_multiplier":
		K := limit(100, 1000)
		r := limit(10, 90)
		val := 1.0 - float64(r)/100.0
		ans := fmt2(val)
		q := fmt.Sprintf("Um mapa de Ricker tem capacidade de suporte %d e parâmetro de crescimento intrínseco %d por cento. Qual é o multiplicador dF/dN avaliado no ponto fixo positivo N = K? Arredonde para duas casas decimais.", K, r)
		ex := fmt.Sprintf("Em $N=K$ o fator exponencial é um e a derivada de $N e^{r(1-N/K)}$ é $1-r = 1-%d/100 = %s$.", r, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "linearização do mapa de Ricker na capacidade de suporte", "r = 0 dá um multiplicador neutro; |1-r| > 1 desestabiliza K", map[string]int{"K": K, "r": r})

	case "chaos_logistic_step":
		r4 := limit(150, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		val := r * x0 * (1.0 - x0)
		ans := fmt4(val)
		q := fmt.Sprintf("O mapa logístico discreto é x(t+1) = r x(t)(1 - x(t)) com r = %d/100 e x(0) = %d/100. Qual é x(1)? Dê quatro casas decimais.", r4, x)
		ex := fmt.Sprintf("Substituindo obtém-se $x_1=(%d/100)(%d/100)(1-%d/100)=%s$.", r4, x, x, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "mapa logístico discreto com gerações não sobrepostas", "x0 = 1 ou 0 leva à extinção", map[string]int{"r4": r4, "x": x})

	case "chaos_fixed_point":
		r4 := limit(110, 400)
		val := 1.0 - 100.0/float64(r4)
		ans := fmt4(val)
		q := fmt.Sprintf("Para o mapa logístico x(t+1) = r x(t)(1 - x(t)) com r = %d/100 e r > 1, qual é o ponto fixo não nulo x* = 1 - 1/r? Dê quatro casas decimais.", r4)
		ex := fmt.Sprintf("Igualando $x=rx(1-x)$ e dividindo por $x$ obtém-se $1=r(1-x^*)$, logo $x^*=1-100/%d=%s$.", r4, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "pontos fixos do mapa logístico para r > 1", "r = 1 funde o ponto fixo com zero", map[string]int{"r4": r4})

	case "chaos_second_iterate":
		r4 := limit(150, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		x1 := r * x0 * (1.0 - x0)
		val := r * x1 * (1.0 - x1)
		ans := fmt4(val)
		q := fmt.Sprintf("Aplique o mapa logístico discreto x(t+1) = r x(t)(1 - x(t)) duas vezes a partir de x(0) = %d/100 com r = %d/100. Qual é x(2)? Dê quatro casas decimais.", x, r4)
		ex := fmt.Sprintf("Primeiro $x_1=%s$, depois $x_2=(%d/100)(x_1)(1-x_1)=%s$.", fmt4(x1), r4, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "duas iterações do mapa logístico discreto", "órbitas de duplicação de período se repetem após dois passos", map[string]int{"r4": r4, "x": x})

	case "cobweb_logistic_multiplier":
		r4 := limit(110, 400)
		n := limit(1, 10)
		r := float64(r4) / 100.0
		mult := math.Abs(2.0 - r)
		val := math.Pow(mult, float64(n))
		ans := fmt4(val)
		q := fmt.Sprintf("Para o mapa logístico com r = %d/100, o multiplicador no ponto fixo não nulo tem magnitude |2 - r|. Qual é essa magnitude elevada à potência %d? Dê quatro casas decimais.", r4, n)
		ex := fmt.Sprintf("A magnitude do multiplicador local é $|2-%d/100|=%s$, então após %d passos linearizados de teia de aranha o fator de desvio é $%s$.", r4, fmt4(mult), n, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "iteração linearizada de teia de aranha perto de um ponto fixo estável", "magnitude do multiplicador abaixo de um contrai os desvios", map[string]int{"r4": r4, "n": n})

	case "cobweb_linear_decay":
		a := limit(40, 95)
		n := limit(1, 10)
		val := 100.0 * math.Pow(float64(a)/100.0, float64(n))
		ans := fmt2(val)
		q := fmt.Sprintf("Um mapa de teia de aranha perto de seu ponto fixo contrai os desvios por um fator de %d por cento a cada passo. Após %d passos, qual porcentagem do desvio original permanece? Arredonde para duas casas decimais.", a, n)
		ex := fmt.Sprintf("O desvio escala como $|a|^n=(%d/100)^{%d}$, restando %s por cento do desvio inicial.", a, n, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "convergência linear de um mapa de teia de aranha com multiplicador a em (0,1)", "a = 100 por cento nunca amortece; n = 0 deixa todo o desvio", map[string]int{"a": a, "n": n})

	case "cobweb_map_excess":
		r4 := limit(110, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		val := r*x0*(1.0-x0) - x0
		ans := fmt4(val)
		q := fmt.Sprintf("Em uma construção de teia de aranha para x(t+1) = r x(t)(1 - x(t)) com r = %d/100 e x(0) = %d/100, qual é a distância vertical com sinal f(x(0)) - x(0) em relação à diagonal? Dê quatro casas decimais.", r4, x)
		ex := fmt.Sprintf("O valor do mapa é $%s$, então subtrair x(0) = %d/100 dá %s; um valor positivo avança para a direita e um negativo avança para a esquerda.", fmt4(r*x0*(1-x0)), x, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "passo único de teia de aranha em relação à diagonal", "excesso zero significa que x0 é um ponto fixo", map[string]int{"r4": r4, "x": x})

	case "leslie_next_total":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		N1 := limit(10, 500)
		N2 := limit(10, 500)
		val := float64(f1*N1) + float64(f2*N2) + (float64(s)/100.0)*float64(N1)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma matriz de Leslie de dois estágios tem fecundidade %d no estágio 1, fecundidade %d no estágio 2 e sobrevivência de %d por cento do estágio 1 para o estágio 2. As contagens atuais dos estágios são %d e %d. Qual é a população total na próxima geração? Arredonde para duas casas decimais.", f1, f2, s, N1, N2)
		ex := fmt.Sprintf("As próximas contagens são $N_1'=%d\\cdot %d + %d\\cdot %d$ e $N_2'=(%d/100)\\cdot %d$, então o total é %s.", f1, N1, f2, N2, s, N1, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "projeção de Leslie apenas de fêmeas com duas classes de idade", "sobrevivência zero e fecundidade zero dão uma população zero", map[string]int{"f1": f1, "f2": f2, "s": s, "N1": N1, "N2": N2})

	case "leslie_lambda":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		val := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("Uma matriz de Leslie de dois estágios tem fecundidade do primeiro estágio %d, fecundidade do segundo estágio %d e sobrevivência do estágio 1 de %d por cento. Qual é seu autovalor dominante? Arredonde para duas casas decimais.", f1, f2, s)
		ex := fmt.Sprintf("A equação característica é $\\lambda^2-%d\\lambda-%d\\cdot %d/100=0$, então $\\lambda=[%d+\\sqrt{%d^2+4\\cdot %d\\cdot %d/100}]/2=%s$.", f1, f2, s, f1, f1, f2, s, ans)
		return emit(kind, kp, q, ans, ex, "por geração", "tempo inverso", "matriz de Leslie primitiva de dois estágios com fecundidades não negativas", "fecundidade maior eleva o autovalor dominante", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "leslie_stable_stage2":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		lambda := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		val := 100.0 * sv / (sv + lambda)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma matriz de Leslie de dois estágios tem fecundidades %d e %d e sobrevivência de %d por cento do estágio 1 para o estágio 2. Qual porcentagem da distribuição etária estável está no estágio 2? Arredonde para duas casas decimais.", f1, f2, s)
		ex := fmt.Sprintf("O autovetor satisfaz $sN_1=\\lambda N_2$ com $\\lambda=%s$, então a fração do estágio 2 é $s/(s+\\lambda)=%s$ por cento.", fmt2(lambda), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "distribuição etária estável de uma matriz de Leslie de dois estágios", "se a sobrevivência tende a zero, a classe mais velha desaparece", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_r0":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		val := float64(f1) + (float64(s)/100.0)*float64(f2)
		ans := fmt2(val)
		q := fmt.Sprintf("Em uma tábua de vida de duas idades com fecundidades %d na idade 1 e %d na idade 2 e sobrevivência de %d por cento até a idade 2, qual é a taxa reprodutiva líquida R0? Arredonde para duas casas decimais.", f1, f2, s)
		ex := fmt.Sprintf("Cada recém-nascido deixa $%d$ descendentes na idade 1 e atinge a idade 2 com probabilidade %d/100 para deixar $%d$ mais, então $R_0=%d+(%d/100)\\cdot %d=%s$.", f1, s, f2, f1, s, f2, ans)
		return emit(kind, kp, q, ans, ex, "descendentes por recém-nascido", "dimensionless", "tábua de vida estruturada por idade com sobrevivência até a idade 2 e sem idades posteriores", "R0 > 1 significa que a coorte cresce", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_generation_time":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		r0 := float64(f1) + sv*float64(f2)
		val := (float64(f1) + 2.0*sv*float64(f2)) / r0
		ans := fmt2(val)
		q := fmt.Sprintf("Uma tábua de vida de duas idades tem fecundidades %d na idade 1 e %d na idade 2, com sobrevivência de %d por cento até a idade 2. Qual é o tempo de geração da coorte T igual à soma ponderada pela idade dos tempos de sobrevivência vezes a fecundidade dividida por R0? Arredonde para duas casas decimais.", f1, f2, s)
		ex := fmt.Sprintf("Com $R_0=%s$ e maternidade ponderada pela idade $%d+2(%d/100)%d=%s$, o tempo de geração é $%s/%s=%s$.", fmt2(r0), f1, s, f2, fmt2(float64(f1)+2*sv*float64(f2)), fmt2(float64(f1)+2*sv*float64(f2)), fmt2(r0), ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "tempo de geração da coorte em uma tábua de vida estável estruturada por idade", "toda a reprodução na idade 1 dá T = 1", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_intrinsic_rate":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		lambda := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		val := math.Log(lambda)
		ans := fmt4(val)
		q := fmt.Sprintf("Uma matriz de Leslie de dois estágios tem fecundidades %d e %d e sobrevivência de %d por cento até a idade 2. Qual é a taxa intrínseca de aumento r = ln(lambda) do autovalor dominante? Dê quatro casas decimais.", f1, f2, s)
		ex := fmt.Sprintf("O autovalor dominante é $\\lambda=%s$ e $r=\\ln\\lambda=%s$.", fmt2(lambda), ans)
		return emit(kind, kp, q, ans, ex, "por geração", "tempo inverso", "taxa de crescimento exponencial assintótica a partir do autovalor de Perron", "lambda = 1 dá r = 0 e uma população estacionária estruturada por idade", map[string]int{"f1": f1, "f2": f2, "s": s})
	}
	return emit(kind, kp, "Família populacional não tratada.", "0", "Nenhum modelo está associado a esta família.", "nenhum", "nenhum", "unknown", "unknown", nil)
}
