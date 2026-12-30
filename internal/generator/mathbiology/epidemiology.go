package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func solveFinalSize(R0, s0 float64) float64 {
	// Solve z = s0 (1 - exp(-R0 z)) for the nontrivial final size z > 0.
	lo := 1e-12
	hi := s0
	f := func(z float64) float64 {
		return z - s0 + s0*math.Exp(-R0*z)
	}
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if f(mid) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

func genEpidemiology(kind string, kp int) generator.Problem {
	switch kind {
	case "sir_infections":
		beta := limit(10, 100)
		S := limit(100, 1000)
		I := limit(1, 100)
		R := limit(0, 500)
		N := S + I + R
		val := (float64(beta) / 100.0) * float64(S) * float64(I) / float64(N)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população SIR fechada de N = %d tem S = %d suscetíveis, I = %d infecciosos e R = %d recuperados. Com coeficiente de transmissão beta = %d por cento por dia, qual é a incidência diária beta S I/N? Arredonde para duas casas decimais.", N, S, I, R, beta)
		ex := fmt.Sprintf("A taxa de fluxo é $(%d/100)\\cdot %d\\cdot %d/%d = %s$ novas infecções por dia.", beta, S, I, N, ans)
		return emit(kind, kp, q, ans, ex, "novas infecções por dia", "contagem por tempo", "transmissão SIR por ação de massas em uma população fechada homogeneamente misturada", "I = 0 interrompe a transmissão completamente", map[string]int{"beta": beta, "S": S, "I": I, "R": R, "N": N})

	case "sir_net_dI":
		beta := limit(20, 100)
		gamma := limit(5, 80)
		S := limit(100, 1000)
		I := limit(1, 100)
		R := limit(0, 300)
		N := S + I + R
		val := (float64(beta)/100.0)*float64(S)*float64(I)/float64(N) - (float64(gamma)/100.0)*float64(I)
		ans := fmt2(val)
		q := fmt.Sprintf("Em um modelo SIR com beta = %d por cento ao dia e taxa de recuperação gama = %d por cento ao dia, o estado tem N = %d, S = %d, I = %d e R = %d. Qual é dI/dt = beta S I/N - gama I? Arredonde para duas casas decimais.", beta, gamma, N, S, I, R)
		ex := fmt.Sprintf("Subtraindo a recuperação da incidência, obtém-se $(%d/100)(%d)(%d)/%d - (%d/100)(%d) = %s$ indivíduos infecciosos por dia.", beta, S, I, N, gamma, I, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos infecciosos por dia", "contagem por tempo", "balanço da classe de infectados do SIR sem demografia", "dI/dt = 0 marca o pico da epidemia", map[string]int{"beta": beta, "gamma": gamma, "S": S, "I": I, "R": R, "N": N})

	case "sir_peak_susceptible":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := 100.0 * float64(gamma) / float64(beta)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma epidemia SIR tem coeficiente de transmissão beta = %d por cento ao dia e taxa de recuperação gama = %d por cento ao dia. No pico da curva de infectados, qual porcentagem da população é suscetível? Arredonde para duas casas decimais.", beta, gamma)
		ex := fmt.Sprintf("No pico $dI/dt=0$, então $\\beta S/N=\\gamma$ e $S/N=\\gamma/\\beta=%d/%d$, que é %s por cento.", gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "por cento suscetível", "dimensionless", "condição de pico da epidemia SIR em que a taxa de crescimento dos infectados é zero", "se gama >= beta a curva de infectados nunca atinge um pico para cima", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_basic":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := float64(beta) / float64(gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno SIR tem coeficiente de transmissão beta = %d por cento ao dia e taxa de recuperação gama = %d por cento ao dia. Qual é o número básico de reprodução R0 = beta/gama? Arredonde para duas casas decimais.", beta, gamma)
		ex := fmt.Sprintf("A razão entre transmissão e recuperação dá $R_0=(%d/100)/(%d/100)=%d/%d=%s$.", beta, gamma, beta, gamma, ans)
		return emit(kind, kp, q, ans, ex, "infecções secundárias por caso", "dimensionless", "modelo SIR com período infeccioso distribuído exponencialmente", "R0 = 1 é o limiar epidêmico", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_growth_rate":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := float64(beta-gamma) / 100.0
		ans := fmt4(val)
		q := fmt.Sprintf("Para um patógeno SIR com beta = %d por cento ao dia e gama = %d por cento ao dia, qual é a taxa de crescimento exponencial inicial r = beta - gama da classe de infectados? Dê quatro casas decimais.", beta, gamma)
		ex := fmt.Sprintf("Linearizando próximo ao estado livre da doença, obtém-se $r=(%d-%d)/100=%s$ por dia.", beta, gamma, ans)
		return emit(kind, kp, q, ans, ex, "por dia", "tempo inverso", "crescimento inicial do SIR enquanto quase todos são suscetíveis", "r = 0 ocorre exatamente em R0 = 1", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_threshold_s":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := 100.0 * float64(gamma) / float64(beta)
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno SIR tem beta = %d por cento ao dia e gama = %d por cento ao dia. Qual porcentagem de suscetíveis é o limiar epidêmico S crítico/N = 1/R0? Arredonde para duas casas decimais.", beta, gamma)
		ex := fmt.Sprintf("O limiar satisfaz $S/N=1/R_0=\\gamma/\\beta=%d/%d$, que é %s por cento suscetível.", gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "por cento suscetível", "dimensionless", "limiar de imunidade de rebanho do modelo SIR", "abaixo dessa fração de suscetíveis cada caso produz menos de uma nova infecção", map[string]int{"beta": beta, "gamma": gamma})

	case "final_size_residual_s":
		R0pct := limit(150, 500)
		zpct := limit(10, 90)
		R0 := float64(R0pct) / 100.0
		z := float64(zpct) / 100.0
		val := 100.0 * math.Exp(-R0*z)
		ans := fmt2(val)
		q := fmt.Sprintf("Em uma epidemia SIR com R0 = %d por cento e fração final de infectados z = %d por cento, qual porcentagem da população permanece suscetível de acordo com s infinito = exp(-R0 z)? Arredonde para duas casas decimais.", R0pct, zpct)
		ex := fmt.Sprintf("Substituindo, obtém-se $s_\\infty=e^{-(%d/100)(%d/100)}=%s$, então %s por cento permanecem suscetíveis.", R0pct, zpct, fmt4(math.Exp(-R0*z)), ans)
		return emit(kind, kp, q, ans, ex, "por cento suscetível", "dimensionless", "balanço de tamanho final entre suscetíveis e infecções acumuladas", "R0 ou taxa de ataque maior deixa menos suscetíveis", map[string]int{"R0": R0pct, "z": zpct})

	case "final_size_peak":
		var R0pct, s0pct int
		var Ipeak float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(140, 500)
			s0pct = limit(70, 100)
			R0 := float64(R0pct) / 100.0
			s0 := float64(s0pct) / 100.0
			if R0*s0 <= 1.15 {
				continue
			}
			Ipeak = s0 - 1.0/R0 - (1.0/R0)*math.Log(R0*s0)
			if Ipeak > 0.02 {
				break
			}
		}
		if Ipeak < 0.02 {
			R0pct, s0pct = 300, 100
			R0 := 3.0
			Ipeak = 1.0 - 1.0/R0 - math.Log(R0)/R0
		}
		val := 100.0 * Ipeak
		ans := fmt2(val)
		q := fmt.Sprintf("Uma epidemia SIR começa com fração de suscetíveis s0 = %d por cento e tem R0 = %d por cento. Qual é a prevalência infecciosa de pico I pico = s0 - 1/R0 - (1/R0) ln(R0 s0), em porcentagem da população? Arredonde para duas casas decimais.", s0pct, R0pct)
		ex := fmt.Sprintf("No pico $s=1/R_0$; integrando $dI/ds=-1+1/(R_0 s)$ obtém-se $I_{peak}=%s-1/%s-(1/%s)\\ln(%s\\cdot %s)=%s$, ou %s por cento.", fmt2(float64(s0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(s0pct)/100), fmt4(Ipeak), ans)
		return emit(kind, kp, q, ans, ex, "por cento da população", "dimensionless", "epidemia SIR com fração inicial de suscetíveis abaixo de um e infectados iniciais desprezíveis", "o pico coincide com a fração de suscetíveis limiar 1/R0", map[string]int{"R0": R0pct, "s0": s0pct})

	case "final_size_z":
		var R0pct, s0pct int
		var z float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(130, 500)
			s0pct = limit(70, 100)
			R0 := float64(R0pct) / 100.0
			s0 := float64(s0pct) / 100.0
			if R0*s0 < 1.12 {
				continue
			}
			z = solveFinalSize(R0, s0)
			if z > 0.02 {
				break
			}
		}
		if z <= 0.02 {
			R0pct, s0pct = 300, 100
			z = solveFinalSize(3.0, 1.0)
		}
		val := 100.0 * z
		ans := fmt2(val)
		q := fmt.Sprintf("Uma epidemia SIR tem R0 = %d por cento e começa com fração de suscetíveis s0 = %d por cento. Resolvendo a equação de tamanho final z = s0(1 - exp(-R0 z)) para a taxa de ataque positiva z, qual porcentagem da população é infectada? Arredonde para duas casas decimais.", R0pct, s0pct)
		ex := fmt.Sprintf("A raiz não trivial de $z=s_0(1-e^{-R_0 z})$ com $R_0=%s$ e $s_0=%s$ é $z=%s$, que é %s por cento.", fmt2(float64(R0pct)/100), fmt2(float64(s0pct)/100), fmt4(z), ans)
		return emit(kind, kp, q, ans, ex, "por cento infectados", "dimensionless", "relação de tamanho final SIR ao longo de uma onda epidêmica completa", "R0*s0 menor ou igual a um resulta em tamanho final zero", map[string]int{"R0": R0pct, "s0": s0pct})

	case "herd_threshold":
		R0pct := limit(105, 1000)
		val := 100.0 - 10000.0/float64(R0pct)
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno tem número básico de reprodução R0 = %d por cento. Qual porcentagem da população deve estar imune para atingir o limiar de imunidade de rebanho 1 - 1/R0? Arredonde para duas casas decimais.", R0pct)
		ex := fmt.Sprintf("Com $R_0=%s$, o limiar é $1-1/R_0=1-%s=1-100/%d$, que é %s por cento.", fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), R0pct, ans)
		return emit(kind, kp, q, ans, ex, "por cento imunes", "dimensionless", "infecção com imunização perfeita em uma população homogeneamente misturada", "R0 próximo de um exige quase nenhuma imunidade; R0 maior eleva o limiar", map[string]int{"R0": R0pct})

	case "herd_vaccine_cov":
		var R0pct, effpct int
		var pct float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(120, 600)
			effpct = limit(50, 100)
			pct = 10000.0 * float64(R0pct-100) / (float64(R0pct) * float64(effpct))
			if pct <= 100.0 {
				break
			}
		}
		if pct > 100.0 {
			R0pct, effpct = 200, 100
			pct = 50
		}
		ans := fmt2(pct)
		q := fmt.Sprintf("Uma vacina tem eficácia de %d por cento contra um patógeno com R0 = %d por cento. Qual porcentagem da população deve ser vacinada para levar o número de reprodução efetivo a um? Arredonde para duas casas decimais.", effpct, R0pct)
		ex := fmt.Sprintf("Exigir $R_0(1-e p)=1$ dá $p=(1-1/R_0)/e=[1-100/%d]/(%d/100)$, que é %s por cento.", R0pct, effpct, ans)
		return emit(kind, kp, q, ans, ex, "por cento vacinados", "dimensionless", "vacina com falha parcial (leaky) ou do tipo tudo-ou-nada com eficácia constante em uma população homogênea", "eficácia perfeita recupera o limiar clássico de imunidade de rebanho", map[string]int{"R0": R0pct, "eff": effpct})

	case "herd_effective_r":
		R0pct := limit(120, 600)
		cov := limit(10, 90)
		eff := limit(50, 100)
		R0 := float64(R0pct) / 100.0
		val := R0 * (1.0 - (float64(eff)/100.0)*(float64(cov)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno tem R0 = %d por cento. A cobertura vacinal é de %d por cento e a eficácia da vacina é de %d por cento. Qual é o número de reprodução efetivo R0(1 - e p)? Arredonde para duas casas decimais.", R0pct, cov, eff)
		ex := fmt.Sprintf("Substituindo, obtém-se $%s(1-(%d/100)(%d/100))=%s$. A epidemia ainda cresce quando esse valor excede um.", fmt2(R0), eff, cov, ans)
		return emit(kind, kp, q, ans, ex, "infecções secundárias efetivas por caso", "dimensionless", "vacina homogênea com falha parcial (leaky) e mistura aleatória", "cobertura total com eficácia total leva Re a zero", map[string]int{"R0": R0pct, "cov": cov, "eff": eff})

	case "sis_prevalence":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 10000)
		val := 100.0 * (1.0 - float64(gamma)/float64(beta))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma infecção SIS em uma população de %d tem taxa de transmissão beta = %d por cento por dia e taxa de recuperação gama = %d por cento por dia. Qual porcentagem da população está infecciosa no equilíbrio endêmico 1 - gama/beta? Arredonde para duas casas decimais.", N, beta, gamma)
		ex := fmt.Sprintf("Igualando $\\beta I(1-I/N)=\\gamma I$, obtém-se $I^*/N=1-\\gamma/\\beta=1-%d/%d$, que é %s por cento; o tamanho da população %d se cancela na fração.", gamma, beta, ans, N)
		return emit(kind, kp, q, ans, ex, "por cento infecciosos", "dimensionless", "modelo SIS com mistura homogênea e sem imunidade", "gama atingindo beta elimina o estado endêmico", map[string]int{"beta": beta, "gamma": gamma, "N": N})

	case "sis_infected_count":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 10000)
		val := float64(N) * (1.0 - float64(gamma)/float64(beta))
		ans := fmt2(val)
		q := fmt.Sprintf("Um modelo SIS em uma população de N = %d tem beta = %d por cento por dia e recuperação gama = %d por cento por dia. Quantos indivíduos estão infecciosos no equilíbrio endêmico N(1 - gama/beta)? Arredonde para duas casas decimais.", N, beta, gamma)
		ex := fmt.Sprintf("Multiplicando a fração endêmica por N, obtém-se $%d(1-%d/%d)=%s$ indivíduos infecciosos.", N, gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "equilíbrio endêmico SIS com tamanho populacional constante", "não existe infecção endêmica quando gama >= beta", map[string]int{"beta": beta, "gamma": gamma, "N": N})

	case "sis_net_growth":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 5000)
		I := limit(1, N-1)
		val := (float64(beta)/100.0)*float64(I)*(1.0-float64(I)/float64(N)) - (float64(gamma)/100.0)*float64(I)
		ans := fmt2(val)
		q := fmt.Sprintf("Um modelo SIS com beta = %d por cento por dia, gama = %d por cento por dia e população N = %d tem atualmente %d indivíduos infecciosos. Qual é dI/dt = beta I(1 - I/N) - gama I? Arredonde para duas casas decimais.", beta, gamma, N, I)
		ex := fmt.Sprintf("Avaliando, obtém-se $(%d/100)(%d)(1-%d/%d)-(%d/100)(%d)=%s$ indivíduos por dia.", beta, I, I, N, gamma, I, ans)
		return emit(kind, kp, q, ans, ex, "indivíduos infecciosos por dia", "contagem por tempo", "incidência SIS quadrática com recuperação", "o crescimento é zero na prevalência endêmica e em zero", map[string]int{"beta": beta, "gamma": gamma, "N": N, "I": I})

	case "seir_serial_interval":
		sigma := limit(10, 100)
		gamma := limit(10, 100)
		val := 100.0/float64(sigma) + 100.0/float64(gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("Um modelo SEIR tem taxa de incubação sigma = %d por cento por dia e taxa de recuperação gama = %d por cento por dia. Assumindo períodos latente e infeccioso exponenciais independentes, qual é o intervalo serial médio 1/sigma + 1/gama em dias? Arredonde para duas casas decimais.", sigma, gamma)
		ex := fmt.Sprintf("O tempo latente médio é $100/%d$ dias e o tempo infeccioso médio é $100/%d$ dias; a soma deles é %s dias.", sigma, gamma, ans)
		return emit(kind, kp, q, ans, ex, "days", "time", "Modelo SEIR com estágios latente e infeccioso exponenciais independentes", "estágios muito rápidos reduzem o intervalo serial para perto de zero", map[string]int{"sigma": sigma, "gamma": gamma})

	case "seir_latent_survival":
		sigma := limit(10, 100)
		t := limit(1, 20)
		val := 100.0 * math.Exp(-(float64(sigma)/100.0)*float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um modelo SEIR, a taxa de incubação é sigma = %d por cento ao dia. Qual porcentagem de indivíduos recém-expostos ainda está na classe latente após %d dias? Arredonde para duas casas decimais.", sigma, t)
		ex := fmt.Sprintf("A permanência exponencial em E dá sobrevivência $e^{-\\sigma t}=e^{-(%d/100)(%d)}$, que é %s por cento.", sigma, t, ans)
		return emit(kind, kp, q, ans, ex, "por cento ainda latentes", "dimensionless", "período latente exponencial no modelo SEIR", "em t = 0 todos os indivíduos expostos permanecem latentes", map[string]int{"sigma": sigma, "t": t})

	case "seir_beta_from_R0":
		R0 := limit(2, 8)
		gamma := limit(10, 100)
		val := float64(R0 * gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno SEIR tem R0 = %d e período infeccioso médio correspondente à taxa de recuperação gama = %d por cento ao dia. Qual é o coeficiente de transmissão beta = R0 gama expresso em por cento ao dia? Arredonde para duas casas decimais.", R0, gamma)
		ex := fmt.Sprintf("Reorganizando $R_0=\\beta/\\gamma$ obtém-se $\\beta=%d\\cdot %d$ por cento ao dia = %s por cento ao dia.", R0, gamma, ans)
		return emit(kind, kp, q, ans, ex, "por cento ao dia", "tempo inverso", "transmissão SEIR com período infeccioso exponencial", "para R0 fixo, um período infeccioso mais longo diminui beta", map[string]int{"R0": R0, "gamma": gamma})

	case "vital_R0":
		gamma := limit(1, 20)
		mu := limit(1, 20)
		beta := limit(gamma+mu+10, 150)
		val := float64(beta) / float64(gamma+mu)
		ans := fmt2(val)
		q := fmt.Sprintf("Um modelo SIR com nascimentos e mortes tem taxa de transmissão beta = %d por cento ao dia, taxa de recuperação gama = %d por cento ao dia e taxa per capita de natalidade-mortalidade mu = %d por cento ao dia. Qual é R0 = beta/(gama + mu)? Arredonde para duas casas decimais.", beta, gamma, mu)
		ex := fmt.Sprintf("A remoção demográfica soma-se à recuperação, então $R_0=%d/(%d+%d)=%s$.", beta, gamma, mu, ans)
		return emit(kind, kp, q, ans, ex, "infecções secundárias por caso", "dimensionless", "SIR com taxas per capita de natalidade e mortalidade iguais mantendo o tamanho populacional constante", "a renovação demográfica diminui R0 com beta fixo", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "vital_endemic_I":
		var beta, gamma, mu int
		var Ival float64
		for tries := 0; tries < 500; tries++ {
			gamma = limit(1, 30)
			mu = limit(1, 20)
			beta = limit(gamma+mu+5, 200)
			R0 := float64(beta) / float64(gamma+mu)
			Ival = (float64(mu) / float64(beta)) * (R0 - 1.0)
			if Ival > 0.01 && Ival < 0.9 {
				break
			}
		}
		if Ival <= 0.01 || Ival >= 0.9 {
			beta, gamma, mu = 120, 10, 10
			Ival = (10.0 / 120.0) * (120.0/20.0 - 1.0)
		}
		pct := 100.0 * Ival
		ans := fmt2(pct)
		q := fmt.Sprintf("Um modelo SIR com nascimentos, mortes e recuperação tem beta = %d por cento ao dia, gama = %d por cento ao dia e mu = %d por cento ao dia. Qual porcentagem da população está infecciosa no equilíbrio endêmico I* = (mu/beta)(R0 - 1)? Arredonde para duas casas decimais.", beta, gamma, mu)
		ex := fmt.Sprintf("Com $R_0=%d/(%d+%d)=%s$, $I^*=(%d/%d)(R_0-1)=%s$, resultando em %s por cento de infecciosos.", beta, gamma, mu, fmt2(float64(beta)/float64(gamma+mu)), mu, beta, fmt4(Ival), ans)
		return emit(kind, kp, q, ans, ex, "por cento infecciosos", "dimensionless", "equilíbrio endêmico do SIR com renovação demográfica", "R0 igual ou abaixo de um elimina o estado endêmico", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "vital_damping":
		gamma := limit(1, 20)
		mu := limit(1, 20)
		beta := limit(gamma+mu+10, 150)
		R0 := float64(beta) / float64(gamma+mu)
		val := (float64(mu) / 100.0) * R0 / 2.0
		ans := fmt4(val)
		q := fmt.Sprintf("Em um modelo SIR com nascimentos e mortes, beta = %d por cento ao dia, gama = %d por cento ao dia e mu = %d por cento ao dia. A parte real dos autovalores de oscilação endêmica é -mu R0/2. Qual é a taxa de amortecimento mu R0/2 por dia? Dê quatro casas decimais.", beta, gamma, mu)
		ex := fmt.Sprintf("Usando $R_0=%s$ e $\\mu=%d/100$, a taxa de amortecimento é $\\mu R_0/2=%s$ por dia.", fmt2(R0), mu, ans)
		return emit(kind, kp, q, ans, ex, "por dia", "tempo inverso", "oscilações amortecidas linearizadas em torno do equilíbrio endêmico", "maior renovação demográfica amortece os ciclos endêmicos mais rapidamente", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "ngm_spectral":
		k11 := limit(1, 20)
		k12 := limit(1, 20)
		k21 := limit(1, 20)
		val := (float64(k11) + math.Sqrt(float64(k11*k11)+4.0*float64(k12*k21))) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população estruturada tem matriz de próxima geração [[%d, %d], [%d, 0]]. Qual é o seu raio espectral (autovalor dominante)? Arredonde para duas casas decimais.", k11, k12, k21)
		ex := fmt.Sprintf("Resolvendo $\\lambda^2-%d\\lambda-%d\\cdot %d=0$ obtém-se a raiz positiva $\\lambda=[%d+\\sqrt{%d^2+4\\cdot %d\\cdot %d}]/2=%s$.", k11, k12, k21, k11, k11, k12, k21, ans)
		return emit(kind, kp, q, ans, ex, "descendentes por geração", "dimensionless", "matriz de próxima geração para uma população estruturada em dois estágios", "raio espectral abaixo de um prevê declínio", map[string]int{"k11": k11, "k12": k12, "k21": k21})

	case "ngm_next_stage1":
		k11 := limit(1, 20)
		k12 := limit(1, 20)
		I1 := limit(1, 100)
		I2 := limit(1, 100)
		val := float64(k11*I1 + k12*I2)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma matriz de próxima geração tem entradas da primeira linha %d e %d. Se as contagens atuais dos estágios são %d e %d, qual é o número esperado de infecções do estágio 1 na próxima geração k11 I1 + k12 I2? Arredonde para duas casas decimais.", k11, k12, I1, I2)
		ex := fmt.Sprintf("A multiplicação de matrizes dá $%d\\cdot %d + %d\\cdot %d = %s$ infecções do estágio 1.", k11, I1, k12, I2, ans)
		return emit(kind, kp, q, ans, ex, "infecções do estágio 1", "count", "mapeamento linear de próxima geração da infectividade dos estágios", "zero infecções atuais produzem zero infecções futuras do estágio 1", map[string]int{"k11": k11, "k12": k12, "I1": I1, "I2": I2})

	case "ngm_two_type_R0":
		k12 := limit(1, 50)
		k21 := limit(1, 50)
		val := math.Sqrt(float64(k12 * k21))
		ans := fmt2(val)
		q := fmt.Sprintf("Um sistema hospedeiro-patógeno de dois tipos tem matriz de próxima geração [[0, %d], [%d, 0]]. Qual é o número básico de reprodução, o raio espectral da matriz? Arredonde para duas casas decimais.", k12, k21)
		ex := fmt.Sprintf("Os autovalores satisfazem $\\lambda^2=%d\\cdot %d$, então o raio espectral é $\\sqrt{%d}=%s$.", k12, k21, k12*k21, ans)
		return emit(kind, kp, q, ans, ex, "infecções secundárias por par de gerações", "dimensionless", "transmissão alternada de dois tipos sem descendentes do mesmo tipo", "se qualquer via de transmissão se anula, o raio espectral é zero", map[string]int{"k12": k12, "k21": k21})

	case "vector_R0":
		var m, a, b, c, mu, r, tau int
		var R0 float64
		for tries := 0; tries < 200; tries++ {
			m = limit(1, 20)
			a = limit(1, 5)
			b = limit(10, 80)
			c = limit(10, 80)
			mu = limit(5, 40)
			r = limit(10, 80)
			tau = limit(1, 14)
			R0 = vectorR0(m, a, b, c, mu, r, tau)
			if R0 > 0.1 && R0 < 500 {
				break
			}
		}
		ans := fmt2(R0)
		q := fmt.Sprintf("Um patógeno transmitido por vetor de Ross-Macdonald tem razão vetor-hospedeiro %d, taxa de picada %d por dia, probabilidades de transmissão %d por cento e %d por cento, mortalidade do vetor %d por cento por dia, recuperação do hospedeiro %d por cento por dia e período de incubação extrínseca %d dias. Qual é R0 = sqrt(m a ao quadrado b c exp(-mu tau)/(r mu))? Arredonde para duas casas decimais.", m, a, b, c, mu, r, tau)
		ex := fmt.Sprintf("Substituindo as taxas decimais $b=%d/100$, $c=%d/100$, $\\mu=%d/100$, $r=%d/100$ e a sobrevivência $e^{-\\mu\\tau}$ obtém-se $R_0=%s$.", b, c, mu, r, ans)
		return emit(kind, kp, q, ans, ex, "infecções humanas secundárias por humano", "dimensionless", "transmissão vetorial de Ross-Macdonald com período de incubação extrínseca fixo", "maior mortalidade do vetor encurta a vida infecciosa e reduz R0", map[string]int{"m": m, "a": a, "b": b, "c": c, "mu": mu, "r": r, "tau": tau})

	case "vector_capacity":
		m := limit(1, 20)
		a := limit(1, 5)
		b := limit(10, 80)
		c := limit(10, 80)
		mu := limit(5, 40)
		tau := limit(1, 14)
		val := float64(m*a*a) * (float64(b) / 100.0) * (float64(c) / 100.0) * math.Exp(-(float64(mu)/100.0)*float64(tau)) / (float64(mu) / 100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("Uma população de mosquitos tem razão vetor-hospedeiro %d, taxa de picada %d por dia, probabilidades de transmissão %d por cento e %d por cento, mortalidade %d por cento por dia e período de incubação extrínseca %d dias. Qual é a capacidade vetorial m a ao quadrado b c exp(-mu tau)/mu em picadas infecciosas por humano por dia? Dê quatro casas decimais.", m, a, b, c, mu, tau)
		ex := fmt.Sprintf("Dividindo pela recuperação do hospedeiro obtém-se $C=m a^2 b c e^{-\\mu\\tau}/\\mu=%s$ por humano por dia.", ans)
		return emit(kind, kp, q, ans, ex, "picadas infecciosas por humano por dia", "tempo inverso", "capacidade vetorial de Ross-Macdonald antes de incluir a recuperação do hospedeiro", "aumentar a mortalidade reduz tanto o tempo de vida quanto a sobrevivência à incubação", map[string]int{"m": m, "a": a, "b": b, "c": c, "mu": mu, "tau": tau})

	case "vector_critical_m":
		a := limit(1, 5)
		b := limit(10, 80)
		c := limit(10, 80)
		mu := limit(5, 40)
		r := limit(10, 80)
		tau := limit(1, 14)
		val := float64(r*mu) / (float64(a*a*b*c) * math.Exp(-(float64(mu)/100.0)*float64(tau)))
		ans := fmt2(val)
		q := fmt.Sprintf("Um patógeno transmitido por vetor tem taxa de picada %d por dia, probabilidades de transmissão %d por cento e %d por cento, mortalidade do vetor %d por cento por dia, recuperação do hospedeiro %d por cento por dia e incubação extrínseca %d dias. Qual razão vetor-hospedeiro m é necessária para R0 = 1, ou seja, r mu/[a ao quadrado b c exp(-mu tau)]? Arredonde para duas casas decimais.", a, b, c, mu, r, tau)
		ex := fmt.Sprintf("Igualando $R_0^2=m a^2 b c e^{-\\mu\\tau}/(r\\mu)=1$ obtém-se $m_c=%s$.", ans)
		return emit(kind, kp, q, ans, ex, "vetores por hospedeiro", "ratio", "densidade limiar de vetores para transmissão sustentada de Ross-Macdonald", "recuperação mais rápida ou maior mortalidade elevam a densidade de vetores necessária para a persistência", map[string]int{"a": a, "b": b, "c": c, "mu": mu, "r": r, "tau": tau})

	case "branching_extinct":
		R0pct := limit(105, 600)
		R0 := float64(R0pct) / 100.0
		val := 100.0 / R0
		ans := fmt2(val)
		q := fmt.Sprintf("Um processo de ramificação de surto tem distribuição geométrica de descendentes com média R0 = %d por cento. Qual porcentagem de probabilidade de extinção é prevista por q = 1/R0? Arredonde para duas casas decimais.", R0pct)
		ex := fmt.Sprintf("A FGP geométrica $G(s)=1/(1+R_0-R_0 s)$ tem menor ponto fixo $q=1/R_0=100/%d$, que é %s por cento.", R0pct, ans)
		return emit(kind, kp, q, ans, ex, "por cento de extinção", "dimensionless", "processo de ramificação de Galton-Watson com descendentes geométricos e R0 supercrítico", "R0 tendendo a um leva a probabilidade de extinção a 100 por cento", map[string]int{"R0": R0pct})

	case "branching_no_offspring":
		R0pct := limit(50, 500)
		val := 10000.0 / float64(100+R0pct)
		ans := fmt2(val)
		q := fmt.Sprintf("Um surto de processo de ramificação tem distribuição geométrica de descendentes com média R0 = %d por cento. Qual é a porcentagem de probabilidade de que um único caso não produza casos secundários, 1/(1+R0)? Arredonde para duas casas decimais.", R0pct)
		ex := fmt.Sprintf("Para uma distribuição geométrica com média $R_0=%d/100$, $P(0)=1/(1+R_0)=100/(100+%d)=%s$ por cento.", R0pct, R0pct, ans)
		return emit(kind, kp, q, ans, ex, "por cento de probabilidade", "dimensionless", "distribuição geométrica de descendentes parametrizada pela sua média", "R0 maior reduz a probabilidade de extinção imediata", map[string]int{"R0": R0pct})

	case "branching_exactly_k":
		R0pct := limit(50, 300)
		k := limit(0, 5)
		R0 := float64(R0pct) / 100.0
		p0 := 1.0 / (1.0 + R0)
		val := 100.0 * p0 * math.Pow(R0*p0, float64(k))
		ans := fmt2(val)
		q := fmt.Sprintf("Um processo de ramificação tem distribuição geométrica de descendentes com média R0 = %d por cento. Qual porcentagem de probabilidade ele atribui a exatamente %d descendentes, (1/(1+R0))(R0/(1+R0)) elevado a k? Arredonde para duas casas decimais.", R0pct, k)
		ex := fmt.Sprintf("Com $p=1/(1+R_0)=%s$, $P(k)=(1-p)p^k=%s\\cdot %s^{%d}$, que é %s por cento.", fmt4(p0), fmt4(p0), fmt4(R0*p0), k, ans)
		return emit(kind, kp, q, ans, ex, "por cento de probabilidade", "dimensionless", "distribuição geométrica de descendentes em um processo de ramificação", "somar todos os k dá 100 por cento", map[string]int{"R0": R0pct, "k": k})
	}
	return emit(kind, kp, "Família de epidemiologia não tratada.", "0", "Nenhum modelo está associado a esta família.", "nenhum", "nenhum", "unknown", "unknown", nil)
}

func vectorR0(m, a, b, c, mu, r, tau int) float64 {
	num := float64(m*a*a) * (float64(b) / 100.0) * (float64(c) / 100.0) * math.Exp(-(float64(mu)/100.0)*float64(tau))
	den := (float64(r) / 100.0) * (float64(mu) / 100.0)
	return math.Sqrt(num / den)
}
