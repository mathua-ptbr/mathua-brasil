package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func queueingConcepts() []orGen {
	return []orGen{
		{id: "or.q.kendall_little", label: "Notação de Kendall e lei de Little", gen: genKendallLittle},
		{id: "or.q.mm1", label: "Fila M/M/1 de nascimento e morte e estabilidade", gen: genMM1},
		{id: "or.q.mmc", label: "Filas M/M/c com múltiplos servidores e fórmula Erlang C", gen: genMMC},
		{id: "or.q.finite_erlang_b", label: "Sistemas M/M/c/K com buffer finito e perdas Erlang B", gen: genFiniteErlangB},
		{id: "or.q.mg1_pk", label: "Fila M/G/1 e fórmula de Pollaczek-Khinchine", gen: genMG1PK},
		{id: "or.q.priority_queues", label: "Filas com prioridade não preemptiva e regra c-mu", gen: genPriorityQueues},
		{id: "or.q.burke_tandem", label: "Teorema de Burke e filas exponenciais em tandem", gen: genBurkeTandem},
		{id: "or.q.jackson_open", label: "Redes de filas de Jackson abertas", gen: genJacksonOpen},
		{id: "or.q.closed_gordon_newell", label: "Redes de filas fechadas e análise de valor médio", gen: genClosedGordonNewell},
		{id: "or.q.kingman_heavy_traffic", label: "Aproximação de Kingman para G/G/1 e tráfego intenso", gen: genKingman},
	}
}

func genKendallLittle(kp int) generator.Problem {
	switch kp {
	case 1:
		lam := limit(2, 60)
		W := limit(5, 120)
		L := float64(lam*W) / 60.0
		ctx := pickStr([]string{"sala de espera de clínica", "balcão de atendimento", "central de atendimento", "oficina de reparos", "fila de caixa"})
		q := fmt.Sprintf("Em um %s modelado como fila estacionária, as chegadas somam em média %d clientes por hora e cada cliente passa em média %d minutos no sistema. Use a lei de Little para calcular o número médio de clientes no sistema no longo prazo.", ctx, lam, W)
		ex := fmt.Sprintf("Converta o tempo de permanência para horas: %d/60 hora. A lei de Little dá $L = \\lambda W = %d \\times %d/60 = %.2f$ clientes.", W, lam, W, L)
		return mkF2("little_l_from_lambda_w", kp, q, L, ex, map[string]int{"lam": lam, "W": W}, "customers")
	case 2:
		lam := limit(2, 60)
		L := limit(1, 80)
		W := 60.0 * float64(L) / float64(lam)
		ctx := pickStr([]string{"balcão de suporte ao cliente", "fila de tickets", "ambulatório", "agência bancária", "centro de distribuição"})
		q := fmt.Sprintf("Um %s tem taxa média de chegada de %d clientes por hora e número médio no sistema ao longo do tempo de %d. Calcule o tempo médio no sistema em minutos usando a lei de Little.", ctx, lam, L)
		ex := fmt.Sprintf("A lei de Little dá $W = L/\\lambda = %d/%d$ horas, que é $60 \\times %d/%d = %.2f$ minutos.", L, lam, L, lam, W)
		return mkF2("little_w_from_l_lambda", kp, q, W, ex, map[string]int{"lam": lam, "L": L}, "minutes")
	default:
		lam := limit(2, 60)
		Wq := limit(1, 90)
		Lq := float64(lam*Wq) / 60.0
		ctx := pickStr([]string{"central de ajuda", "fila de despacho", "fila de pagamento", "recepção de laboratório", "balcão de atendimento"})
		q := fmt.Sprintf("Em um %s, os clientes chegam a uma taxa média de %d por hora e esperam na fila por %d minutos em média antes do início do atendimento. Aplique a lei de Little à própria fila para encontrar o comprimento médio da fila.", ctx, lam, Wq)
		ex := fmt.Sprintf("O tempo de espera é %d/60 hora, então a versão da lei de Little para a fila dá $L_q = \\lambda W_q = %d \\times %d/60 = %.2f$ clientes esperando.", Wq, lam, Wq, Lq)
		return mkF2("little_lq_from_lambda_wq", kp, q, Lq, ex, map[string]int{"lam": lam, "Wq": Wq}, "customers")
	}
}

func genMM1(kp int) generator.Problem {
	switch kp {
	case 1:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		rho := float64(lam) / float64(mu)
		ctx := pickStr([]string{"fila de impressão com servidor único", "cartório com um único atendente", "cabine de pedágio de faixa única", "lavagem de carro com uma única baia", "café com um único balcão"})
		q := fmt.Sprintf("Um %s é modelado como M/M/1 com taxa de chegada de %d tarefas por hora e taxa de serviço de %d tarefas por hora. Calcule a intensidade de tráfego $\\rho = \\lambda/\\mu$.", ctx, lam, mu)
		ex := fmt.Sprintf("A intensidade de tráfego é $\\lambda/\\mu = %d/%d = %.2f$. A estabilidade exige $\\rho < 1$, o que é válido aqui.", lam, mu, rho)
		return mkF2("mm1_utilization", kp, q, rho, ex, map[string]int{"lam": lam, "mu": mu}, "dimensionless")
	case 2:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		L := float64(lam) / float64(mu-lam)
		q := fmt.Sprintf("Uma fila M/M/1 tem taxa de chegada de %d tarefas por hora e taxa de serviço de %d tarefas por hora. Calcule o número esperado de tarefas no sistema $L = \\lambda/(\\mu-\\lambda)$.", lam, mu)
		ex := fmt.Sprintf("O número médio no sistema é $L = %d/(%d - %d) = %.2f$ tarefas.", lam, mu, lam, L)
		return mkF2("mm1_mean_system", kp, q, L, ex, map[string]int{"lam": lam, "mu": mu}, "jobs")
	default:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		Lq := float64(lam*lam) / float64(mu*(mu-lam))
		q := fmt.Sprintf("Uma fila M/M/1 tem taxa de chegada de %d tarefas por hora e taxa de serviço de %d tarefas por hora. Calcule o número esperado de tarefas esperando na fila $L_q = \\lambda^2/(\\mu(\\mu-\\lambda))$.", lam, mu)
		ex := fmt.Sprintf("O comprimento da fila é $L_q = %d^2/(%d \\times (%d - %d)) = %.2f$ tarefas.", lam, mu, mu, lam, Lq)
		return mkF2("mm1_mean_queue", kp, q, Lq, ex, map[string]int{"lam": lam, "mu": mu}, "jobs")
	}
}

func mmcP0(lam, mu, c int) (p0, last, rho float64) {
	a := float64(lam) / float64(mu)
	rho = float64(lam) / float64(c*mu)
	sum := 0.0
	term := 1.0
	for n := 0; n < c; n++ {
		if n > 0 {
			term *= a / float64(n)
		}
		sum += term
	}
	last = term * a / float64(c)
	p0 = 1.0 / (sum + last/(1.0-rho))
	return p0, last, rho
}

func genMMC(kp int) generator.Problem {
	c := limit(2, 4)
	mu := limit(4, 20)
	lo := int(math.Ceil(0.4 * float64(c*mu)))
	hi := int(math.Floor(0.85 * float64(c*mu)))
	if lo < 1 {
		lo = 1
	}
	if hi <= lo {
		hi = lo + 1
	}
	if hi >= c*mu {
		hi = c*mu - 1
	}
	if hi < lo {
		hi = lo
	}
	lam := limit(lo, hi)
	p0, last, rho := mmcP0(lam, mu, c)
	switch kp {
	case 1:
		q := fmt.Sprintf("Uma fila M/M/%d tem taxa de chegada de %d clientes por hora e cada servidor trabalha a uma taxa de %d clientes por hora. Calcule a utilização por servidor $\\rho = \\lambda/(c\\mu)$.", c, lam, mu)
		ex := fmt.Sprintf("A capacidade total de serviço é %d vezes %d = %d clientes por hora, então a utilização é %d/%d = %.2f.", c, mu, c*mu, lam, c*mu, rho)
		return mkF2("mmc_utilization", kp, q, rho, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "dimensionless")
	case 2:
		q := fmt.Sprintf("Uma fila M/M/%d tem taxa de chegada de %d clientes por hora e cada um de seus %d servidores trabalha a uma taxa de %d clientes por hora. Calcule a probabilidade de sistema vazio $P_0$.", c, lam, c, mu)
		ex := fmt.Sprintf("Com carga oferecida $a = \\lambda/\\mu = %.4f$ e $\\rho = %.4f$, $P_0 = [\\sum_{n=0}^{%d-1} a^n/n! + a^{%d}/(%d!(1-\\rho))]^{-1} = %.4f$.", float64(lam)/float64(mu), rho, c, c, c, p0)
		return mkF4("mmc_p0", kp, q, p0, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "probability")
	default:
		erlangC := last / (1.0 - rho) * p0
		q := fmt.Sprintf("Uma fila M/M/%d tem taxa de chegada de %d clientes por hora e cada um de seus %d servidores trabalha a uma taxa de %d clientes por hora. Calcule a probabilidade Erlang C de que uma chegada espere, $C = \\frac{a^c}{c!(1-\\rho)}P_0$.", c, lam, c, mu)
		ex := fmt.Sprintf("Usando $a = %.4f$, $\\rho = %.4f$ e $P_0 = %.4f$, a probabilidade Erlang C é %.4f.", float64(lam)/float64(mu), rho, p0, erlangC)
		return mkF4("mmc_erlang_c", kp, q, erlangC, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "probability")
	}
}

func erlangB(a, c int) float64 {
	sum := 1.0
	term := 1.0
	for n := 1; n <= c; n++ {
		term *= float64(a) / float64(n)
		sum += term
	}
	return term / sum
}

func genFiniteErlangB(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		c := limit(1, 6)
		if c > a {
			c = a
		}
		B := erlangB(a, c)
		ctx := pickStr([]string{"grupo de troncos", "central de chamadas de emergência", "conjunto de enlaces de satélite", "mesa telefônica de hospital", "linha de reservas", "banco de canais de rádio", "central telefônica", "linha direta de atendimento"})
		q := fmt.Sprintf("Um sistema com perdas modelado por Erlang B tem %s com %d servidores e carga oferecida de %d erlangs. Calcule a probabilidade de bloqueio $B(c,a)$.", ctx, c, a)
		ex := fmt.Sprintf("Erlang B é $(a^c/c!)/\\sum_{n=0}^{c} a^n/n!$. Com a = %d e c = %d isso é igual a %.4f.", a, c, B)
		return mkF4("erlang_b_blocking", kp, q, B, ex, map[string]int{"a": a, "c": c}, "probability")
	default:
		mu := limit(10, 40)
		lam := limit((7*mu)/10, (95*mu)/100)
		if lam >= mu {
			lam = mu - 1
		}
		K := limit(2, 6)
		rho := float64(lam) / float64(mu)
		pblock := (1.0 - rho) * math.Pow(rho, float64(K)) / (1.0 - math.Pow(rho, float64(K+1)))
		if kp == 2 {
			q := fmt.Sprintf("Uma fila M/M/1/%d com buffer finito tem taxa de chegada de %d clientes por hora, taxa de serviço de %d clientes por hora e capacidade de buffer %d. Calcule a probabilidade de bloqueio $P_K$ de que uma chegada encontre o sistema cheio.", K, lam, mu, K)
			ex := fmt.Sprintf("A intensidade de tráfego é $\\rho = %d/%d = %.4f$. A probabilidade de perda com buffer finito é $(1-\\rho)\\rho^K/(1-\\rho^{K+1}) = %.4f$.", lam, mu, rho, pblock)
			return mkF4("finite_buffer_pk_blocking", kp, q, pblock, ex, map[string]int{"lam": lam, "mu": mu, "K": K}, "probability")
		}
		eff := float64(lam) * (1.0 - pblock)
		q := fmt.Sprintf("Uma fila M/M/1/%d com buffer finito tem taxa de chegada de %d clientes por hora, taxa de serviço de %d clientes por hora e capacidade de buffer %d. Calcule a vazão efetiva $\\lambda(1-P_K)$.", K, lam, mu, K)
		ex := fmt.Sprintf("A probabilidade de bloqueio é $P_K = %.4f$, então a vazão admitida é %d vezes (1 - %.4f) = %.2f clientes por hora.", pblock, lam, pblock, eff)
		return mkF2("finite_buffer_throughput", kp, q, eff, ex, map[string]int{"lam": lam, "mu": mu, "K": K}, "clientes por hora")
	}
}

func genMG1PK(kp int) generator.Problem {
	s := limit(1, 10)
	mu := 60.0 / float64(s)
	maxLam := int(math.Floor(0.85 * mu))
	if maxLam < 1 {
		maxLam = 1
	}
	lam := limit(1, maxLam)
	cs2 := limit(0, 4)
	if kp == 3 {
		v := limit(1, 40)
		rho := float64(lam) * float64(s) / 60.0
		Wq := (float64(lam) / 60.0) * float64(v+s*s) / (2.0 * (1.0 - rho))
		q := fmt.Sprintf("Uma fila M/G/1 recebe %d chegadas por hora. O tempo de serviço tem média %d minutos e variância %d minutos ao quadrado. Aplique a fórmula de Pollaczek-Khinchine para calcular o tempo médio de espera na fila em minutos.", lam, s, v)
		ex := fmt.Sprintf("Aqui $\\rho = %d \\times %d/60 = %.4f$ e $E[S^2] = %d + %d^2 = %d$ minutos ao quadrado. Então $W_q = (\\lambda/60)E[S^2]/(2(1-\\rho)) = %.2f$ minutos.", lam, s, rho, v, s, v+s*s, Wq)
		return mkF2("mg1_pk_wq_variance", kp, q, Wq, ex, map[string]int{"lam": lam, "s": s, "v": v}, "minutes")
	}
	rho := float64(lam) * float64(s) / 60.0
	WqHr := rho * float64(1+cs2) / (2.0 * (mu - float64(lam)))
	WqMin := 60.0 * WqHr
	if kp == 1 {
		q := fmt.Sprintf("Uma fila M/G/1 tem %d chegadas por hora, tempo médio de serviço de %d minutos e coeficiente de variação ao quadrado do serviço igual a %d. Calcule o tempo médio de espera na fila em minutos usando a fórmula do valor médio de Pollaczek-Khinchine.", lam, s, cs2)
		ex := fmt.Sprintf("Com $\\rho = %.4f$ e $\\mu = %.2f$ por hora, $W_q = \\rho(1+C_s^2)/(2(\\mu-\\lambda)) = %.4f$ horas = %.2f minutos.", rho, mu, WqHr, WqMin)
		return mkF2("mg1_pk_wq_cv", kp, q, WqMin, ex, map[string]int{"lam": lam, "s": s, "cs2": cs2}, "minutes")
	}
	Lq := float64(lam) * WqHr
	q := fmt.Sprintf("Uma fila M/G/1 tem %d chegadas por hora, tempo médio de serviço de %d minutos e coeficiente de variação ao quadrado do serviço igual a %d. Calcule o número médio de clientes esperando na fila $L_q = \\lambda W_q$.", lam, s, cs2)
	ex := fmt.Sprintf("A utilização é $\\rho = %.4f$ e o tempo médio de espera na fila é $W_q = %.4f$ horas. A lei de Little fornece $L_q = %d \\times %.4f = %.2f$ trabalhos.", rho, WqHr, lam, WqHr, Lq)
	return mkF2("mg1_pk_lq", kp, q, Lq, ex, map[string]int{"lam": lam, "s": s, "cs2": cs2}, "jobs")
}

func genPriorityQueues(kp int) generator.Problem {
	switch kp {
	case 1:
		c1 := limit(1, 50)
		mu1 := limit(1, 50)
		c2 := limit(1, 50)
		mu2 := limit(1, 50)
		diff := c1*mu1 - c2*mu2
		q := fmt.Sprintf("Uma fila de prioridade com um único servidor contém duas classes de trabalhos. A classe 1 tem custo de espera de %d por hora e taxa de serviço de %d trabalhos por hora; a classe 2 tem custo de espera de %d por hora e taxa de serviço de %d trabalhos por hora. Calcule a diferença dos índices c-mu $(c_1\\mu_1 - c_2\\mu_2)$ que ordena suas prioridades.", c1, mu1, c2, mu2)
		ex := fmt.Sprintf("A classe 1 tem índice %d vezes %d = %d e a classe 2 tem índice %d vezes %d = %d. A diferença é %d e o sinal positivo favorece a classe 1.", c1, mu1, c1*mu1, c2, mu2, c2*mu2, diff)
		return mkInt("priority_cmu_difference", kp, q, diff, ex, map[string]int{"c1": c1, "mu1": mu1, "c2": c2, "mu2": mu2}, "taxa de custo")
	case 2:
		mu1 := limit(10, 50)
		mu2 := limit(10, 50)
		lam1 := limit(1, mu1/2)
		lam2 := limit(1, mu2/2)
		w0 := 60.0 * (float64(lam1)/float64(mu1*mu1) + float64(lam2)/float64(mu2*mu2))
		q := fmt.Sprintf("Uma fila de prioridade não preemptiva tem duas classes com chegadas de Poisson e serviço exponencial. A classe 1 tem taxa de chegada %d e taxa de serviço %d por hora; a classe 2 tem taxa de chegada %d e taxa de serviço %d por hora. Calcule o tempo médio de serviço residual $W_0$ visto por uma nova chegada em minutos.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("Para serviço exponencial $W_0 = \\sum \\lambda_k/\\mu_k^2 = %d/%d^2 + %d/%d^2 = %.4f$ horas = %.2f minutos.", lam1, mu1, lam2, mu2, w0/60.0, w0)
		return mkF2("priority_residual_wait", kp, q, w0, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "minutes")
	default:
		mu1 := limit(20, 60)
		mu2 := limit(20, 60)
		lam1 := 0
		lam2 := 0
		for {
			lam1 = limit(1, mu1/2)
			lam2 = limit(1, mu2/3)
			if float64(lam1)/float64(mu1)+float64(lam2)/float64(mu2) < 0.95 {
				break
			}
		}
		rho1 := float64(lam1) / float64(mu1)
		w0min := 60.0 * (float64(lam1)/float64(mu1*mu1) + float64(lam2)/float64(mu2*mu2))
		w1 := w0min / (1.0 - rho1)
		q := fmt.Sprintf("Uma fila de prioridade não preemptiva atende a classe 1 antes da classe 2. A classe 1 tem taxa de chegada %d e taxa de serviço %d por hora; a classe 2 tem taxa de chegada %d e taxa de serviço %d por hora. Ambas as classes têm serviço exponencial. Calcule o tempo médio de espera da classe 1 antes do serviço em minutos.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("A espera residual é $W_0 = %.2f$ minutos e a utilização da classe 1 é $\\rho_1 = %d/%d = %.4f$. A espera média de alta prioridade é $W_1 = W_0/(1-\\rho_1) = %.2f$ minutos.", w0min, lam1, mu1, rho1, w1)
		return mkF2("priority_high_class_wait", kp, q, w1, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "minutes")
	}
}

func genBurkeTandem(kp int) generator.Problem {
	mu1 := limit(10, 60)
	mu2 := limit(10, 60)
	lam := limit(1, minInt(mu1, mu2)-1)
	rho1 := float64(lam) / float64(mu1)
	rho2 := float64(lam) / float64(mu2)
	switch kp {
	case 1:
		p0 := 1.0 - rho2
		q := fmt.Sprintf("Duas filas M/M/1 estáveis estão dispostas em série. Chegadas externas entram na primeira fila a uma taxa de %d por hora; as taxas de serviço são %d por hora no primeiro estágio e %d por hora no segundo. Pelo teorema de Burke, o processo de saída do primeiro estágio é de Poisson, então calcule a probabilidade de a segunda fila estar vazia.", lam, mu1, mu2)
		ex := fmt.Sprintf("O teorema de Burke torna a segunda fila uma M/M/1 com taxa de chegada %d e taxa de serviço %d. Sua utilização é %.4f, então $P_0 = 1 - \\rho_2 = %.2f$.", lam, mu2, rho2, p0)
		return mkF2("burke_tandem_p0_second", kp, q, p0, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "probability")
	case 2:
		L := rho1/(1.0-rho1) + rho2/(1.0-rho2)
		q := fmt.Sprintf("Um par em tandem de filas M/M/1 recebe chegadas externas a uma taxa de %d por hora. As taxas de serviço dos estágios são %d e %d por hora. Usando o teorema de Burke para tratar as saídas como Poisson, calcule o número total esperado de clientes nas duas filas.", lam, mu1, mu2)
		ex := fmt.Sprintf("As utilizações são %.4f e %.4f. Os tamanhos médios dos sistemas são $L_1 = %.4f$ e $L_2 = %.4f$, totalizando %.2f clientes.", rho1, rho2, rho1/(1-rho1), rho2/(1-rho2), L)
		return mkF2("burke_tandem_total_system", kp, q, L, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "customers")
	default:
		W := 60.0 * (1.0/(float64(mu1)-float64(lam)) + 1.0/(float64(mu2)-float64(lam)))
		q := fmt.Sprintf("Um par em tandem de filas M/M/1 recebe chegadas a uma taxa de %d por hora. As taxas de serviço dos estágios são %d e %d por hora. Calcule o tempo médio total no sistema de dois estágios em minutos.", lam, mu1, mu2)
		ex := fmt.Sprintf("Cada estágio é uma fila M/M/1 pelo teorema de Burke. Os tempos médios dos estágios são 60/(%d-%d) e 60/(%d-%d) minutos, então o tempo total é %.2f minutos.", mu1, lam, mu2, lam, W)
		return mkF2("burke_tandem_total_time", kp, q, W, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "minutes")
	}
}

func genJacksonOpen(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(5, 50)
		r2 := limit(5, 50)
		p := limit(10, 90)
		lam2 := float64(r2) + float64(p)*float64(r1)/100.0
		q := fmt.Sprintf("Uma rede de Jackson aberta tem dois nós. As chegadas externas são %d por hora no nó 1 e %d por hora no nó 2. Uma fração de %d por cento das saídas do nó 1 é encaminhada para o nó 2 e o restante deixa a rede. Resolva a equação de tráfego para a taxa de chegada total $\\lambda_2$ no nó 2.", r1, r2, p)
		ex := fmt.Sprintf("O nó 2 recebe chegadas externas %d mais o fluxo encaminhado de %d por cento de %d, que é %.2f. Assim, $\\lambda_2 = %d + %.2f = %.2f$ por hora.", r2, p, r1, float64(p)*float64(r1)/100.0, r2, float64(p)*float64(r1)/100.0, lam2)
		return mkF2("jackson_traffic_node2", kp, q, lam2, ex, map[string]int{"r1": r1, "r2": r2, "p": p}, "chegadas por hora")
	case 2:
		r1 := limit(5, 30)
		r2 := limit(5, 30)
		p := limit(10, 90)
		lam2 := float64(r2) + float64(p)*float64(r1)/100.0
		mu2 := int(math.Ceil(lam2)) + limit(2, 30)
		rho := lam2 / float64(mu2)
		q := fmt.Sprintf("Uma rede de Jackson aberta encaminha uma fração de %d por cento das saídas do nó 1 para o nó 2. As taxas de chegada externas são %d no nó 1 e %d no nó 2 por hora. O nó 2 tem taxa de serviço %d por hora. Calcule a utilização do nó 2 $\\rho_2 = \\lambda_2/\\mu_2$.", p, r1, r2, mu2)
		ex := fmt.Sprintf("A equação de tráfego fornece $\\lambda_2 = %d + (%d/100)\\times%d = %.2f$. Dividindo pela taxa de serviço %d obtém-se a utilização %.2f.", r2, p, r1, lam2, mu2, rho)
		return mkF2("jackson_node_utilization", kp, q, rho, ex, map[string]int{"r1": r1, "r2": r2, "p": p, "mu2": mu2}, "dimensionless")
	default:
		mu1 := limit(10, 60)
		mu2 := limit(10, 60)
		lam1 := limit(1, mu1-1)
		lam2 := limit(1, mu2-1)
		rho1 := float64(lam1) / float64(mu1)
		rho2 := float64(lam2) / float64(mu2)
		bothEmpty := (1.0 - rho1) * (1.0 - rho2)
		q := fmt.Sprintf("Uma rede de Jackson aberta tem dois nós com um único servidor e distribuições estacionárias independentes na forma de produto. O nó 1 tem taxa de chegada %d e taxa de serviço %d por hora; o nó 2 tem taxa de chegada %d e taxa de serviço %d por hora. Calcule a probabilidade estacionária de ambos os nós estarem vazios.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("As utilizações dos nós são %.4f e %.4f. A forma de produto fornece $P(0,0) = (1-\\rho_1)(1-\\rho_2) = %.4f$.", rho1, rho2, bothEmpty)
		return mkF4("jackson_both_empty", kp, q, bothEmpty, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "probability")
	}
}

type mvaMetrics struct {
	throughput float64
	q1         float64
	q2         float64
}

func mvaTwoNode(N, s1, s2 int) mvaMetrics {
	var m mvaMetrics
	for n := 1; n <= N; n++ {
		r1 := float64(s1) * (1.0 + m.q1)
		r2 := float64(s2) * (1.0 + m.q2)
		m.throughput = float64(n) / (r1 + r2)
		m.q1 = m.throughput * r1
		m.q2 = m.throughput * r2
	}
	return m
}

func genClosedGordonNewell(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(1, 10)
		s1 := limit(1, 8)
		s2 := limit(1, 8)
		X := mvaTwoNode(N, s1, s2).throughput
		q := fmt.Sprintf("Uma rede de filas fechada tem %d clientes circulando entre dois nós com um único servidor e tempos médios de serviço de %d e %d minutos. Usando a análise de valor médio, calcule a vazão do sistema $X(%d)$ em clientes por minuto.", N, s1, s2, N)
		ex := fmt.Sprintf("A análise de valor médio itera $R_i(n) = s_i(1+Q_i(n-1))$, $X(n) = n/(R_1(n)+R_2(n))$ e $Q_i(n)=X(n)R_i(n)$ para n = 1 até %d. A vazão final é %.3f clientes por minuto.", N, X)
		return mkF3("gn_mva_throughput", kp, q, X, ex, map[string]int{"N": N, "s1": s1, "s2": s2}, "clientes por minuto")
	case 2:
		N := limit(1, 10)
		s1 := limit(1, 8)
		s2 := limit(1, 8)
		q1 := mvaTwoNode(N, s1, s2).q1
		q := fmt.Sprintf("Uma rede fechada tem %d clientes circulando e dois nós com um único servidor e tempos médios de serviço de %d e %d minutos. Aplique a análise de valor médio para calcular o número médio de clientes no nó 1, $Q_1(%d)$.", N, s1, s2, N)
		ex := fmt.Sprintf("Executando a recursão MVA para n = 1 até %d obtém-se $Q_1(%d) = %.2f$ clientes.", N, N, q1)
		return mkF2("gn_mva_node_queue", kp, q, q1, ex, map[string]int{"N": N, "s1": s1, "s2": s2}, "customers")
	default:
		s1 := limit(2, 15)
		s2 := limit(2, 15)
		s3 := limit(2, 15)
		bottleneck := maxInt(s1, maxInt(s2, s3))
		Xmax := 1.0 / float64(bottleneck)
		q := fmt.Sprintf("Uma rede fechada de Gordon-Newell tem três nós com um único servidor e tempos médios de serviço de %d, %d e %d minutos. À medida que a população de clientes cresce, calcule a vazão assintótica máxima $1/\\max_i s_i$ em clientes por minuto.", s1, s2, s3)
		ex := fmt.Sprintf("O nó gargalo é o de maior tempo de serviço max(%d, %d, %d) = %d minutos, então a vazão máxima é 1/%d = %.4f clientes por minuto.", s1, s2, s3, bottleneck, bottleneck, Xmax)
		return mkF4("gn_bottleneck_throughput", kp, q, Xmax, ex, map[string]int{"s1": s1, "s2": s2, "s3": s3}, "clientes por minuto")
	}
}

func genKingman(kp int) generator.Problem {
	switch kp {
	case 1:
		mu := limit(10, 60)
		lam := limit(1, mu-1)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			cs2 = 1
		}
		rho := float64(lam) / float64(mu)
		Wq := 60.0 * (rho / (1.0 - rho)) * (float64(ca2+cs2) / 2.0) / float64(mu)
		q := fmt.Sprintf("Uma fila G/G/1 tem taxa de chegada %d e taxa de serviço %d clientes por hora, coeficiente de variação ao quadrado das chegadas %d e coeficiente de variação ao quadrado do serviço %d. Aplique a aproximação de Kingman para estimar o tempo médio de espera na fila em minutos.", lam, mu, ca2, cs2)
		ex := fmt.Sprintf("A utilização é $\\rho = %d/%d = %.4f$. Kingman fornece $W_q \\approx (\\rho/(1-\\rho))((c_a^2+c_s^2)/2)(1/\\mu) = %.4f$ horas = %.2f minutos.", lam, mu, rho, Wq/60.0, Wq)
		return mkF2("kingman_wq", kp, q, Wq, ex, map[string]int{"lam": lam, "mu": mu, "ca2": ca2, "cs2": cs2}, "minutes")
	case 2:
		mu := limit(10, 60)
		lam := limit(1, mu-1)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			ca2 = 1
		}
		rho := float64(lam) / float64(mu)
		Lq := float64(lam) * (rho / (1.0 - rho)) * (float64(ca2+cs2) / 2.0) / float64(mu)
		q := fmt.Sprintf("Uma fila G/G/1 tem taxa de chegada %d e taxa de serviço %d clientes por hora, coeficiente de variação ao quadrado das chegadas %d e coeficiente de variação ao quadrado do serviço %d. Use a aproximação de Kingman para o tempo de espera e a lei de Little para estimar o comprimento médio da fila $L_q$.", lam, mu, ca2, cs2)
		ex := fmt.Sprintf("Kingman fornece o tempo médio de espera em horas e a lei de Little multiplica por %d. O comprimento de fila resultante é $L_q \\approx %d \\times (\\rho/(1-\\rho))((%d+%d)/2)/%d = %.2f$ clientes.", lam, lam, ca2, cs2, mu, Lq)
		return mkF2("kingman_lq", kp, q, Lq, ex, map[string]int{"lam": lam, "mu": mu, "ca2": ca2, "cs2": cs2}, "customers")
	default:
		s := limit(1, 20)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			ca2 = 1
		}
		Wq := 9.0 * (float64(ca2+cs2) / 2.0) * float64(s)
		q := fmt.Sprintf("Em tráfego intenso, uma fila G/G/1 opera com utilização 0,9, tempo médio de serviço %d minutos, coeficiente de variação ao quadrado das chegadas %d e coeficiente de variação ao quadrado do serviço %d. Use a aproximação de Kingman para estimar o tempo médio de espera na fila em minutos.", s, ca2, cs2)
		ex := fmt.Sprintf("Com $\\rho = 0,9$, $\\rho/(1-\\rho) = 9$. Kingman fornece $W_q \\approx 9 \\times ((%d+%d)/2) \\times %d = %.2f$ minutos.", ca2, cs2, s, Wq)
		return mkF2("kingman_heavy_traffic_wq", kp, q, Wq, ex, map[string]int{"s": s, "ca2": ca2, "cs2": cs2}, "minutes")
	}
}
