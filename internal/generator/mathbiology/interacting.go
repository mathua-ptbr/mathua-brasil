package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genInteracting(kind string, kp int) generator.Problem {
	switch kind {
	case "lv_prey_equilibrium":
		m := limit(10, 200)
		c := limit(1, 20)
		val := float64(m) / float64(c)
		ans := fmt2(val)
		q := fmt.Sprintf("A dinâmica predador-presa de Lotka-Volterra segue dN/dt = rN - aNP e dP/dt = cNP - mP. A mortalidade do predador é m = %d por unidade de tempo e o coeficiente de ataque é c = %d. Qual é o equilíbrio não nulo da presa N* = m/c? Arredonde para duas casas decimais.", m, c)
		ex := fmt.Sprintf("Fazendo $dP/dt=0$, obtém-se $N^*=m/c=%d/%d=%s$.", m, c, ans)
		return emit(kind, kp, q, ans, ex, "prey", "count", "modelo conservativo de Lotka-Volterra com ataque e mortalidade lineares", "m = 0 resulta em um mundo apenas de presas, sem equilíbrio de predação", map[string]int{"m": m, "c": c})

	case "lv_predator_equilibrium":
		r := limit(1, 100)
		a := limit(1, 20)
		val := float64(r) / float64(a)
		ans := fmt2(val)
		q := fmt.Sprintf("No modelo de Lotka-Volterra dN/dt = rN - aNP e dP/dt = cNP - mP, o crescimento da presa é r = %d por unidade de tempo e o coeficiente de ataque é a = %d. Qual é o equilíbrio não nulo do predador P* = r/a? Arredonde para duas casas decimais.", r, a)
		ex := fmt.Sprintf("Fazendo $dN/dt=0$ em $N\\ne 0$, obtém-se $P^*=r/a=%d/%d=%s$.", r, a, ans)
		return emit(kind, kp, q, ans, ex, "predators", "count", "Equilíbrio de Lotka-Volterra com resposta funcional linear", "r = 0 colapsa o equilíbrio do predador para zero", map[string]int{"r": r, "a": a})

	case "lv_period":
		r := limit(1, 50)
		m := limit(1, 50)
		val := 2.0 * math.Pi / math.Sqrt(float64(r)*float64(m))
		ans := fmt4(val)
		q := fmt.Sprintf("Linearizar um sistema de Lotka-Volterra em torno de seu equilíbrio interior fornece frequência angular sqrt(r m), em que a taxa de crescimento da presa é r = %d e a mortalidade do predador é m = %d. Qual é o período de oscilação de pequena amplitude 2 pi/sqrt(r m)? Dê quatro casas decimais.", r, m)
		ex := fmt.Sprintf("O período é $T=2\\pi/\\sqrt{rm}=6.283185/\\sqrt{%d\\cdot %d}=%s$ unidades de tempo.", r, m, ans)
		return emit(kind, kp, q, ans, ex, "unidades de tempo", "time", "aproximação linear de pequena amplitude em torno do centro neutro", "r ou m maiores encurtam o período do ciclo", map[string]int{"r": r, "m": m})

	case "lvcomp_isocline1":
		K1 := limit(500, 1000)
		alpha := limit(10, 80)
		N2 := limit(10, K1/2)
		val := float64(K1) - (float64(alpha)/100.0)*float64(N2)
		ans := fmt2(val)
		q := fmt.Sprintf("Na competição de Lotka-Volterra, a espécie 1 tem capacidade de suporte %d e coeficiente de competição de %d por cento sobre a espécie 2. A espécie 2 está na densidade %d. Qual é o valor da isoclina de crescimento zero da espécie 1, N1 = K1 - alpha12 N2? Arredonde para duas casas decimais.", K1, alpha, N2)
		ex := fmt.Sprintf("Substituindo, obtém-se $N_1=%d-(%d/100)\\cdot %d=%s$.", K1, alpha, N2, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "competição de Lotka-Volterra entre duas espécies com isoclinas lineares", "N2 = 0 recupera a capacidade de suporte K1", map[string]int{"K1": K1, "alpha": alpha, "N2": N2})

	case "lvcomp_coexist":
		K1 := limit(500, 1000)
		K2 := limit(K1/2, 9*K1/10)
		a12 := limit(10, 40)
		a21 := limit(10, 40)
		al12 := float64(a12) / 100.0
		al21 := float64(a21) / 100.0
		val := (float64(K1) - al12*float64(K2)) / (1.0 - al12*al21)
		ans := fmt2(val)
		q := fmt.Sprintf("Competidores de Lotka-Volterra têm capacidades de suporte %d e %d com coeficientes de competição de %d por cento e %d por cento. Supondo coexistência estável, qual é a densidade de equilíbrio N1? Arredonde para duas casas decimais.", K1, K2, a12, a21)
		ex := fmt.Sprintf("Resolvendo as duas isoclinas, obtém-se $N_1^*=(K_1-\\alpha_{12}K_2)/(1-\\alpha_{12}\\alpha_{21})=(%d-%d/100\\cdot %d)/(1-(%d/100)(%d/100))=%s$.", K1, a12, K2, a12, a21, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "coexistência quando a competição interespecífica é mais fraca que a intraespecífica", "o produto dos alfas se aproximando de 1 torna o equilíbrio singular", map[string]int{"K1": K1, "K2": K2, "a12": a12, "a21": a21})

	case "lvcomp_invasion":
		r1 := limit(1, 10)
		a12 := limit(10, 80)
		K1 := limit(500, 1000)
		K2 := limit(K1/2, K1)
		val := float64(r1) * (1.0 - (float64(a12)/100.0)*float64(K2)/float64(K1))
		ans := fmt2(val)
		q := fmt.Sprintf("A espécie 1 cresce à taxa %d e tem capacidade de suporte %d; a espécie 2 está em sua capacidade de suporte %d e exerce coeficiente de competição de %d por cento sobre a espécie 1. Qual é a taxa de crescimento per capita de invasão da espécie 1 no equilíbrio residente da espécie 2? Arredonde para duas casas decimais.", r1, K1, K2, a12)
		ex := fmt.Sprintf("Em $N_2=K_2$, a espécie 1 cresce a $r_1(1-\\alpha_{12}K_2/K_1)=%d(1-(%d/100)(%d/%d))=%s$. Valores positivos significam que a espécie 1 pode invadir e que a espécie 2 sozinha não é estável.", r1, a12, K2, K1, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "critério de invasão em um equilíbrio residente de monocultura", "taxa de crescimento igual a zero significa coexistência neutra", map[string]int{"r1": r1, "a12": a12, "K1": K1, "K2": K2})

	case "holling_type1":
		a := limit(1, 20)
		R := limit(10, 200)
		val := float64(a) * float64(R)
		ans := fmt2(val)
		q := fmt.Sprintf("Um predador de Holling Tipo I se alimenta a uma taxa linear a R com taxa de ataque a = %d e densidade de presas R = %d. Qual é sua taxa de consumo? Arredonde para duas casas decimais.", a, R)
		ex := fmt.Sprintf("O consumo Tipo I é proporcional à densidade de presas: $aR=%d\\cdot %d=%s$ presas por predador por tempo.", a, R, ans)
		return emit(kind, kp, q, ans, ex, "presas por predador por tempo", "rate", "resposta funcional de Holling Tipo I com taxa de busca constante e sem tempo de manipulação", "R = 0 dá consumo zero; predadores reais eventualmente saturam", map[string]int{"a": a, "R": R})

	case "holling_type2":
		a := limit(1, 10)
		h := limit(1, 10)
		R := limit(1, 100)
		val := float64(a*R) / (1.0 + float64(a*h*R))
		ans := fmt2(val)
		q := fmt.Sprintf("Um predador de Holling Tipo II tem taxa de ataque a = %d, tempo de manipulação h = %d e densidade de presas R = %d. Qual é sua taxa de alimentação aR/(1+ahR)? Arredonde para duas casas decimais.", a, h, R)
		ex := fmt.Sprintf("Substituindo, obtém-se $f(R)=%d\\cdot %d/(1+%d\\cdot %d\\cdot %d)=%s$ presas por predador por tempo. À medida que R cresce, a taxa se aproxima do teto de manipulação 1/h.", a, R, a, h, R, ans)
		return emit(kind, kp, q, ans, ex, "presas por predador por tempo", "rate", "resposta de Holling Tipo II com busca e tempo de manipulação", "R -> infinito se aproxima de 1/h; R pequeno é aproximadamente aR", map[string]int{"a": a, "h": h, "R": R})

	case "holling_type3":
		a := limit(1, 10)
		h := limit(1, 10)
		R := limit(1, 100)
		r2 := float64(R * R)
		val := float64(a) * r2 / (1.0 + float64(a*h)*r2)
		ans := fmt2(val)
		q := fmt.Sprintf("Um predador de Holling Tipo III tem taxa de ataque a = %d, tempo de manipulação h = %d e densidade de presas R = %d. Qual é sua taxa de alimentação a R ao quadrado/(1 + a h R ao quadrado)? Arredonde para duas casas decimais.", a, h, R)
		ex := fmt.Sprintf("Com $R^2=%d$, $f(R)=%d\\cdot %d/(1+%d\\cdot %d\\cdot %d)=%s$. O termo ao quadrado cria troca sigmoidal em baixa densidade de presas.", R*R, a, R*R, a, h, R*R, ans)
		return emit(kind, kp, q, ans, ex, "presas por predador por tempo", "rate", "resposta sigmoidal de Holling Tipo III com aprendizado ou troca de presas", "R -> infinito se aproxima de 1/h; R pequeno cresce quadraticamente", map[string]int{"a": a, "h": h, "R": R})

	case "rm_prey_eq":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		val := float64(m) / (float64(a) * float64(e-m*h))
		ans := fmt2(val)
		q := fmt.Sprintf("A dinâmica de Rosenzweig-MacArthur usa f(N)=aN/(1+ahN) com a = %d, h = %d e parâmetros do predador e = %d e m = %d. Qual é o equilíbrio de presas N* onde o crescimento do predador se anula, m/(a(e-mh))? Arredonde para duas casas decimais.", a, h, e, m)
		ex := fmt.Sprintf("Igualando $e f(N^*)=m$, obtém-se $N^*=m/[a(e-mh)]=%d/[%d(%d-%d\\cdot %d)]=%s$. A positividade exige $e>mh$.", m, a, e, m, h, ans)
		return emit(kind, kp, q, ans, ex, "prey", "count", "modelo de Rosenzweig-MacArthur com predação saturante do tipo II", "e <= mh não deixa nenhum nível positivo de presas que sustente o predador", map[string]int{"a": a, "h": h, "e": e, "m": m})

	case "rm_pred_eq":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		Nstar := float64(m) / (float64(a) * float64(e-m*h))
		K := int(Nstar) + limit(20, 200)
		r := limit(1, 10)
		val := float64(r) * Nstar * (1.0 - Nstar/float64(K)) * float64(e) / float64(m)
		ans := fmt2(val)
		q := fmt.Sprintf("Os parâmetros de Rosenzweig-MacArthur são a = %d, h = %d, e = %d, m = %d, crescimento das presas r = %d e capacidade de suporte K = %d. No equilíbrio de presas N = m/[a(e-mh)], qual é o equilíbrio do predador P = r N (1 - N/K)/f(N)? Arredonde para duas casas decimais.", a, h, e, m, r, K)
		ex := fmt.Sprintf("Aqui $N^*=%s$ e $f(N^*)=m/e$, então $P^*=rN^*(1-N^*/K)e/m=%s$.", fmt2(Nstar), ans)
		return emit(kind, kp, q, ans, ex, "predators", "count", "equilíbrio interior do modelo de Rosenzweig-MacArthur", "se N* atinge K, o equilíbrio do predador colapsa para zero", map[string]int{"a": a, "h": h, "e": e, "m": m, "r": r, "K": K})

	case "rm_hopf_K":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		Nstar := float64(m) / (float64(a) * float64(e-m*h))
		val := 2.0*Nstar + 1.0/float64(a*h)
		ans := fmt2(val)
		q := fmt.Sprintf("Para o modelo de Rosenzweig-MacArthur com taxa de ataque a = %d, tempo de manipulação h = %d, eficiência de conversão e = %d e mortalidade do predador m = %d, o equilíbrio interior perde estabilidade quando K atinge o limiar de Hopf 2N* + 1/(a h). Qual é essa capacidade de suporte crítica? Arredonde para duas casas decimais.", a, h, e, m)
		ex := fmt.Sprintf("Com $N^*=m/[a(e-mh)]=%s$, a condição de traço fornece $K_H=2N^*+1/(ah)=%s$. Aumentar K além disso produz o ciclo limite do paradoxo do enriquecimento.", fmt2(Nstar), ans)
		return emit(kind, kp, q, ans, ex, "capacidade de presas", "count", "condição de bifurcação de Hopf do modelo de Rosenzweig-MacArthur", "o enriquecimento além de K_H desestabiliza o equilíbrio de coexistência", map[string]int{"a": a, "h": h, "e": e, "m": m})

	case "mutualism_growth1":
		r1 := limit(1, 10)
		K1 := limit(500, 1000)
		b12 := limit(10, 80)
		N1 := limit(10, K1/2)
		N2 := limit(10, 200)
		val := float64(r1) * (1.0 - float64(N1)/float64(K1) + (float64(b12)/100.0)*float64(N2)/float64(K1))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma espécie mutualista facultativa 1 tem taxa de crescimento %d, capacidade de suporte %d e coeficiente de benefício %d por cento da espécie 2. Em N1 = %d e N2 = %d, qual é sua taxa de crescimento per capita r1(1 - N1/K1 + beta12 N2/K1)? Arredonde para duas casas decimais.", r1, K1, b12, N1, N2)
		ex := fmt.Sprintf("A avaliação fornece $%d(1-%d/%d+(%d/100)(%d/%d))=%s$.", r1, N1, K1, b12, N2, K1, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "mutualismo facultativo com benefício linear e autolimitação logística", "parceiro N2 igual a zero remove o benefício mutualístico", map[string]int{"r1": r1, "K1": K1, "b12": b12, "N1": N1, "N2": N2})

	case "mutualism_coexist":
		K1 := limit(200, 1000)
		K2 := limit(200, 1000)
		b12 := limit(10, 60)
		b21 := limit(10, 60)
		be12 := float64(b12) / 100.0
		be21 := float64(b21) / 100.0
		val := (float64(K1) + be12*float64(K2)) / (1.0 - be12*be21)
		ans := fmt2(val)
		q := fmt.Sprintf("Mutualistas facultativos têm capacidades de suporte %d e %d e coeficientes de benefício %d por cento e %d por cento. Qual é a densidade de equilíbrio de coexistência N1* = (K1 + beta12 K2)/(1 - beta12 beta21)? Arredonde para duas casas decimais.", K1, K2, b12, b21)
		ex := fmt.Sprintf("Resolver $N_1-\\beta_{12}N_2=K_1$ e $N_2-\\beta_{21}N_1=K_2$ fornece $N_1^*=(%d+(%d/100)%d)/(1-(%d/100)(%d/100))=%s$.", K1, b12, K2, b12, b21, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "mutualismo facultativo estável com beta12*beta21 abaixo de um", "o produto dos benefícios se aproximando de um causa crescimento descontrolado ilimitado", map[string]int{"K1": K1, "K2": K2, "b12": b12, "b21": b21})

	case "mutualism_beta_product":
		b12 := limit(10, 80)
		b21 := limit(10, 80)
		val := (float64(b12) / 100.0) * (float64(b21) / 100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("Dois mutualistas facultativos têm coeficientes de benefício beta12 = %d por cento e beta21 = %d por cento. Qual é o produto adimensional beta12 beta21 que decide se a coexistência linear permanece estável? Dê quatro casas decimais.", b12, b21)
		ex := fmt.Sprintf("Converter as porcentagens em decimais fornece $(%d/100)(%d/100)=%s$. Um produto abaixo de um impede que o mutualismo se descontrole.", b12, b21, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "teste de estabilidade para mutualismo facultativo simétrico e assimétrico", "produto igual a um é a fronteira de descontrole", map[string]int{"b12": b12, "b21": b21})

	case "chemostat_mu":
		muMax := limit(10, 100)
		Ks := limit(1, 50)
		S := limit(1, 100)
		val := (float64(muMax) / 100.0) * float64(S) / (float64(Ks) + float64(S))
		ans := fmt4(val)
		q := fmt.Sprintf("O crescimento de Monod tem taxa específica máxima %d por cento por hora, constante de meia saturação %d e concentração de substrato %d. Qual é a taxa específica de crescimento mu = mu max vezes S/(Ks + S) por hora? Dê quatro casas decimais.", muMax, Ks, S)
		ex := fmt.Sprintf("Substituir fornece $(%d/100)\\cdot %d/(%d+%d)=%s$ por hora.", muMax, S, Ks, S, ans)
		return emit(kind, kp, q, ans, ex, "por hora", "tempo inverso", "crescimento limitado por substrato de Monod em um quimiostato bem misturado", "S = Ks fornece metade da taxa específica máxima", map[string]int{"muMax": muMax, "Ks": Ks, "S": S})

	case "chemostat_residual_substrate":
		muMax := limit(20, 100)
		D := limit(1, muMax-1)
		Ks := limit(1, 50)
		val := float64(D*Ks) / float64(muMax-D)
		ans := fmt2(val)
		q := fmt.Sprintf("Um quimiostato tem taxa específica máxima de crescimento %d por cento por hora, taxa de diluição %d por cento por hora e constante de Monod %d. Qual é a concentração residual de substrato S* = D Ks/(mu max - D) no estado estacionário? Arredonde para duas casas decimais.", muMax, D, Ks)
		ex := fmt.Sprintf("Igualar a taxa de diluição ao crescimento de Monod fornece $S^*=%d\\cdot %d/(%d-%d)=%s$. A lavagem ocorre quando D atinge mu_max.", D, Ks, muMax, D, ans)
		return emit(kind, kp, q, ans, ex, "unidades de substrato", "concentration", "estado estacionário abaixo da lavagem com D < mu_max", "D se aproximando de mu_max leva o substrato residual ao infinito", map[string]int{"muMax": muMax, "D": D, "Ks": Ks})

	case "chemostat_biomass":
		Y := limit(10, 90)
		Ks := limit(1, 50)
		muMax := limit(20, 100)
		D := limit(1, muMax/2)
		if D > 20 {
			D = 20
		}
		Sstar := float64(D*Ks) / float64(muMax-D)
		S0 := int(Sstar) + limit(5, 100)
		val := (float64(Y) / 100.0) * (float64(S0) - Sstar)
		ans := fmt2(val)
		q := fmt.Sprintf("Um quimiostato tem rendimento %d por cento, substrato de alimentação %d, constante de Monod %d, taxa máxima de crescimento %d por cento por hora e taxa de diluição %d por cento por hora. Qual é a biomassa no estado estacionário X = Y(S0 - S) com S = D Ks/(mu max - D)? Arredonde para duas casas decimais.", Y, S0, Ks, muMax, D)
		ex := fmt.Sprintf("Primeiro $S^*=%d\\cdot %d/(%d-%d)=%s$, depois $X^*=(%d/100)(%d-%s)=%s$.", D, Ks, muMax, D, fmt2(Sstar), Y, S0, fmt2(Sstar), ans)
		return emit(kind, kp, q, ans, ex, "unidades de biomassa", "concentration", "formação de biomassa com rendimento constante a partir do substrato limitante consumido", "se a alimentação for igual ao substrato residual, a biomassa é zero", map[string]int{"Y": Y, "S0": S0, "Ks": Ks, "muMax": muMax, "D": D})

	case "levins_eq":
		c := limit(10, 80)
		e := limit(1, c-1)
		val := 100.0 * (1.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("No modelo de metapopulação de Levins dp/dt = cp(1-p) - ep com taxa de colonização c = %d por cento e taxa de extinção e = %d por cento, qual porcentagem de manchas está ocupada no equilíbrio não nulo? Arredonde para duas casas decimais.", c, e)
		ex := fmt.Sprintf("O equilíbrio não nulo é $p^*=1-e/c=1-%d/%d$, que é %s por cento das manchas.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Ocupação de manchas de Levins com chuva de propágulos e extinção constante", "c <= e prevê extinção regional", map[string]int{"c": c, "e": e})

	case "levins_empty":
		c := limit(10, 80)
		e := limit(1, c-1)
		val := 100.0 * float64(e) / float64(c)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma metapopulação de Levins tem taxa de colonização de %d por cento e taxa de extinção de %d por cento. No equilíbrio não nulo, qual porcentagem das manchas está vazia? Arredonde para duas casas decimais.", c, e)
		ex := fmt.Sprintf("As manchas vazias totalizam $1-p^*=e/c=%d/%d$, que é %s por cento.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Equilíbrio de Levins com estados de mancha vazia e ocupada", "e = c não deixa manchas ocupadas", map[string]int{"c": c, "e": e})

	case "levins_rate":
		c := limit(10, 80)
		e := limit(1, c-1)
		p := limit(10, 90)
		pv := float64(p) / 100.0
		val := (float64(c)/100.0)*pv*(1.0-pv) - (float64(e)/100.0)*pv
		ans := fmt4(val)
		q := fmt.Sprintf("No modelo de Levins com taxa de colonização de %d por cento e taxa de extinção de %d por cento, qual é a taxa líquida de variação dp/dt na ocupação atual de %d por cento? Dê quatro casas decimais.", c, e, p)
		ex := fmt.Sprintf("Calculando $dp/dt=(%d/100)(%d/100)(1-%d/100)-(%d/100)(%d/100)=%s$ por unidade de tempo.", c, p, p, e, p, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "dinâmica instantânea de ocupação de Levins fora do equilíbrio", "dp/dt se anula na ocupação de equilíbrio", map[string]int{"c": c, "e": e, "p": p})

	case "hab_loss_eq":
		c := limit(5, 100)
		e := limit(1, c-1)
		maxH := int(100.0*(1.0-float64(e)/float64(c))) - 3
		if maxH < 0 {
			maxH = 0
		}
		h := limit(0, maxH)
		val := 100.0 * (1.0 - float64(h)/100.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma metapopulação de Levins em uma paisagem com %d por cento de habitat destruído tem taxa de colonização %d e taxa de extinção %d por ano. Qual porcentagem das manchas restantes da paisagem está ocupada no equilíbrio? Arredonde para duas casas decimais.", h, c, e)
		ex := fmt.Sprintf("A perda de habitat reduz a colonização disponível para $(1-h)p$, então $p^*=1-h-e/c=1-%d/100-%d/%d$, que é %s por cento.", h, e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Modelo de Levins com fração h de habitat permanentemente destruído", "h no limiar de extinção leva p* a zero", map[string]int{"c": c, "e": e, "h": h})

	case "hab_extinction_threshold":
		c := limit(5, 100)
		e := limit(1, c-1)
		val := 100.0 * (1.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma metapopulação tem taxa de colonização %d e taxa de extinção %d por ano em uma paisagem intacta. Qual porcentagem de destruição de habitat é o limiar de extinção h crítico = 1 - e/c? Arredonde para duas casas decimais.", c, e)
		ex := fmt.Sprintf("O limiar ocorre quando $1-h-e/c=0$, dando $h_c=1-%d/%d$, que é %s por cento do habitat.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "por cento de habitat perdido", "dimensionless", "Metapopulação de Levins com perda permanente de habitat", "perda além de h_c força a extinção regional", map[string]int{"c": c, "e": e})

	case "hab_relaxation_time":
		c := limit(5, 100)
		e := limit(1, c-1)
		maxH := int(100.0*(1.0-float64(e)/float64(c))) - 4
		if maxH < 0 {
			maxH = 0
		}
		h := limit(0, maxH)
		ps := 1.0 - float64(h)/100.0 - float64(e)/float64(c)
		val := 1.0 / (float64(c) * ps)
		ans := fmt2(val)
		q := fmt.Sprintf("Após a destruição de %d por cento do habitat, uma metapopulação de Levins tem taxa de colonização %d e taxa de extinção %d por ano. No novo equilíbrio positivo, qual é a constante de tempo de relaxação linear 1/[c(1-h-e/c)] em anos? Arredonde para duas casas decimais.", h, c, e)
		ex := fmt.Sprintf("Linearizando em torno de $p^*=%s$ obtém-se taxa de decaimento $c p^*=c(1-h-e/c)$, então a constante de tempo é $1/(%s)=%s$ anos.", fmt4(ps), fmt4(float64(c)*ps), ans)
		return emit(kind, kp, q, ans, ex, "years", "time", "decaimento linearizado da dívida de extinção em direção ao equilíbrio pós-perda", "próximo ao limiar de extinção o tempo de relaxação diverge", map[string]int{"c": c, "e": e, "h": h})

	case "comm_trace":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		val := float64(-(a + d))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma comunidade de duas espécies tem matriz jacobiana [[-%d, %d], [%d, -%d]]. Qual é o seu traço? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("O traço é a soma das entradas da diagonal: $-%d + (-%d) = %s$. Traço negativo contribui para a estabilidade local.", a, d, ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "jacobiana da comunidade linearizada em um equilíbrio interior", "ambas as entradas da diagonal devem ser negativas para autorregulação estável", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "comm_det":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		val := float64(a*d - b*c)
		ans := fmt2(val)
		q := fmt.Sprintf("A jacobiana de uma comunidade de duas espécies é [[-%d, %d], [%d, -%d]]. Qual é o seu determinante? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("O determinante é $(-%d)(-%d)-(%d)(%d)=%d-%d=%s$. Determinante positivo e traço negativo juntos dão estabilidade local.", a, d, b, c, a*d, b*c, ans)
		return emit(kind, kp, q, ans, ex, "por tempo ao quadrado", "tempo inverso ao quadrado", "determinante da jacobiana de comunidade de duas espécies", "det = 0 marca um autovalor nulo e perda de hiperbolicidade", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "comm_dominant_eig":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		disc := float64((a-d)*(a-d) + 4*b*c)
		val := (-(float64(a + d)) + math.Sqrt(disc)) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("A jacobiana de uma comunidade de duas espécies é [[-%d, %d], [%d, -%d]]. Qual é a parte real do autovalor mais próximo de zero, ou seja, [-(a+d) + sqrt((a-d) ao quadrado + 4bc)]/2? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("Com traço $-(a+d)=-%d$ e discriminante $(%d-%d)^2+4(%d)(%d)=%s$, a parte real dominante é %s.", a+d, a, d, b, c, fmtClean(disc), ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "autovalores do jacobiano de uma comunidade de duas espécies", "parte real dominante negativa significa estabilidade assintótica local", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "may_complexity":
		S := limit(5, 100)
		C := limit(5, 50)
		sigma := limit(5, 50)
		val := (float64(sigma) / 100.0) * math.Sqrt(float64(S)*float64(C)/100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("Uma teia alimentar aleatória tem %d espécies, conectância de %d por cento e intensidade de interação de %d por cento. Qual é o parâmetro de complexidade de May sigma sqrt(S C)? Dê quatro casas decimais.", S, C, sigma)
		ex := fmt.Sprintf("Usando conectância $C=%d/100$, $\\sigma\\sqrt{SC}=(%d/100)\\sqrt{%d\\cdot %d/100}=%s$. Valores abaixo de um preveem estabilidade local na aproximação de matriz aleatória.", C, sigma, S, C, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "critério de estabilidade de matriz aleatória de May para uma grande comunidade aleatória", "mais espécies ou ligações mais fortes empurram o parâmetro acima de um", map[string]int{"S": S, "C": C, "sigma": sigma})

	case "may_critical_sigma":
		S := limit(5, 100)
		C := limit(5, 50)
		val := 1.0 / math.Sqrt(float64(S)*float64(C)/100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("Para uma teia alimentar aleatória com %d espécies e conectância de %d por cento, qual é a intensidade de interação crítica sigma crítica = 1/sqrt(S C) acima da qual o limite de May prevê instabilidade? Dê quatro casas decimais.", S, C)
		ex := fmt.Sprintf("Com $S=%d$ e $C=%d/100$, $\\sigma_c=1/\\sqrt{%d\\cdot %d/100}=%s$.", S, C, S, C, ans)
		return emit(kind, kp, q, ans, ex, "intensidade de interação", "rate", "limite assintótico de matriz aleatória de May", "S ou C maiores reduzem a intensidade de interação permitida", map[string]int{"S": S, "C": C})

	case "may_max_species":
		sigma := limit(5, 50)
		C := limit(5, 50)
		val := 1e6 / (float64(sigma*sigma) * float64(C))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma comunidade ecológica aleatória tem intensidade de interação de %d por cento e conectância de %d por cento. Segundo o limite de May, quantas espécies no máximo podem permanecer estáveis antes que sigma sqrt(S C) atinja um? Arredonde para duas casas decimais.", sigma, C)
		ex := fmt.Sprintf("Resolver $\\sigma\\sqrt{SC}=1$ dá $S_c=1/(\\sigma^2 C)=1/[(%d/100)^2(%d/100)]=%s$ espécies.", sigma, C, ans)
		return emit(kind, kp, q, ans, ex, "species", "count", "inversão do limite de estabilidade de May para riqueza de espécies", "interações mais fortes ou maior conectância reduzem a riqueza máxima estável", map[string]int{"sigma": sigma, "C": C})
	}
	return emit(kind, kp, "Família de interação não tratada.", "0", "Nenhum modelo está associado a esta família.", "nenhum", "nenhum", "unknown", "unknown", nil)
}
