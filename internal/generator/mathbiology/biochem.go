package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

const rtfMillivolt = 26.7

func genBiochemNeuro(kind string, kp int) generator.Problem {
	switch kind {
	case "mass_action_rate":
		k := limit(1, 20)
		A := limit(1, 100)
		B := limit(1, 100)
		val := float64(k * A * B)
		ans := fmt2(val)
		q := fmt.Sprintf("Para uma reação bimolecular elementar com constante de velocidade k = %d e concentrações dos reagentes A = %d e B = %d, qual é a velocidade da reação pela lei de ação das massas k A B? Arredonde para duas casas decimais.", k, A, B)
		ex := fmt.Sprintf("A lei de ação das massas fornece $v=k[A][B]=%d\\cdot %d\\cdot %d = %s$.", k, A, B, ans)
		return emit(kind, kp, q, ans, ex, "concentração por tempo", "rate", "reação bimolecular irreversível elementar em solução bem misturada", "se qualquer reagente estiver ausente, a velocidade é zero", map[string]int{"k": k, "A": A, "B": B})

	case "mass_action_equil_B":
		k1 := limit(1, 20)
		k2 := limit(1, 20)
		A0 := limit(10, 500)
		val := float64(k1*A0) / float64(k1+k2)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma interconversão reversível de primeira ordem A <-> B em sistema fechado tem constante de velocidade direta %d, constante de velocidade reversa %d e concentração total %d. No equilíbrio, qual é [B] = k1 A0/(k1+k2)? Arredonde para duas casas decimais.", k1, k2, A0)
		ex := fmt.Sprintf("No equilíbrio $k_1[A]=k_2[B]$ e $[A]+[B]=%d$, então $[B]=%d\\cdot %d/(%d+%d)=%s$.", A0, k1, A0, k1, k2, ans)
		return emit(kind, kp, q, ans, ex, "concentration", "concentration", "cinética reversível de primeira ordem pela lei de ação das massas com espécies totais conservadas", "k1 = k2 resulta em metades iguais no equilíbrio", map[string]int{"k1": k1, "k2": k2, "A0": A0})

	case "mass_action_second_order":
		kpct := limit(1, 100)
		A0 := limit(1, 50)
		t := limit(1, 30)
		k := float64(kpct) / 100.0
		val := float64(A0) / (1.0 + k*float64(A0)*float64(t))
		ans := fmt4(val)
		q := fmt.Sprintf("Um decaimento de segunda ordem obedece dA/dt = -k A ao quadrado com constante de velocidade %d por cento por concentração por unidade de tempo, concentração inicial %d e tempo decorrido %d. Qual é A(t) = A0/(1 + k A0 t)? Dê quatro casas decimais.", kpct, A0, t)
		ex := fmt.Sprintf("Integrando $dA/dt=-kA^2$ obtém-se $A(t)=%d/[1+(%d/100)(%d)(%d)]=%s$.", A0, kpct, A0, t, ans)
		return emit(kind, kp, q, ans, ex, "concentration", "concentration", "autorreação de segunda ordem com estequiometria igual", "a concentração tende a zero apenas quando o tempo tende ao infinito", map[string]int{"k": kpct, "A0": A0, "t": t})

	case "mm_velocity":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 200)
		val := float64(Vmax) * float64(S) / float64(Km+S)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma enzima tem velocidade máxima %d, constante de Michaelis %d e concentração de substrato %d. Qual é a sua velocidade de Michaelis-Menten Vmax S/(Km + S)? Arredonde para duas casas decimais.", Vmax, Km, S)
		ex := fmt.Sprintf("Substituindo, obtém-se $v=%d\\cdot %d/(%d+%d)=%s$.", Vmax, S, Km, S, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentração por tempo", "velocidade de Michaelis-Menten sob a aproximação do estado quase estacionário", "S = Km resulta em metade de Vmax", map[string]int{"Vmax": Vmax, "Km": Km, "S": S})

	case "mm_substrate_fraction":
		Km := limit(1, 50)
		f := limit(10, 90)
		val := float64(Km) * float64(f) / float64(100-f)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma enzima tem constante de Michaelis %d e deve operar a %d por cento de sua velocidade máxima. Qual concentração de substrato S = Km f/(1-f) é necessária? Arredonde para duas casas decimais.", Km, f)
		ex := fmt.Sprintf("Resolvendo $f=S/(K_m+S)$ obtém-se $S=K_m f/(1-f)=%d\\cdot(%d/100)/(1-%d/100)=%s$.", Km, f, f, ans)
		return emit(kind, kp, q, ans, ex, "concentração de substrato", "concentration", "saturação de Michaelis-Menten com Km fixo", "f tendendo a 100 por cento leva o substrato necessário ao infinito", map[string]int{"Km": Km, "f": f})

	case "mm_km_from_velocity":
		Vmax := limit(50, 500)
		v := limit(Vmax/5, Vmax-1)
		S := limit(1, 100)
		val := float64(S) * float64(Vmax-v) / float64(v)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma enzima tem Vmax = %d e atinge velocidade %d na concentração de substrato %d. Qual constante de Michaelis Km = S(Vmax/v - 1) reproduz essas medições? Arredonde para duas casas decimais.", Vmax, v, S)
		ex := fmt.Sprintf("Reorganizando $v=V_{max}S/(K_m+S)$ obtém-se $K_m=%d(%d/%d-1)=%s$.", S, Vmax, v, ans)
		return emit(kind, kp, q, ans, ex, "concentração de substrato", "concentration", "inversão de Michaelis-Menten a partir de uma medição de velocidade em estado estacionário", "v tendendo a Vmax leva o Km inferido a zero", map[string]int{"Vmax": Vmax, "v": v, "S": S})

	case "inhib_competitive":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 100)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Vmax*S) / (float64(Km)*(1.0+float64(I)/float64(Ki)) + float64(S))
		ans := fmt2(val)
		q := fmt.Sprintf("Um inibidor competitivo tem Vmax = %d, Km = %d, substrato %d, inibidor %d e constante de inibição %d. Qual é a velocidade inibida Vmax S/[Km(1+I/Ki)+S]? Arredonde para duas casas decimais.", Vmax, Km, S, I, Ki)
		ex := fmt.Sprintf("O Km aparente torna-se $K_m(1+I/K_i)=%d(1+%d/%d)$, então $v=%s$.", Km, I, Ki, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentração por tempo", "inibição competitiva elevando o Km aparente com Vmax fixo", "com substrato saturante, a velocidade tende a Vmax", map[string]int{"Vmax": Vmax, "Km": Km, "S": S, "I": I, "Ki": Ki})

	case "inhib_apparent_km":
		Km := limit(1, 50)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Km) * (1.0 + float64(I)/float64(Ki))
		ans := fmt2(val)
		q := fmt.Sprintf("Na inibição competitiva com Km = %d, concentração de inibidor %d e constante de inibição %d, qual é a constante de Michaelis aparente Km(1 + I/Ki)? Arredonde para duas casas decimais.", Km, I, Ki)
		ex := fmt.Sprintf("O modificador multiplica Km por $1+%d/%d$, resultando em $K_m^{app}=%d\\cdot(1+%d/%d)=%s$.", I, Ki, Km, I, Ki, ans)
		return emit(kind, kp, q, ans, ex, "concentração de substrato", "concentration", "a inibição competitiva desloca o Km sem alterar Vmax", "inibidor zero recupera o Km não inibido", map[string]int{"Km": Km, "I": I, "Ki": Ki})

	case "inhib_noncompetitive":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 100)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Vmax*S) / ((1.0 + float64(I)/float64(Ki)) * float64(Km+S))
		ans := fmt2(val)
		q := fmt.Sprintf("Um inibidor não competitivo puro tem Vmax = %d, Km = %d, substrato %d, inibidor %d e constante de inibição %d. Qual é a velocidade inibida Vmax S/[(1+I/Ki)(Km+S)]? Arredonde para duas casas decimais.", Vmax, Km, S, I, Ki)
		ex := fmt.Sprintf("O inibidor divide Vmax por $1+%d/%d$, resultando em $v=(%d/%s)\\cdot %d/(%d+%d)=%s$.", I, Ki, Vmax, fmt4(1.0+float64(I)/float64(Ki)), S, Km, S, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentração por tempo", "inibição não competitiva pura que reduz Vmax sem alterar Km", "a velocidade não inibida é recuperada quando I = 0", map[string]int{"Vmax": Vmax, "Km": Km, "S": S, "I": I, "Ki": Ki})

	case "hill_occupancy":
		S := limit(1, 100)
		Kd := limit(1, 50)
		n := limit(1, 4)
		sn := math.Pow(float64(S), float64(n))
		kn := math.Pow(float64(Kd), float64(n))
		val := 100.0 * sn / (kn + sn)
		ans := fmt2(val)
		q := fmt.Sprintf("Um sítio de ligação cooperativo obedece a theta = S elevado a n/(Kd elevado a n + S elevado a n) com substrato %d, constante de meia saturação %d e coeficiente de Hill %d. Qual porcentagem de ocupação resulta? Arredonde para duas casas decimais.", S, Kd, n)
		ex := fmt.Sprintf("Aqui $S^n=%s$ e $K_d^n=%s$, então $\\theta=%s/(%s+%s)$, que é %s por cento.", fmtClean(sn), fmtClean(kn), fmtClean(sn), fmtClean(kn), fmtClean(sn), ans)
		return emit(kind, kp, q, ans, ex, "porcentagem de ocupação", "dimensionless", "isoterma de ligação de Hill com coeficiente n", "S = Kd resulta em 50 por cento de ocupação independentemente de n", map[string]int{"S": S, "Kd": Kd, "n": n})

	case "hill_half_fraction_S":
		Kd := limit(1, 50)
		f := limit(10, 90)
		n := limit(1, 4)
		ratio := float64(f) / float64(100-f)
		val := float64(Kd) * math.Pow(ratio, 1.0/float64(n))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma curva de ligação de Hill tem constante de meia saturação %d e coeficiente de Hill %d. Qual concentração de substrato produz %d por cento de ocupação? Arredonde para duas casas decimais.", Kd, n, f)
		ex := fmt.Sprintf("Resolver $f=S^n/(K_d^n+S^n)$ resulta em $S=K_d[f/(1-f)]^{1/n}=%d\\cdot(%d/%d)^{1/%d}=%s$.", Kd, f, 100-f, n, ans)
		return emit(kind, kp, q, ans, ex, "concentração de substrato", "concentration", "inversão da função de ocupação de Hill", "f = 50 por cento sempre retorna Kd", map[string]int{"Kd": Kd, "f": f, "n": n})

	case "hill_sensitivity":
		S := limit(1, 100)
		Kd := limit(1, 50)
		n := limit(1, 4)
		sn := math.Pow(float64(S), float64(n))
		kn := math.Pow(float64(Kd), float64(n))
		theta := sn / (kn + sn)
		val := float64(n) * (1.0 - theta)
		ans := fmt2(val)
		q := fmt.Sprintf("Para uma curva de ocupação de Hill com substrato %d, constante de meia saturação %d e coeficiente de Hill %d, qual é a sensibilidade log-log d ln(theta)/d ln S = n(1 - theta)? Arredonde para duas casas decimais.", S, Kd, n)
		ex := fmt.Sprintf("Primeiro $\\theta=%s$, então $n(1-\\theta)=%d(1-%s)=%s$. A resposta é mais acentuada na meia saturação.", fmt4(theta), n, fmt4(theta), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "sensibilidade local da função de Hill", "em S = Kd a sensibilidade é igual a n/2", map[string]int{"S": S, "Kd": Kd, "n": n})

	case "toggle_production":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		m := limit(1, 100)
		val := float64(alpha) / (1.0 + math.Pow(float64(m)/float64(K), float64(n)))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um interruptor genético toggle, um gene produz proteína a uma taxa alpha/(1 + (m/K) elevado a n) com alpha = %d, escala de repressão K = %d, coeficiente de Hill n = %d e nível de repressor m = %d. Qual é a taxa de produção? Arredonde para duas casas decimais.", alpha, K, n, m)
		ex := fmt.Sprintf("O fator de repressão é $(%d/%d)^%d=%s$, então a produção é $%d/[1+%s^%d]=%s$.", m, K, n, fmt4(math.Pow(float64(m)/float64(K), float64(n))), alpha, fmt4(float64(m)/float64(K)), n, ans)
		return emit(kind, kp, q, ans, ex, "proteína por tempo", "rate", "repressão mútua com transcrição de Hill e degradação linear", "m = 0 resulta na produção não reprimida alpha", map[string]int{"alpha": alpha, "K": K, "n": n, "m": m})

	case "toggle_stability_slope":
		m := limit(1, 100)
		K := limit(1, 100)
		n := limit(2, 4)
		x := float64(m) / float64(K)
		xn := math.Pow(x, float64(n))
		val := float64(n) * xn / (1.0 + xn)
		ans := fmt4(val)
		q := fmt.Sprintf("No estado estacionário simétrico de um toggle genético, o nível de proteína é m = %d, a escala de repressão K = %d e o coeficiente de Hill n = %d. Qual é o módulo da inclinação da nulclina |df/dm| = n(m/K) elevado a n/[1 + (m/K) elevado a n]? Dê quatro casas decimais.", m, K, n)
		ex := fmt.Sprintf("Com $x=m/K=%s$, o módulo da inclinação é $n x^n/(1+x^n)=%d\\cdot %s/(1+%s)=%s$.", fmt4(x), n, fmt4(xn), fmt4(xn), ans)
		return emit(kind, kp, q, ans, ex, "proteína por tempo por proteína", "tempo inverso", "estabilidade linear do estado estacionário simétrico do toggle", "a bistabilidade exige que esse módulo da inclinação exceda a taxa de degradação", map[string]int{"m": m, "K": K, "n": n})

	case "toggle_critical_alpha":
		delta := limit(1, 20)
		K := limit(1, 100)
		n := limit(2, 4)
		ac := (float64(n) / float64(n-1)) * math.Pow(1.0/float64(n-1), 1.0/float64(n))
		val := ac * float64(delta) * float64(K)
		ans := fmt2(val)
		q := fmt.Sprintf("Um toggle genético simétrico tem taxa de degradação delta = %d, escala de repressão K = %d e coeficiente de Hill n = %d. Qual força de produção crítica alpha crítico = A crítico vezes delta vezes K marca o início da bistabilidade, onde A crítico = [n/(n-1)](1/(n-1)) elevado a 1/n? Arredonde para duas casas decimais.", delta, K, n)
		ex := fmt.Sprintf("Para $n=%d$, o limiar adimensional é $A_c=%s$, então $\\alpha_c=%s\\cdot %d\\cdot %d=%s$.", n, fmt4(ac), fmt4(ac), delta, K, ans)
		return emit(kind, kp, q, ans, ex, "proteína por tempo", "rate", "toggle simétrico de dois genes com degradação igual e repressão de Hill", "produção mais forte além de alpha_c sustenta dois estados estáveis", map[string]int{"delta": delta, "K": K, "n": n})

	case "repress_production":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		m := limit(1, 100)
		val := float64(alpha) / (1.0 + math.Pow(float64(m)/float64(K), float64(n)))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um anel repressilador de três genes, um promotor produz proteína a uma taxa alpha/(1 + (m/K) elevado a n) com alpha = %d, K = %d, n = %d e concentração do repressor a montante m = %d. Qual é a taxa de produção? Arredonde para duas casas decimais.", alpha, K, n, m)
		ex := fmt.Sprintf("Substituindo, obtém-se $%d/[1+(%d/%d)^%d]=%s$. Repressão a montante mais forte reduz a transcrição em direção a zero.", alpha, m, K, n, ans)
		return emit(kind, kp, q, ans, ex, "proteína por tempo", "rate", "repressão cíclica em um repressilador com cinética de Hill", "m muito maior que K desliga a produção", map[string]int{"alpha": alpha, "K": K, "n": n, "m": m})

	case "repress_delay_threshold":
		g := limit(5, 60)
		delta := limit(1, g-1)
		val := math.Acos(-float64(delta)/float64(g)) / math.Sqrt(float64(g*g-delta*delta))
		ans := fmt4(val)
		q := fmt.Sprintf("Um loop de retroalimentação negativa com atraso que modela o atraso do repressilador tem ganho de loop linear g = %d por hora e taxa de degradação delta = %d por hora, com g > delta. Qual limiar de atraso tau crítico = arccos(-delta/g)/sqrt(g ao quadrado - delta ao quadrado) induz oscilações de Hopf? Dê quatro casas decimais.", g, delta)
		ex := fmt.Sprintf("Definindo $\\lambda=i\\omega$ em $\\lambda+\\delta+g e^{-\\lambda\\tau}=0$ obtém-se $\\omega=\\sqrt{g^2-\\delta^2}$ e $\\cos(\\omega\\tau)=-\\delta/g$, logo $\\tau_c=%s$ horas.", ans)
		return emit(kind, kp, q, ans, ex, "hours", "time", "retroalimentação negativa com atraso linearizada e degradação constante", "sem ganho suficiente g > delta não ocorre oscilação de Hopf com atraso", map[string]int{"g": g, "delta": delta})

	case "repress_hill_slope":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		val := float64(alpha*n) / (4.0 * float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("Um promotor de repressilador tem produção máxima %d, escala de repressão %d e coeficiente de Hill %d. Qual é o módulo da inclinação de produção alpha n/(4K) no ponto de meia repressão m = K? Arredonde para duas casas decimais.", alpha, K, n)
		ex := fmt.Sprintf("Derivando $\\alpha/[1+(m/K)^n]$ e avaliando em $m=K$ obtém-se $\\alpha n/(4K)=%d\\cdot %d/(4\\cdot %d)=%s$.", alpha, n, K, ans)
		return emit(kind, kp, q, ans, ex, "proteína por tempo por concentração", "tempo inverso", "inclinação da repressão de Hill na meia saturação", "cooperatividade de Hill mais acentuada torna a chave mais nítida", map[string]int{"alpha": alpha, "K": K, "n": n})

	case "nernst_monovalent":
		out := limit(5, 200)
		in := limit(5, 200)
		if out == in {
			out = out + 5
		}
		val := rtfMillivolt * math.Log(float64(out)/float64(in))
		ans := fmt2(val)
		q := fmt.Sprintf("A 310 K um íon monovalente tem concentração extracelular %d mM e concentração intracelular %d mM. Usando RT/F = 26,7 mV, qual é seu potencial de equilíbrio de Nernst E = 26,7 ln(fora/dentro) em mV? Arredonde para duas casas decimais.", out, in)
		ex := fmt.Sprintf("Substituindo obtém-se $E=26,7\\ln(%d/%d)=%s$ mV.", out, in, ans)
		return emit(kind, kp, q, ans, ex, "mV", "potencial elétrico", "equilíbrio de Nernst para um íon monovalente a 310 K", "concentrações iguais dão potencial zero", map[string]int{"out": out, "in": in})

	case "nernst_divalent":
		out := limit(5, 200)
		in := limit(5, 200)
		if out == in {
			out = out + 7
		}
		val := (rtfMillivolt / 2.0) * math.Log(float64(out)/float64(in))
		ans := fmt2(val)
		q := fmt.Sprintf("Um íon divalente (z = 2) tem concentração extracelular %d mM e concentração intracelular %d mM a 310 K. Com RT/F = 26,7 mV, qual é seu potencial de Nernst E = (26,7/2) ln(fora/dentro) em mV? Arredonde para duas casas decimais.", out, in)
		ex := fmt.Sprintf("Dividindo pela valência obtém-se $E=(26,7/2)\\ln(%d/%d)=%s$ mV.", out, in, ans)
		return emit(kind, kp, q, ans, ex, "mV", "potencial elétrico", "equilíbrio de Nernst para um íon divalente com z = 2", "o potencial divalente é metade do potencial monovalente para o mesmo gradiente", map[string]int{"out": out, "in": in})

	case "goldman_two_ion":
		PNa := limit(1, 50)
		PK := limit(1, 50)
		Nao := limit(5, 200)
		Nai := limit(5, 200)
		Ko := limit(1, 200)
		Ki := limit(1, 200)
		num := float64(PNa*Nao + PK*Ko)
		den := float64(PNa*Nai + PK*Ki)
		val := rtfMillivolt * math.Log(num/den)
		ans := fmt2(val)
		q := fmt.Sprintf("Para uma membrana de Goldman-Hodgkin-Katz com dois íons, com permeabilidade ao sódio %d, permeabilidade ao potássio %d, Na extracelular %d, Na intracelular %d, K extracelular %d e K intracelular %d, qual é V = 26,7 ln[(PNa Nao + PK Ko)/(PNa Nai + PK Ki)] em mV? Arredonde para duas casas decimais.", PNa, PK, Nao, Nai, Ko, Ki)
		ex := fmt.Sprintf("O numerador ponderado pelas permeabilidades é $%d\\cdot %d + %d\\cdot %d=%s$ e o denominador é $%d\\cdot %d + %d\\cdot %d=%s$, logo $V=26,7\\ln(%s/%s)=%s$ mV.", PNa, Nao, PK, Ko, fmtClean(num), PNa, Nai, PK, Ki, fmtClean(den), fmtClean(num), fmtClean(den), ans)
		return emit(kind, kp, q, ans, ex, "mV", "potencial elétrico", "voltagem de Goldman-Hodgkin-Katz para dois íons permeantes monovalentes", "se apenas o potássio for permeável a expressão se reduz ao potencial de Nernst", map[string]int{"PNa": PNa, "PK": PK, "Nao": Nao, "Nai": Nai, "Ko": Ko, "Ki": Ki})

	case "hh_na_current":
		gmax := limit(10, 200)
		m := limit(10, 90)
		V := limit(-100, 100)
		E := limit(-100, 100)
		mv := float64(m) / 100.0
		val := float64(gmax) * mv * mv * mv * float64(V-E)
		ans := fmt2(val)
		q := fmt.Sprintf("Em uma membrana de Hodgkin-Huxley a condutância máxima ao sódio é %d mS/cm ao quadrado, o portão de ativação é %d por cento e o potencial de membrana e o potencial de reversão do sódio são %d mV e %d mV. Qual é a densidade de corrente de sódio g max vezes m ao cubo vezes (V - E Na) em uA/cm ao quadrado? Arredonde para duas casas decimais.", gmax, m, V, E)
		ex := fmt.Sprintf("Com $m=%d/100$, $I_{Na}=%d\\cdot m^3\\cdot(%d-%d)=%s$ uA/cm ao quadrado.", m, gmax, V, E, ans)
		return emit(kind, kp, q, ans, ex, "uA/cm ao quadrado", "densidade de corrente", "condutância de sódio de Hodgkin-Huxley com portão de ativação ao cubo e potencial de reversão fixo", "em V = E_Na a corrente líquida de sódio se anula", map[string]int{"gmax": gmax, "m": m, "V": V, "E": E})

	case "hh_steady_state":
		alpha := limit(1, 100)
		beta := limit(1, 100)
		val := 100.0 * float64(alpha) / float64(alpha+beta)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma variável de portão de Hodgkin-Huxley tem taxa de abertura alpha = %d por ms e taxa de fechamento beta = %d por ms a uma voltagem fixa. Qual é a porcentagem de sua ativação de estado estacionário m infinito = alpha/(alpha+beta)? Arredonde para duas casas decimais.", alpha, beta)
		ex := fmt.Sprintf("Definindo $dm/dt=0$ obtém-se $m_\\infty=%d/(%d+%d)$, que é %s por cento.", alpha, alpha, beta, ans)
		return emit(kind, kp, q, ans, ex, "por cento aberto", "dimensionless", "cinética de portão de primeira ordem com voltagem fixada e taxas constantes", "taxas de abertura e fechamento iguais dão 50 por cento de ativação", map[string]int{"alpha": alpha, "beta": beta})

	case "hh_time_constant":
		alpha := limit(1, 100)
		beta := limit(1, 100)
		val := 1000.0 / float64(alpha+beta)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma variável de portão com taxa de abertura %d por segundo e taxa de fechamento %d por segundo relaxa como dm/dt = alpha(1-m) - beta m. Qual é sua constante de tempo tau = 1/(alpha + beta) em milissegundos? Arredonde para duas casas decimais.", alpha, beta)
		ex := fmt.Sprintf("A taxa de relaxamento é $\\alpha+\\beta=%d$ por segundo, então $\\tau=1/%d$ segundos $=1000/%d=%s$ ms.", alpha+beta, alpha+beta, alpha+beta, ans)
		return emit(kind, kp, q, ans, ex, "milliseconds", "time", "constante de tempo de abertura de primeira ordem a voltagem fixa", "taxas mais rápidas encurtam a constante de tempo", map[string]int{"alpha": alpha, "beta": beta})

	case "fhn_vnull_w":
		v10 := limit(-30, 30)
		i10 := limit(-20, 20)
		v := float64(v10) / 10.0
		I := float64(i10) / 10.0
		val := v - v*v*v/3.0 + I
		ans := fmt4(val)
		q := fmt.Sprintf("No modelo de FitzHugh-Nagumo a nulclina rápida é w = v - v ao cubo/3 + I. Na coordenada de membrana v = %d/10 e corrente aplicada I = %d/10, qual é w? Dê quatro casas decimais.", v10, i10)
		ex := fmt.Sprintf("Substituindo obtém-se $w=%s-(%s)^3/3+%s=%s$.", fmt4(v), fmt4(v), fmt4(I), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "nulclina cúbica rápida de FitzHugh-Nagumo", "a nulclina cúbica tem forma de N e impulsiona a excitabilidade", map[string]int{"v10": v10, "i10": i10})

	case "fhn_wnull_w":
		v10 := limit(0, 50)
		a10 := limit(1, 20)
		b10 := limit(1, 20)
		val := float64(v10+a10) / float64(b10)
		ans := fmt4(val)
		q := fmt.Sprintf("No modelo de FitzHugh-Nagumo a nulclina lenta é w = (v + a)/b. Com v = %d/10, a = %d/10 e b = %d/10, qual é w? Dê quatro casas decimais.", v10, a10, b10)
		ex := fmt.Sprintf("A razão dá $w=(%s+%s)/%s=%s$.", fmt4(float64(v10)/10.0), fmt4(float64(a10)/10.0), fmt4(float64(b10)/10.0), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "nulclina lenta de recuperação de FitzHugh-Nagumo", "b maior achata a nulclina de recuperação", map[string]int{"v10": v10, "a10": a10, "b10": b10})

	case "fhn_trace":
		v10 := limit(-20, 20)
		eps := limit(1, 20)
		b := limit(1, 10)
		v := float64(v10) / 10.0
		ev := float64(eps) / 100.0
		val := 1.0 - v*v - ev*float64(b)
		ans := fmt4(val)
		q := fmt.Sprintf("O jacobiano de FitzHugh-Nagumo em um equilíbrio com v = %d/10 é [[1 - v ao quadrado, -1], [epsilon, -epsilon b]] com epsilon = %d por cento e b = %d. Qual é o seu traço 1 - v ao quadrado - epsilon b? Dê quatro casas decimais.", v10, eps, b)
		ex := fmt.Sprintf("Avaliando obtém-se $1-(%s)^2-(%d/100)(%d)=%s$. Traço negativo contribui para a estabilidade do estado de repouso.", fmt4(v), eps, b, ans)
		return emit(kind, kp, q, ans, ex, "por tempo", "tempo inverso", "linearização de FitzHugh-Nagumo em um equilíbrio", "|v| maior torna o equilíbrio de repouso mais estável", map[string]int{"v10": v10, "eps": eps, "b": b})

	case "if_firing_rate":
		tau := limit(5, 50)
		Vin := limit(20, 100)
		Vth := limit(1, 19)
		if Vin <= Vth {
			Vin = Vth + 5
		}
		val := 1000.0 / (float64(tau) * math.Log(float64(Vin)/float64(Vin-Vth)))
		ans := fmt2(val)
		q := fmt.Sprintf("Um neurônio integra-e-dispara com vazamento tem constante de tempo de membrana %d ms, estímulo supralimiar constante R I = %d mV e limiar %d mV. Qual é a sua taxa de disparo 1000/[tau ln(Vin/(Vin - Vth))] em Hz? Arredonde para duas casas decimais.", tau, Vin, Vth)
		ex := fmt.Sprintf("O intervalo entre disparos é $T=%d\\ln(%d/(%d-%d))=%s$ ms, então a taxa é $1000/T=%s$ Hz.", tau, Vin, Vin, Vth, fmt4(float64(tau)*math.Log(float64(Vin)/float64(Vin-Vth))), ans)
		return emit(kind, kp, q, ans, ex, "Hz", "tempo inverso", "integra-e-dispara determinístico com estímulo constante e reinicialização instantânea", "estímulo se aproximando do limiar faz o intervalo entre disparos divergir", map[string]int{"tau": tau, "Vin": Vin, "Vth": Vth})

	case "if_charging":
		Vinf := limit(10, 100)
		tau := limit(5, 50)
		t := limit(1, 100)
		val := float64(Vinf) * (1.0 - math.Exp(-float64(t)/float64(tau)))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma membrana integra-e-dispara sublimiar tem estímulo assintótico %d mV e constante de tempo %d ms, partindo do repouso. Qual potencial de membrana V(t) = Vinf(1 - exp(-t/tau)) é atingido após %d ms? Arredonde para duas casas decimais.", Vinf, tau, t)
		ex := fmt.Sprintf("Substituindo obtém-se $V=%d(1-e^{-%d/%d})=%s$ mV.", Vinf, t, tau, ans)
		return emit(kind, kp, q, ans, ex, "mV", "potencial elétrico", "carregamento passivo da membrana em direção a um estímulo sublimiar constante", "t tendendo ao infinito se aproxima de Vinf", map[string]int{"Vinf": Vinf, "tau": tau, "t": t})

	case "if_refractory_rate":
		tau := limit(5, 50)
		Vin := limit(20, 100)
		Vth := limit(1, 19)
		if Vin <= Vth {
			Vin = Vth + 5
		}
		tref := limit(1, 10)
		is := float64(tau) * math.Log(float64(Vin)/float64(Vin-Vth))
		val := 1000.0 / (is + float64(tref))
		ans := fmt2(val)
		q := fmt.Sprintf("Um neurônio integra-e-dispara tem constante de tempo %d ms, estímulo constante %d mV, limiar %d mV e período refratário absoluto %d ms. Qual é a sua taxa de disparo 1000/(tau ln(Vin/(Vin - Vth)) + t ref) em Hz? Arredonde para duas casas decimais.", tau, Vin, Vth, tref)
		ex := fmt.Sprintf("O tempo de carregamento é $%s$ ms, então adicionando o período refratário de %d ms obtém-se período $%s$ ms e taxa $%s$ Hz.", fmt4(is), tref, fmt4(is+float64(tref)), ans)
		return emit(kind, kp, q, ans, ex, "Hz", "tempo inverso", "neurônio integra-e-dispara com um período refratário absoluto fixo", "períodos refratários longos limitam a taxa máxima de disparo a 1000/t ref Hz", map[string]int{"tau": tau, "Vin": Vin, "Vth": Vth, "tref": tref})
	}
	return emit(kind, kp, "Família bioquímica ou neural não tratada.", "0", "Nenhum modelo está associado a esta família.", "nenhum", "nenhum", "unknown", "unknown", nil)
}
