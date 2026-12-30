package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genSpatialEvolution(kind string, kp int) generator.Problem {
	switch kind {
	case "fisher_speed":
		D := limit(1, 50)
		r := limit(5, 100)
		val := 2.0 * math.Sqrt(float64(D)*(float64(r)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população de Fisher-KPP difunde com coeficiente D = %d mm² por dia e cresce logisticamente a uma taxa intrínseca de %d por cento ao dia. Qual é a velocidade mínima da onda viajante 2 sqrt(D r) em mm/dia? Arredonde para duas casas decimais.", D, r)
		ex := fmt.Sprintf("Com $r=%d/100$ por dia, $c^*=2\\sqrt{Dr}=2\\sqrt{%d\\cdot %d/100}=%s$ mm/dia.", r, D, r, ans)
		return emit(kind, kp, q, ans, ex, "mm/dia", "velocity", "Reação-difusão de Fisher-KPP com crescimento logístico e espalhamento linear de baixa densidade", "difusão mais rápida ou crescimento mais rápido aumenta a velocidade mínima da onda", map[string]int{"D": D, "r": r})

	case "fisher_front_pos":
		D := limit(1, 50)
		r := limit(5, 100)
		t := limit(1, 30)
		c := 2.0 * math.Sqrt(float64(D)*(float64(r)/100.0))
		val := c * float64(t)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma invasão de Fisher-KPP tem coeficiente de difusão %d mm² por dia, taxa de crescimento intrínseca %d por cento ao dia e viajou por %d dias na velocidade mínima da onda. Quanto a frente de onda avançou em mm? Arredonde para duas casas decimais.", D, r, t)
		ex := fmt.Sprintf("A velocidade mínima é $2\\sqrt{%d\\cdot %d/100}=%s$ mm/dia, então após %d dias a frente está em $x=ct=%s$ mm.", D, r, fmt4(c), t, ans)
		return emit(kind, kp, q, ans, ex, "mm", "length", "frente viajante assintótica na velocidade mínima de KPP", "a posição da frente cresce linearmente no tempo em tempos longos", map[string]int{"D": D, "r": r, "t": t})

	case "fisher_length":
		D := limit(1, 50)
		r := limit(5, 100)
		val := math.Sqrt(float64(D) / (float64(r) / 100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um modelo de Fisher-KPP o coeficiente de difusão é %d mm² por dia e a taxa de crescimento é %d por cento ao dia. Qual é o comprimento característico de reação-difusão sqrt(D/r) em mm, que define a largura da frente de onda? Arredonde para duas casas decimais.", D, r)
		ex := fmt.Sprintf("A escala de comprimento é $\\sqrt{D/r}=\\sqrt{%d/(%d/100)}=%s$ mm.", D, r, ans)
		return emit(kind, kp, q, ans, ex, "mm", "length", "equilíbrio entre difusão e reação logística perto da borda dianteira", "difusão forte ou crescimento lento alarga a frente", map[string]int{"D": D, "r": r})

	case "chemo_flux":
		chi := limit(1, 20)
		rho := limit(1, 100)
		grad := limit(1, 100)
		val := float64(chi * rho * grad)
		ans := fmt2(val)
		q := fmt.Sprintf("Na quimiotaxia de Keller-Segel uma densidade celular rho = %d responde a um gradiente químico de magnitude %d com sensibilidade quimiotática chi = %d. Qual é a magnitude do fluxo quimiotático chi rho |grad c|? Arredonde para duas casas decimais.", rho, grad, chi)
		ex := fmt.Sprintf("O fluxo direcionado é $J=\\chi\\rho|\\nabla c|=%d\\cdot %d\\cdot %d=%s$.", chi, rho, grad, ans)
		return emit(kind, kp, q, ans, ex, "células por área por tempo", "flux", "Quimiotaxia de Keller-Segel com sensibilidade constante e gradiente prescrito", "sem gradiente químico o fluxo direcionado é zero", map[string]int{"chi": chi, "rho": rho, "grad": grad})

	case "chemo_critical_mass":
		D := limit(1, 50)
		chi := limit(1, 50)
		val := 8.0 * math.Pi * float64(D) / float64(chi)
		ans := fmt2(val)
		q := fmt.Sprintf("No modelo bidimensional de Keller-Segel o coeficiente de difusão é %d e a sensibilidade quimiotática é %d. Qual é a massa crítica M crítica = 8 pi D/chi que separa a dispersão da explosão em tempo finito? Arredonde para duas casas decimais.", D, chi)
		ex := fmt.Sprintf("Substituindo, obtém-se $M_c=8\\pi\\cdot %d/%d=%s$. Acima dessa massa o fluxo atrativo supera a difusão.", D, chi, ans)
		return emit(kind, kp, q, ans, ex, "massa celular", "count", "modelo parabólico-elíptico de Keller-Segel em duas dimensões espaciais", "quimiotaxia mais forte diminui a massa crítica, enquanto a difusão a aumenta", map[string]int{"D": D, "chi": chi})

	case "chemo_peclet":
		chi := limit(1, 20)
		rho := limit(1, 100)
		L := limit(1, 100)
		D := limit(1, 50)
		val := float64(chi*rho*L) / float64(D)
		ans := fmt2(val)
		q := fmt.Sprintf("Células em agregação têm sensibilidade quimiotática %d, densidade %d, escala de comprimento %d e coeficiente de difusão %d. Qual é o número de Péclet quimiotático chi rho L/D? Arredonde para duas casas decimais.", chi, rho, L, D)
		ex := fmt.Sprintf("A razão adimensional é $Pe=%d\\cdot %d\\cdot %d/%d=%s$; valores muito maiores que um significam que a quimiotaxia direcionada domina a difusão.", chi, rho, L, D, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "razão entre deriva quimiotática e transporte difusivo ao longo do comprimento L", "quimiotaxia nula dá número de Péclet zero", map[string]int{"chi": chi, "rho": rho, "L": L, "D": D})

	case "turing_margin":
		a := limit(1, 4)
		d := limit(a+1, a+5)
		b := limit(2, 12)
		c := limit(2, 12)
		for b*c <= a*d {
			b = limit(2, 12)
			c = limit(2, 12)
		}
		Du := limit(1, 10)
		Dv := limit(10, 100)
		det := float64(b*c - a*d)
		val := float64(a*Dv) - float64(d*Du) - 2.0*math.Sqrt(float64(Du*Dv)*det)
		ans := fmt2(val)
		q := fmt.Sprintf("Um sistema de reação-difusão de duas espécies tem jacobiano [[%d, -%d], [%d, -%d]], difusividade do ativador %d e difusividade do inibidor %d. Qual é a margem de instabilidade de Turing a Dv - d Du - 2 sqrt(Du Dv det J)? Arredonde para duas casas decimais.", a, b, c, d, Du, Dv)
		ex := fmt.Sprintf("Aqui $\\det J=bc-ad=%d$, então a margem é $%d\\cdot %d-%d\\cdot %d-2\\sqrt{%d\\cdot %d\\cdot %d}=%s$. Um valor positivo significa que a difusão desestabiliza o estado homogêneo.", b*c-a*d, a, Dv, d, Du, Du, Dv, b*c-a*d, ans)
		return emit(kind, kp, q, ans, ex, "tempo inverso vezes difusividade", "taxa vezes difusividade", "sistema de Turing de duas espécies com jacobiano de reação estável e difusividades desiguais", "difusividades iguais dão margem não positiva", map[string]int{"a": a, "d": d, "b": b, "c": c, "Du": Du, "Dv": Dv})

	case "turing_det_mode":
		a := limit(1, 4)
		d := limit(a+1, a+5)
		b := limit(2, 12)
		c := limit(2, 12)
		for b*c <= a*d {
			b = limit(2, 12)
			c = limit(2, 12)
		}
		Du := limit(1, 10)
		Dv := limit(10, 100)
		k := limit(1, 5)
		k2 := float64(k * k)
		val := (float64(a)-float64(Du)*k2)*(-float64(d)-float64(Dv)*k2) + float64(b*c)
		ans := fmt2(val)
		q := fmt.Sprintf("Para um sistema de Turing com Jacobiano [[%d, -%d], [%d, -%d]], difusividades %d e %d e número de onda k = %d, qual é o determinante de J - k ao quadrado D no modo k, ou seja, (a - Du k ao quadrado)(-d - Dv k ao quadrado) + bc? Arredonde para duas casas decimais.", a, b, c, d, Du, Dv, k)
		ex := fmt.Sprintf("Com $k^2=%d$, $\\det(J-k^2D)=(%d-%d\\cdot %d)(-%d-%d\\cdot %d)+%d\\cdot %d=%s$. Determinante negativo sinaliza um modo espacial crescente.", k*k, a, Du, k*k, d, Dv, k*k, b, c, ans)
		return emit(kind, kp, q, ans, ex, "tempo inverso ao quadrado", "tempo inverso ao quadrado", "relação de dispersão de uma linearização de reação-difusão de duas espécies", "determinante negativo em algum k sinaliza instabilidade de Turing", map[string]int{"a": a, "d": d, "b": b, "c": c, "Du": Du, "Dv": Dv, "k": k})

	case "turing_critical_ratio":
		a := limit(1, 4)
		d := limit(a+1, a+6)
		b := limit(2, 14)
		c := limit(2, 14)
		for b*c <= a*d {
			b = limit(2, 14)
			c = limit(2, 14)
		}
		det := float64(b*c - a*d)
		s := (math.Sqrt(det) + math.Sqrt(det+float64(a*d))) / float64(a)
		val := s * s
		ans := fmt2(val)
		q := fmt.Sprintf("Um sistema de Turing tem Jacobiano de reação [[%d, -%d], [%d, -%d]]. Qual é a razão crítica de difusividades r crítica = Dv/Du acima da qual a difusão pode desestabilizar o estado estacionário homogêneo? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("Igualando $a r-d=2\\sqrt{r\\det J}$ com $\\det J=%d$ e resolvendo para $s=\\sqrt{r}$ obtém-se $s=(\\sqrt{%d}+\\sqrt{%d+%d})/%d$, logo $r_c=s^2=%s$.", b*c-a*d, b*c-a*d, b*c-a*d, a*d, a, ans)
		return emit(kind, kp, q, ans, ex, "razão de difusividades", "dimensionless", "início da instabilidade de Turing quando o inibidor difunde mais rápido que o ativador", "r abaixo desse limiar deixa o estado homogêneo estável", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "hw_heterozygote":
		p := limit(10, 990)
		pf := float64(p) / 1000.0
		val := 100.0 * 2.0 * pf * (1.0 - pf)
		ans := fmt2(val)
		q := fmt.Sprintf("Um locus diploide está em equilíbrio de Hardy-Weinberg com frequência alélica p = %d por mil. Qual porcentagem de indivíduos é heterozigota 2pq? Arredonde para duas casas decimais.", p)
		ex := fmt.Sprintf("Com $p=%d/1000$, $2p(1-p)=2\\cdot %s\\cdot %s$, que é %s por cento da população.", p, fmt4(pf), fmt4(1-pf), ans)
		return emit(kind, kp, q, ans, ex, "porcentagem de heterozigotos", "dimensionless", "equilíbrio de Hardy-Weinberg em uma grande população diploide com acasalamento aleatório", "a heterozigosidade máxima ocorre em p = 0,5", map[string]int{"p": p})

	case "hw_allele_from_counts":
		nAA := limit(1, 100)
		nAa := limit(1, 100)
		nBB := limit(1, 100)
		total := nAA + nAa + nBB
		val := 100.0 * float64(2*nAA+nAa) / float64(2*total)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma amostra contém %d AA, %d Aa e %d aa indivíduos. Qual é a frequência alélica p de A em porcentagem? Arredonde para duas casas decimais.", nAA, nAa, nBB)
		ex := fmt.Sprintf("Há $2\\cdot %d+%d=%d$ alelos A entre $2\\cdot %d=%d$ alelos totais, logo $p=100\\cdot %d/%d=%s$ por cento.", nAA, nAa, 2*nAA+nAa, total, 2*total, 2*nAA+nAa, 2*total, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "contagens de genótipos codominantes em uma amostra diploide", "apenas um homozigoto e nenhum heterozigoto dá p = 0 ou 100 por cento", map[string]int{"nAA": nAA, "nAa": nAa, "nBB": nBB})

	case "hw_expected_AA":
		p := limit(10, 990)
		N := limit(20, 2000)
		pf := float64(p) / 1000.0
		val := float64(N) * pf * pf
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população de %d indivíduos diploides tem frequência alélica p = %d por mil em equilíbrio de Hardy-Weinberg. Qual é o número esperado de homozigotos AA, N vezes p ao quadrado? Arredonde para duas casas decimais.", N, p)
		ex := fmt.Sprintf("A frequência esperada de AA é $p^2=(%d/1000)^2=%s$, logo a contagem esperada é $%d\\cdot %s=%s$.", p, fmt4(pf*pf), N, fmt4(pf*pf), ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "proporções genotípicas de Hardy-Weinberg na expectativa de uma amostra finita", "frequência alélica maior eleva a contagem de homozigotos quadraticamente", map[string]int{"p": p, "N": N})

	case "sel_haploid":
		p := limit(10, 990)
		w1 := limit(5, 30)
		w2 := limit(5, 30)
		for w1 == w2 {
			w2 = limit(5, 30)
		}
		pf := float64(p) / 1000.0
		f1 := float64(w1) / 10.0
		f2 := float64(w2) / 10.0
		val := 100.0 * pf * f1 / (pf*f1 + (1.0-pf)*f2)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população haploide tem frequência alélica p = %d por mil e aptidões w1 = %d décimos e w2 = %d décimos para os dois alelos. Qual é p' após uma geração de seleção de viabilidade em porcentagem? Arredonde para duas casas decimais.", p, w1, w2)
		ex := fmt.Sprintf("Após a seleção $p'=p w_1/[p w_1+(1-p)w_2]$, logo a nova frequência é %s por cento.", ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "seleção de viabilidade haploide com aptidões constantes e sem mutação ou deriva", "aptidões iguais deixam a frequência alélica inalterada", map[string]int{"p": p, "w1": w1, "w2": w2})

	case "sel_overdominance_eq":
		s := limit(1, 50)
		t := limit(1, 50)
		val := 100.0 * float64(t) / float64(s+t)
		ans := fmt2(val)
		q := fmt.Sprintf("Um locus diploide sob sobredominância tem coeficientes de seleção dos homozigotos s = %d por cento contra AA e t = %d por cento contra aa, com aptidão do heterozigoto igual a um. Qual é a frequência alélica de equilíbrio p* = t/(s+t) em porcentagem? Arredonde para duas casas decimais.", s, t)
		ex := fmt.Sprintf("A seleção balanceadora iguala $s p^*=t(1-p^*)$, dando $p^*=t/(s+t)=%d/(%d+%d)$, que é %s por cento.", t, s, t, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "seleção diploide com vantagem do heterozigoto e aptidões constantes", "coeficientes de seleção iguais colocam o equilíbrio em p = 0,5", map[string]int{"s": s, "t": t})

	case "sel_mean_fitness":
		p := limit(10, 990)
		s := limit(1, 50)
		t := limit(1, 50)
		pf := float64(p) / 1000.0
		sf := float64(s) / 100.0
		tf := float64(t) / 100.0
		val := pf*pf*(1.0-sf) + 2.0*pf*(1.0-pf) + (1.0-pf)*(1.0-pf)*(1.0-tf)
		ans := fmt4(val)
		q := fmt.Sprintf("Com frequência alélica p = %d por mil, coeficiente de seleção s = %d por cento contra AA e t = %d por cento contra aa com aptidão do heterozigoto igual a um, qual é a aptidão média p ao quadrado(1-s) + 2pq + q ao quadrado(1-t)? Dê quatro casas decimais.", p, s, t)
		ex := fmt.Sprintf("Substituindo $p=%s$, $q=%s$, $s=%s$ e $t=%s$ obtém-se aptidão média %s.", fmt4(pf), fmt4(1-pf), fmt4(sf), fmt4(tf), ans)
		return emit(kind, kp, q, ans, ex, "aptidão relativa", "dimensionless", "seleção de viabilidade diploide com coeficientes de seleção constantes", "a aptidão média fica entre a menor e a maior aptidão dos genótipos", map[string]int{"p": p, "s": s, "t": t})

	case "mutsel_haploid_q":
		muE5 := limit(1, 50)
		s := limit(1, 80)
		val := 100.0 * float64(muE5) / float64(s)
		ans := fmt2(val)
		q := fmt.Sprintf("Um locus haploide sofre mutação deletéria a uma taxa de %d vezes $10^{-5}$ e coeficiente de seleção de %d por cento. Qual é a frequência de equilíbrio mutação-seleção q* = mu/s expressa em unidades de $10^{-5}$? Arredonde para duas casas decimais.", muE5, s)
		ex := fmt.Sprintf("Com $\\mu=%d\\times 10^{-5}$ e $s=%d/100$, $q^*=\\mu/s=%s\\times 10^{-5}$.", muE5, s, ans)
		return emit(kind, kp, q, ans, ex, "unidades de $10^{-5}$", "dimensionless", "equilíbrio mutação-seleção haploide com mutação deletéria fraca", "seleção mais forte reduz a frequência de equilíbrio do mutante", map[string]int{"muE5": muE5, "s": s})

	case "mutsel_error_threshold":
		sigma := limit(2, 20)
		L := limit(10, 1000)
		val := 1000.0 * math.Log(float64(sigma)) / float64(L)
		ans := fmt2(val)
		q := fmt.Sprintf("Uma quasiespécie tem parâmetro de superioridade sigma = %d sobre a nuvem de mutantes e comprimento de genoma L = %d sítios. Qual é o limiar de erro de Eigen ln(sigma)/L expresso em unidades de $10^{-3}$ por sítio? Arredonde para duas casas decimais.", sigma, L)
		ex := fmt.Sprintf("Taxa de mutação por sítio acima de $u_c=\\ln(%d)/%d$ por sítio destrói a sequência mestra; multiplicada por 1000, isso é %s em unidades de $10^{-3}$.", sigma, L, ans)
		return emit(kind, kp, q, ans, ex, "unidades de $10^{-3}$ por sítio", "taxa de mutação por sítio", "limiar de erro de quasiespécie com aptidão multiplicativa e mutação uniforme por sítio", "genomas mais longos toleram uma taxa de erro por sítio menor", map[string]int{"sigma": sigma, "L": L})

	case "mutsel_partial_dom":
		muE5 := limit(1, 30)
		s := limit(1, 50)
		h := limit(10, 100)
		val := 10000.0 * float64(muE5) / (float64(h) * float64(s))
		ans := fmt2(val)
		q := fmt.Sprintf("Um alelo deletério diploide sofre mutação a uma taxa de %d vezes $10^{-5}$, tem coeficiente de seleção de %d por cento e coeficiente de dominância de %d por cento. No equilíbrio mutação-seleção q* = mu/(h s), qual é q* expresso em unidades de $10^{-5}$? Arredonde para duas casas decimais.", muE5, s, h)
		ex := fmt.Sprintf("Usando $\\mu=%d\\times 10^{-5}$, $s=%d/100$ e $h=%d/100$, $q^*=%s\\times 10^{-5}$.", muE5, s, h, ans)
		return emit(kind, kp, q, ans, ex, "unidades de $10^{-5}$", "dimensionless", "equilíbrio mutação-seleção diploide com dominância parcial de um alelo deletério", "dominância completa dobra a frequência de equilíbrio em relação a um alelo recessivo", map[string]int{"muE5": muE5, "s": s, "h": h})

	case "wf_fixation":
		N := limit(10, 100)
		i := limit(1, 2*N-1)
		val := 100.0 * float64(i) / float64(2*N)
		ans := fmt2(val)
		q := fmt.Sprintf("Um alelo neutro está presente em %d das %d cópias gênicas em uma população diploide de Wright-Fisher de tamanho %d. Qual é sua probabilidade de fixação eventual em porcentagem? Arredonde para duas casas decimais.", i, 2*N, N)
		ex := fmt.Sprintf("A probabilidade de fixação neutra é igual à frequência inicial $p=i/(2N)=%d/%d$, que é %s por cento.", i, 2*N, ans)
		return emit(kind, kp, q, ans, ex, "por cento de probabilidade", "dimensionless", "deriva neutra de Wright-Fisher sem seleção nem mutação", "um alelo com frequência um fixa com probabilidade 100 por cento", map[string]int{"N": N, "i": i})

	case "wf_heterozygosity":
		H0 := limit(20, 100)
		N := limit(20, 100)
		t := limit(1, 50)
		val := float64(H0) * math.Pow(1.0-1.0/(2.0*float64(N)), float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("Uma população de Wright-Fisher de tamanho diploide %d tem heterozigosidade inicial de %d por cento. Ignorando a mutação, qual porcentagem de heterozigosidade permanece após %d gerações, H0(1 - 1/(2N)) elevado a t? Arredonde para duas casas decimais.", N, H0, t)
		ex := fmt.Sprintf("Cada geração perde a fração $1/(2N)=1/%d$ da heterozigosidade, então $H_t=%d(1-1/%d)^{%d}=%s$ por cento.", 2*N, H0, 2*N, t, ans)
		return emit(kind, kp, q, ans, ex, "porcentagem de heterozigosidade", "dimensionless", "deriva neutra de Wright-Fisher sem mutação e com tamanho populacional constante", "a heterozigosidade decai em direção a zero à taxa 1/(2N)", map[string]int{"H0": H0, "N": N, "t": t})

	case "wf_variance":
		p := limit(10, 990)
		N := limit(10, 100)
		pf := float64(p) / 1000.0
		val := 10000.0 * pf * (1.0 - pf) / (2.0 * float64(N))
		ans := fmt2(val)
		q := fmt.Sprintf("Em uma população de Wright-Fisher de tamanho diploide %d, um alelo tem frequência p = %d por mil. Qual é a variância amostral de uma geração p(1-p)/(2N) expressa em unidades de $10^{-4}$? Arredonde para duas casas decimais.", N, p)
		ex := fmt.Sprintf("Com $p=%s$ e $2N=%d$, $\\mathrm{Var}(p')=p(1-p)/(2N)=%s\\times 10^{-4}$.", fmt4(pf), 2*N, ans)
		return emit(kind, kp, q, ans, ex, "unidades de $10^{-4}$", "dimensionless", "amostragem binomial de alelos no modelo de Wright-Fisher", "tamanho populacional maior reduz a variância da deriva", map[string]int{"p": p, "N": N})

	case "coal_first":
		N := limit(10, 5000)
		n := limit(2, 20)
		val := 4.0 * float64(N) / float64(n*(n-1))
		ans := fmt2(val)
		q := fmt.Sprintf("Em um coalescente de Kingman para %d linhagens em uma população diploide de tamanho %d, em que cada par coalesce à taxa 1/(2N) por geração, qual é o tempo esperado até a primeira coalescência 4N/[n(n-1)] em gerações? Arredonde para duas casas decimais.", n, N)
		ex := fmt.Sprintf("Há $\\binom{n}{2}=%d$ pares, então a taxa total é %d/(2N) por geração e o tempo médio de espera é $4N/[n(n-1)]=%s$ gerações.", n*(n-1)/2, n*(n-1)/2, ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "coalescente de Kingman com taxa de coalescência de pares 1/(2N) por geração", "mais linhagens encurtam a espera pela primeira coalescência", map[string]int{"N": N, "n": n})

	case "coal_tmrca":
		N := limit(10, 5000)
		n := limit(2, 20)
		val := 4.0 * float64(N) * float64(n-1) / float64(n)
		ans := fmt2(val)
		q := fmt.Sprintf("Para uma amostra de %d linhagens de uma população diploide de tamanho %d sob o coalescente de Kingman, qual é o tempo esperado até o ancestral comum mais recente 4N(1 - 1/n) em gerações? Arredonde para duas casas decimais.", n, N)
		ex := fmt.Sprintf("Somando os tempos de espera de k = 2 até k = n, obtém-se $4N(1-1/n)=4\\cdot %d\\cdot %d/%d=%s$ gerações.", N, n-1, n, ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "TMRCA do coalescente de Kingman para uma amostra de n linhagens", "amostras maiores se estabilizam perto de 4N gerações", map[string]int{"N": N, "n": n})

	case "coal_branch_length":
		N := limit(10, 5000)
		n := limit(2, 20)
		h := 0.0
		for k := 1; k <= n-1; k++ {
			h += 1.0 / float64(k)
		}
		val := 4.0 * float64(N) * h
		ans := fmt2(val)
		q := fmt.Sprintf("No coalescente de Kingman com tamanho populacional diploide %d, qual é o comprimento total esperado dos ramos 4N H sub n-1 em gerações para uma amostra de %d linhagens, onde H é o número harmônico? Arredonde para duas casas decimais.", N, n)
		ex := fmt.Sprintf("Somando $4N/(k-1)$ para k = 2 até %d, obtém-se $4N H_{%d}=4\\cdot %d\\cdot %s=%s$ gerações.", n, n-1, N, fmt4(h), ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "comprimento total dos ramos de uma árvore do coalescente de Kingman", "o comprimento total dos ramos governa a diversidade neutra esperada entre pares", map[string]int{"N": N, "n": n})

	case "repl_payoff_diff":
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		d := limit(1, 20)
		x := limit(10, 90)
		xf := float64(x) / 100.0
		val := float64(a-b-c+d)*xf + float64(b-d)
		ans := fmt2(val)
		q := fmt.Sprintf("Um jogo simétrico de duas estratégias tem matriz de payoff [[%d, %d], [%d, %d]] e frequência da estratégia 1 igual a %d por cento. Qual é a diferença de payoff f1 - f2 = (a-b-c+d)x + (b-d)? Arredonde para duas casas decimais.", a, b, c, d, x)
		ex := fmt.Sprintf("Substituindo $x=%d/100$, obtém-se $f_1-f_2=(%d-%d-%d+%d)(%d/100)+(%d-%d)=%s$.", x, a, b, c, d, x, b, d, ans)
		return emit(kind, kp, q, ans, ex, "diferença de payoff", "payoff", "jogo matricial simétrico de duas estratégias em uma população bem misturada", "diferença de payoff zero marca um equilíbrio interior", map[string]int{"a": a, "b": b, "c": c, "d": d, "x": x})

	case "repl_equilibrium":
		a := limit(8, 20)
		c := limit(1, 7)
		d := limit(8, 20)
		b := limit(1, 7)
		denom := a - b - c + d
		val := 100.0 * float64(d-b) / float64(denom)
		ans := fmt2(val)
		q := fmt.Sprintf("Um sistema replicador de duas estratégias tem matriz de payoff [[%d, %d], [%d, %d]]. Qual é a frequência de equilíbrio interior da estratégia 1, x* = (d-b)/(a-b-c+d), em porcentagem? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("A equação do replicador muda de sinal quando $f_1=f_2$, dando $x^*=(%d-%d)/(%d-%d-%d+%d)=%s$, que é %s por cento.", d, b, a, b, c, d, fmt4(float64(d-b)/float64(denom)), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "equilíbrio misto interior de um jogo simétrico de duas estratégias", "se os payoffs fizerem o equilíbrio sair de (0,1), uma estratégia domina", map[string]int{"a": a, "b": b, "c": c, "d": d})

	case "repl_growth":
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		d := limit(1, 20)
		x := limit(10, 90)
		xf := float64(x) / 100.0
		diff := float64(a-b-c+d)*xf + float64(b-d)
		val := xf * (1.0 - xf) * diff
		ans := fmt2(val)
		q := fmt.Sprintf("Para a equação do replicador dx/dt = x(1-x)(f1-f2) com matriz de payoff [[%d, %d], [%d, %d]] e frequência atual x = %d por cento, qual é dx/dt? Arredonde para duas casas decimais.", a, b, c, d, x)
		ex := fmt.Sprintf("A diferença de payoff é $%s$, então $dx/dt=(%s)(1-%s)(%s)=%s$.", fmt4(diff), fmt4(xf), fmt4(xf), fmt4(diff), ans)
		return emit(kind, kp, q, ans, ex, "por unidade de tempo", "tempo inverso", "dinâmica do replicador para um jogo simétrico de duas estratégias", "o crescimento se anula nas estratégias puras e nos equilíbrios interiores", map[string]int{"a": a, "b": b, "c": c, "d": d, "x": x})

	case "ess_hawk_dove":
		V := limit(5, 50)
		C := limit(V+1, 150)
		val := 100.0 * float64(V) / float64(C)
		ans := fmt2(val)
		q := fmt.Sprintf("No jogo falcão-pomba o valor do recurso é V = %d e o custo da lesão é C = %d. Qual é a frequência mista evolutivamente estável de falcões, V/C, em porcentagem? Arredonde para duas casas decimais.", V, C)
		ex := fmt.Sprintf("A única EEE mista tem frequência de falcões $V/C=%d/%d$, que é %s por cento. A diferença de payoff entre falcões e pombas se anula ali.", V, C, ans)
		return emit(kind, kp, q, ans, ex, "porcentagem de falcões", "dimensionless", "disputa simétrica falcão-pomba com valor do recurso V e custo da lesão C > V", "custo de lesão maior diminui a frequência de falcões na EEE", map[string]int{"V": V, "C": C})

	case "ess_invasion":
		a := limit(1, 50)
		c := limit(1, 50)
		for a == c {
			c = limit(1, 50)
		}
		val := float64(c - a)
		ans := fmt2(val)
		q := fmt.Sprintf("Em um jogo simétrico de duas estratégias, a estratégia residente ganha %d contra si mesma, enquanto um mutante raro ganha %d contra a residente. Qual é a aptidão de invasão do mutante c - a? Arredonde para duas casas decimais.", a, c)
		ex := fmt.Sprintf("A vantagem de crescimento de um mutante raro é $c-a=%d-%d=%s$. Valores positivos significam que a residente não é evolutivamente estável contra esse mutante.", c, a, ans)
		return emit(kind, kp, q, ans, ex, "diferença de payoff", "payoff", "teste de invasão por mutante raro para uma residente de estratégia pura", "aptidão de invasão zero exige uma verificação de estabilidade de segunda ordem", map[string]int{"a": a, "c": c})

	case "ess_mixed_general":
		a := limit(1, 5)
		d := limit(1, 5)
		b := limit(10, 30)
		c := limit(10, 30)
		denom := a - b - c + d
		val := 100.0 * float64(d-b) / float64(denom)
		ans := fmt2(val)
		q := fmt.Sprintf("Um jogo simétrico de anti-coordenação tem matriz de payoff [[%d, %d], [%d, %d]]. Qual é sua frequência mista evolutivamente estável x* = (d-b)/(a-b-c+d) em porcentagem? Arredonde para duas casas decimais.", a, b, c, d)
		ex := fmt.Sprintf("Com $a-b-c+d=%d$ negativo, o equilíbrio interior $x^*=(%d-%d)/(%d)=%s$ é estável, o que é %s por cento.", denom, d, b, denom, fmt4(float64(d-b)/float64(denom)), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "EEE mista de um jogo simétrico de anti-coordenação com a-b-c+d < 0", "inclinação negativa no equilíbrio interior torna o polimorfismo estável", map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
	return emit(kind, kp, "Família espacial ou evolutiva não tratada.", "0", "Nenhum modelo está associado a esta família.", "nenhum", "nenhum", "unknown", "unknown", nil)
}
