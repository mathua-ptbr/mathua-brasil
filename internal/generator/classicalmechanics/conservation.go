package classicalmechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 21. mech.cons.work_energy
func consWorkConstant(cid string, kp int) generator.Problem {
	// Work W = F * d * cos(theta)
	F := rInt(10, 140)
	d := rInt(2, 45)
	deg := rInt(15, 75)
	rad := float64(deg) * math.Pi / 180.0
	W := float64(F*d) * math.Cos(rad)
	ansStr := fmtRound2(W)
	q := fmt.Sprintf("Um trabalhador puxa uma caixa em linha reta ao longo de um piso horizontal por um deslocamento $d = %d\\text{ m}$ usando uma força constante $F = %d\\text{ N}$ inclinada em $\\theta = %d^\\circ$ acima do piso. Encontre o trabalho mecânico $W$ realizado por essa força em joules. Arredonde para 2 casas decimais.", d, F, deg)
	ex := fmt.Sprintf("O trabalho mecânico é $W = F d\\cos\\theta = (%d)(%d)\\cos(%d^\\circ) = %s\\text{ J}$.", F, d, deg, ansStr)
	return mkProblem(cid, kp, "cons_work_const", q, ansStr, ex,
		map[string]string{"F": strconv.Itoa(F), "d": strconv.Itoa(d), "deg": strconv.Itoa(deg)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "positivo quando a componente da força se alinha com o deslocamento",
			coordinates: "plano vertical-horizontal 2D", modelValidity: "força constante ao longo de deslocamento retilíneo",
			limitingCase: "theta = 0 dá F*d; theta = 90 graus dá 0",
		})
}

func consWorkSpringVar(cid string, kp int) generator.Problem {
	// Work done BY spring from x1 to x2: W_s = -1/2 * k * (x2^2 - x1^2)
	halfK := rInt(10, 160) // k = 2*halfK in [20..320] N/m
	k := 2 * halfK
	x1 := rInt(1, 8)
	x2 := rInt(1, 10)
	if x1 == x2 {
		x2++
	}
	ws := -halfK * (x2*x2 - x1*x1)
	q := fmt.Sprintf("Uma mola ideal de Hooke com rigidez $k = %d\\text{ N/m}$ (força $F_s = -k x$) é movida de $x_1 = %d\\text{ m}$ para $x_2 = %d\\text{ m}$. Qual é o trabalho $W_s$ em joules realizado pela força da mola durante esse deslocamento? (insira um número)", k, x1, x2)
	ex := fmt.Sprintf("Integrando $F_s = -k x$ obtém-se $W_s = -\\frac{1}{2}k(x_2^2 - x_1^2) = -%d(%d^2 - %d^2) = %d\\text{ J}$.", halfK, x2, x1, ws)
	return mkProblem(cid, kp, "cons_work_spring", q, strconv.Itoa(ws), ex,
		map[string]string{"k": strconv.Itoa(k), "x1": strconv.Itoa(x1), "x2": strconv.Itoa(x2)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "positivo quando a mola puxa ao longo do movimento",
			coordinates: "coordenada de alongamento 1D x a partir do equilíbrio", modelValidity: "mola ideal linear de Hooke",
			limitingCase: "x2 = x1 dá W_s = 0",
		})
}

func consWorkEnergySpeed(cid string, kp int) generator.Problem {
	// Work-energy theorem: v2 = sqrt(v1^2 + 2*(F - fk)*d / m)
	m := rInt(2, 24)
	v1 := rInt(2, 16)
	fk := rInt(5, 35)
	F := rInt(fk+6, fk+95)
	d := rInt(2, 28)
	v2 := math.Sqrt(float64(v1*v1) + 2.0*float64((F-fk)*d)/float64(m))
	ansStr := fmtRound2(v2)
	q := fmt.Sprintf("Um trenó de massa $m = %d\\text{ kg}$ parte de $v_1 = %d\\text{ m/s}$ e desliza $d = %d\\text{ m}$ por um piso horizontal sob uma força de reboque para frente $F = %d\\text{ N}$ oposta por atrito cinético $f_k = %d\\text{ N}$. Use o teorema trabalho-energia para encontrar sua velocidade final $v_2$ em m/s. Arredonde para 2 casas decimais.", m, v1, d, F, fk)
	ex := fmt.Sprintf("O trabalho resultante é $W_{\\text{net}} = (%d - %d)(%d) = %d\\text{ J}$. De $\\frac{1}{2}m(v_2^2 - v_1^2) = W_{\\text{net}}$, $v_2 = \\sqrt{%d^2 + 2(%d)/%d} = %s\\text{ m/s}$.", F, fk, d, (F-fk)*d, v1, (F-fk)*d, m, ansStr)
	return mkProblem(cid, kp, "cons_work_speed", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v1": strconv.Itoa(v1), "d": strconv.Itoa(d), "F": strconv.Itoa(F), "fk": strconv.Itoa(fk)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade final positiva",
			coordinates: "trajetória horizontal 1D (x)", modelValidity: "teorema trabalho-energia para partícula pontual, v << c",
			limitingCase: "F = fk dá W_net = 0 e v2 = v1",
		})
}

// 22. mech.cons.power_efficiency (baseline floor = 58 -> high support!)
func consPowerAvg(cid string, kp int) generator.Problem {
	// Average power to accelerate mass m from v1 to v2 over time dt: P_avg = m*(v2^2 - v1^2)/(2*dt)
	m := rInt(4, 60)
	v1 := rInt(0, 15)
	v2 := rInt(v1+4, v1+35)
	dt := rInt(2, 20)
	pAvg := 0.5 * float64(m*(v2*v2-v1*v1)) / float64(dt)
	ansStr := fmtRound2(pAvg)
	q := fmt.Sprintf("Um carrinho elétrico de massa $m = %d\\text{ kg}$ acelera em um trilho nivelado sem atrito de $v_1 = %d\\text{ m/s}$ para $v_2 = %d\\text{ m/s}$ em $\\Delta t = %d\\text{ s}$. Encontre a potência mecânica média fornecida em watts. Arredonde para 2 casas decimais.", m, v1, v2, dt)
	ex := fmt.Sprintf("O ganho de energia cinética é $\\Delta K = \\frac{1}{2}(%d)(%d^2 - %d^2) = %.2f\\text{ J}$. Dividindo por $\\Delta t = %d\\text{ s}$ obtém-se $P_{\\text{avg}} = %s\\text{ W}$.", m, v2, v1, 0.5*float64(m*(v2*v2-v1*v1)), dt, ansStr)
	return mkProblem(cid, kp, "cons_power_avg", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v1": strconv.Itoa(v1), "v2": strconv.Itoa(v2), "dt": strconv.Itoa(dt)},
		physicsMeta{
			unit: "W", dimension: "M*L^2*T^-3", signConvention: "potência positiva fornecida ao carrinho",
			coordinates: "trilho nivelado 1D (x)", modelValidity: "sem perdas dissipativas, massa constante",
			limitingCase: "v2 = v1 dá P_avg = 0",
		})
}

func consPowerInstFv(cid string, kp int) generator.Problem {
	// Instantaneous power climbing incline at constant speed v against gravity + drag: P = (m*g*sin(deg) + Fd)*v
	m := rInt(50, 450)
	deg := rInt(5, 35)
	fd := rInt(40, 350)
	v := rInt(3, 25)
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	P := (float64(m)*g*math.Sin(rad) + float64(fd)) * float64(v)
	ansStr := fmtRound2(P)
	q := fmt.Sprintf("Um veículo de massa $m = %d\\text{ kg}$ sobe uma colina inclinada em $\\theta = %d^\\circ$ com velocidade constante $v = %d\\text{ m/s}$ ($g = 10\\text{ m/s}^2$) contra resistência aerodinâmica e de rolamento $F_d = %d\\text{ N}$. Encontre a potência instantânea do motor em watts. Arredonde para 2 casas decimais.", m, deg, v, fd)
	ex := fmt.Sprintf("A força motriz necessária é $F = mg\\sin(%d^\\circ) + %d$, então $P = F v = (%d(10)\\sin(%d^\\circ) + %d)(%d) = %s\\text{ W}$.", deg, fd, m, deg, fd, v, ansStr)
	return mkProblem(cid, kp, "cons_power_climb", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "v": strconv.Itoa(v), "fd": strconv.Itoa(fd), "g": "10"},
		physicsMeta{
			unit: "W", dimension: "M*L^2*T^-3", signConvention: "potência de saída positiva ao longo da velocidade",
			coordinates: "coordenada rotacionada da colina", modelValidity: "velocidade constante ao longo de inclinação uniforme",
			limitingCase: "theta = 0 reduz para P = Fd*v",
		})
}

func consPowerEfficiency(cid string, kp int) generator.Problem {
	// Hoist lifting mass m at speed v with efficiency eta (0.40..0.95) -> P_in = m*g*v / eta
	m := rInt(20, 260)
	v := rInt(1, 12)
	etaPct := rInt(40, 95)
	eta := float64(etaPct) / 100.0
	g := 10.0
	pIn := float64(m*v) * g / eta
	ansStr := fmtRound2(pIn)
	q := fmt.Sprintf("Um guindaste com eficiência mecânica $\\eta = %.2f$ eleva uma viga de massa $m = %d\\text{ kg}$ verticalmente com velocidade constante $v = %d\\text{ m/s}$ ($g = 10\\text{ m/s}^2$). Encontre a potência elétrica de entrada necessária $P_{\\text{in}}$ em watts. Arredonde para 2 casas decimais.", eta, m, v)
	ex := fmt.Sprintf("A potência útil de saída é $P_{\\text{out}} = mgv = %d(10)(%d) = %d\\text{ W}$. Dividindo pela eficiência $\\eta = %.2f$ obtém-se $P_{\\text{in}} = %s\\text{ W}$.", m, v, m*10*v, eta, ansStr)
	return mkProblem(cid, kp, "cons_power_eff", q, ansStr, ex,
		map[string]string{"eta": fmt.Sprintf("%.2f", eta), "m": strconv.Itoa(m), "v": strconv.Itoa(v), "g": "10"},
		physicsMeta{
			unit: "W", dimension: "M*L^2*T^-3", signConvention: "potência de entrada positiva",
			coordinates: "elevação vertical 1D (y)", modelValidity: "velocidade de elevação constante, 0 < eta <= 1",
			limitingCase: "eta = 1 dá P_in = mgv",
		})
}

// 23. mech.cons.conservative_forces
func consForceWorkDiff(cid string, kp int) generator.Problem {
	// Work done by conservative force with U(x,y) = a*x^2 + b*x*y + c*y^2 from (x1,y1) to (x2,y2): W = U(1) - U(2)
	a := rInt(1, 9)
	b := rInt(-6, 8)
	c := rInt(1, 9)
	x1 := rInt(-5, 6)
	y1 := rInt(-5, 6)
	x2 := rInt(-5, 6)
	y2 := rInt(-5, 6)
	if x1 == x2 && y1 == y2 {
		x2 += 2
	}
	u1 := a*x1*x1 + b*x1*y1 + c*y1*y1
	u2 := a*x2*x2 + b*x2*y2 + c*y2*y2
	W := u1 - u2
	q := fmt.Sprintf("Uma partícula se move em um campo conservativo 2D com energia potencial $U(x, y) = %d x^2 + (%d) x y + %d y^2$ (em joules, $x, y$ em metros). Qual trabalho $W$ em joules é realizado pela força conservativa ao longo de qualquer caminho de $(%d, %d)\\text{ m}$ até $(%d, %d)\\text{ m}$? (insira um número)", a, b, c, x1, y1, x2, y2)
	ex := fmt.Sprintf("Calcule $U(%d, %d) = %d\\text{ J}$ e $U(%d, %d) = %d\\text{ J}$. Pela independência do caminho, $W = U_1 - U_2 = %d - (%d) = %d\\text{ J}$.", x1, y1, u1, x2, y2, u2, u1, u2, W)
	return mkProblem(cid, kp, "cons_force_work_u", q, strconv.Itoa(W), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "W = U_inicial - U_final = -Delta U",
			coordinates: "Cartesiano 2D (x, y)", modelValidity: "força conservativa F = -grad U, independente do caminho",
			limitingCase: "laço fechado (x2, y2) = (x1, y1) resulta em W = 0",
		})
}

func consForcePotEnergy(cid string, kp int) generator.Problem {
	// Total potential energy U = m*g*y + 1/2*k*x^2
	m := rInt(2, 30)
	y := rInt(1, 25)
	halfK := rInt(5, 90)
	k := 2 * halfK
	x := rInt(1, 8)
	g := 10
	U := m*g*y + halfK*x*x
	q := fmt.Sprintf("Uma massa $m = %d\\text{ kg}$ está a uma altura $y = %d\\text{ m}$ acima do datum $U_g = 0$ ($g = 10\\text{ m/s}^2$) enquanto presa a uma mola hookeana de rigidez $k = %d\\text{ N/m}$ distendida em $x = %d\\text{ m}$ a partir do equilíbrio. Qual é sua energia potencial total $U$ em joules? (insira um número)", m, y, k, x)
	ex := fmt.Sprintf("Some as energias potenciais gravitacional e elástica: $U = m g y + \\frac{1}{2} k x^2 = %d(10)(%d) + %d(%d)^2 = %d\\text{ J}$.", m, y, halfK, x, U)
	return mkProblem(cid, kp, "cons_force_total_u", q, strconv.Itoa(U), ex,
		map[string]string{"m": strconv.Itoa(m), "y": strconv.Itoa(y), "k": strconv.Itoa(k), "x": strconv.Itoa(x), "g": "10"},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "U_g = 0 em y = 0, U_s = 0 em x = 0",
			coordinates: "altura vertical y e distensão da mola x", modelValidity: "gravidade uniforme, mola hookeana linear",
			limitingCase: "x = 0 e y = 0 dá U = 0",
		})
}

func consForceGradient(cid string, kp int) generator.Problem {
	// F_x = -dU/dx for U(x) = a*x^3 + b*x^2 + c*x at x = x0
	a := rInt(1, 9)
	b := rInt(-12, 12)
	c := rInt(-18, 18)
	x0 := rNonZero(-6, 8)
	fx := -(3*a*x0*x0 + 2*b*x0 + c)
	q := fmt.Sprintf("Uma partícula se move em uma dimensão sob energia potencial $U(x) = %d x^3 + (%d) x^2 + (%d) x$ (em joules, $x$ em metros). Qual é a força conservativa $F_x$ em newtons em $x = %d\\text{ m}$? (insira um número)", a, b, c, x0)
	ex := fmt.Sprintf("Derivando com sinal negativo, obtém-se $F_x(x) = -dU/dx = -(3(%d)x^2 + 2(%d)x + (%d))$. Em $x = %d\\text{ m}$, $F_x = %d\\text{ N}$.", a, b, c, x0, fx)
	return mkProblem(cid, kp, "cons_force_grad", q, strconv.Itoa(fx), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "x0": strconv.Itoa(x0)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "F_x = -dU/dx aponta para U menor",
			coordinates: "Cartesiano 1D (x)", modelValidity: "potencial conservativo 1D suave",
			limitingCase: "U constante dá F_x = 0 em todo lugar",
		})
}

// 24. mech.cons.energy_conservation (baseline floor = 53)
func consEnergyTrackSpring(cid string, kp int) generator.Problem {
	// Block of mass m sliding from height h at speed v1 onto level track hitting spring k -> max compression x_max = sqrt((m*v1^2 + 2*m*g*h)/k)
	m := rInt(2, 22)
	v1 := rInt(1, 14)
	h := rInt(1, 18)
	k := rInt(40, 400)
	g := 10.0
	E := 0.5*float64(m*v1*v1) + float64(m*h)*g
	xMax := math.Sqrt(2.0 * E / float64(k))
	ansStr := fmtRound2(xMax)
	q := fmt.Sprintf("Um bloco de massa $m = %d\\text{ kg}$ parte de uma altura $h = %d\\text{ m}$ com velocidade $v_1 = %d\\text{ m/s}$, desliza por uma rampa curva sem atrito ($g = 10\\text{ m/s}^2$) até um piso horizontal e comprime uma mola horizontal de rigidez $k = %d\\text{ N/m}$ até parar. Encontre a compressão máxima da mola $x_{\\max}$ em metros. Arredonde para 2 casas decimais.", m, h, v1, k)
	ex := fmt.Sprintf("A energia mecânica $E = \\frac{1}{2}m v_1^2 + m g h = %.2f\\text{ J}$ se converte completamente em $\\frac{1}{2}k x_{\\max}^2$, resultando em $x_{\\max} = \\sqrt{2(%.2f)/%d} = %s\\text{ m}$.", E, E, k, ansStr)
	return mkProblem(cid, kp, "cons_energy_spring_max", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "h": strconv.Itoa(h), "v1": strconv.Itoa(v1), "k": strconv.Itoa(k), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "magnitude positiva da compressão",
			coordinates: "altura y e compressão da mola x", modelValidity: "atrito nulo, mola hookeana ideal, g uniforme",
			limitingCase: "k -> infinito dá x_max -> 0",
		})
}

func consEnergyTurningPt(cid string, kp int) generator.Problem {
	// Speed v(x) = sqrt(2*(E - U(x))/m) in potential U(x) = a*x^2 + b*x
	m := rInt(2, 18)
	a := rInt(2, 16)
	b := rInt(-8, 12)
	x := rInt(1, 6)
	uAtX := a*x*x + b*x
	eMin := uAtX + 10
	if eMin < 20 {
		eMin = 20
	}
	E := rInt(eMin, eMin+140)
	v := math.Sqrt(2.0 * float64(E-uAtX) / float64(m))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ tem energia mecânica total conservada $E = %d\\text{ J}$ no potencial 1D $U(x) = %d x^2 + (%d) x$ (em joules, $x$ em metros). Encontre sua velocidade em m/s ao passar por $x = %d\\text{ m}$. Arredonde para 2 casas decimais.", m, E, a, b, x)
	ex := fmt.Sprintf("Em $x = %d\\text{ m}$, $U(%d) = %d\\text{ J}$, restando energia cinética $K = E - U = %d\\text{ J}$. Assim, $v = \\sqrt{2(%d)/%d} = %s\\text{ m/s}$.", x, x, uAtX, E-uAtX, E-uAtX, m, ansStr)
	return mkProblem(cid, kp, "cons_energy_speed_u", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "E": strconv.Itoa(E), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "x": strconv.Itoa(x)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "magnitude não negativa da velocidade",
			coordinates: "Cartesiano 1D (x)", modelValidity: "região classicamente permitida E >= U(x), força conservativa",
			limitingCase: "E = U(x) é um ponto de retorno clássico onde v = 0",
		})
}

func consEnergyNonCons(cid string, kp int) generator.Problem {
	// Block starts at height h at rest, slides down smooth curve onto rough level floor with mu_k -> stopping distance d = h / mu_k,
	// OR with initial speed v1: d = (v1^2/(2g) + h) / mu_k!
	v1 := rInt(2, 22)
	h := rInt(2, 25)
	mukInt := rInt(15, 80)
	muk := float64(mukInt) / 100.0
	g := 10.0
	d := (float64(v1*v1)/(2.0*g) + float64(h)) / muk
	ansStr := fmtRound2(d)
	q := fmt.Sprintf("Uma caixa parte de uma altura $h = %d\\text{ m}$ com velocidade $v_1 = %d\\text{ m/s}$, desliza por uma rampa sem atrito ($g = 10\\text{ m/s}^2$) até um piso horizontal rugoso com coeficiente de atrito cinético $\\mu_k = %.2f$ e para. Encontre a distância horizontal de parada $d$ no piso rugoso em metros. Arredonde para 2 casas decimais.", h, v1, muk)
	ex := fmt.Sprintf("A energia específica inicial $v_1^2/2 + g h$ é dissipada pelo atrito $\\mu_k g d$, então a massa se cancela e $d = (%d^2/(20) + %d)/%.2f = %s\\text{ m}$.", v1, h, muk, ansStr)
	return mkProblem(cid, kp, "cons_energy_rough_d", q, ansStr, ex,
		map[string]string{"h": strconv.Itoa(h), "v1": strconv.Itoa(v1), "mu_k": fmt.Sprintf("%.2f", muk), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "distância positiva de deslizamento ao longo do piso",
			coordinates: "altura h e distância horizontal d", modelValidity: "rampa sem atrito, atrito cinético seco uniforme no piso",
			limitingCase: "v1 = 0 reduz para d = h / mu_k",
		})
}

// 25. mech.cons.stability_equilibria
func consStabEquilBarrier(cid string, kp int) generator.Problem {
	// Cubic potential U(x) = a*x^3 - 3*a*r^2*x has equilibria at x = -r (max, U = 2*a*r^3) and x = +r (min, U = -2*a*r^3).
	// Barrier height Delta U = 4*a*r^3!
	a := rInt(1, 16)
	r := rInt(1, 10)
	c := 3 * a * r * r
	barrier := 4 * a * r * r * r
	q := fmt.Sprintf("Uma partícula se move no potencial unidimensional $U(x) = %d x^3 - %d x$ (em joules, $x$ em metros). Qual é a altura da barreira de potencial $\\Delta U = U(x_{\\max}) - U(x_{\\min})$ em joules que separa seu máximo instável de seu mínimo estável? (insira um número)", a, c)
	ex := fmt.Sprintf("Fazendo $U'(x) = 3(%d)x^2 - %d = 0$ obtém-se $x = \\pm %d\\text{ m}$. Com $U''(x) = 6(%d)x$, $x = -%d\\text{ m}$ é o máximo ($U = %d\\text{ J}$) e $x = +%d\\text{ m}$ é o mínimo ($U = -%d\\text{ J}$), resultando em $\\Delta U = %d\\text{ J}$.", a, c, r, a, r, 2*a*r*r*r, r, 2*a*r*r*r, barrier)
	return mkProblem(cid, kp, "cons_stab_barrier", q, strconv.Itoa(barrier), ex,
		map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "altura positiva da barreira U_max - U_min",
			coordinates: "Cartesiano 1D (x)", modelValidity: "potencial conservativo suave com extremos locais",
			limitingCase: "c -> 0 funde ambos os extremos em um ponto de inflexão cúbico com Delta U = 0",
		})
}

func consStabCurvature(cid string, kp int) generator.Problem {
	// Potential U(x) = a*x^2 - b*x + c -> minimum at x0 = b/(2a), effective stiffness U''(x0) = 2a;
	// Better: U(x) = a*x^4 - b*x^2 (double well!) -> minima at x0 = +/- sqrt(b/(2a)), U''(x0) = 12*a*x0^2 - 2*b = 4*b!
	// Even richer: U(x) = A/x^2 - B/x (molecular/orbital-like!) -> U'(x) = -2A/x^3 + B/x^2 = 0 => x0 = 2A/B;
	// U''(x0) = 6A/x0^4 - 2B/x0^3 = B^4/(8 A^3)! Wait: let's keep numbers clean! Pick x0 in [1..8], k in [2..25] => B = k*x0^2?
	// Let's check: U(x) = a*x^3 - b*x (a in 1..15, b in 3..120): stable minimum at x0 = sqrt(b/(3a)), U''(x0) = 6*a*x0 = 2*sqrt(3*a*b)!
	a := rInt(1, 20)
	b := rInt(3, 120)
	kEff := 2.0 * math.Sqrt(3.0*float64(a*b))
	ansStr := fmtRound2(kEff)
	q := fmt.Sprintf("Uma partícula se move no potencial unidimensional $U(x) = %d x^3 - %d x$ (em joules, $x$ em metros). Encontre a rigidez efetiva $k_{\\text{eff}} = U''(x_0)$ em N/m em seu equilíbrio estável $x_0 > 0$. Arredonde para 2 casas decimais.", a, b)
	ex := fmt.Sprintf("Resolvendo $U'(x) = 3(%d)x^2 - %d = 0$ obtém-se $x_0 = \\sqrt{%d/%d}$. Calculando $U''(x_0) = 6(%d)x_0 = 2\\sqrt{3(%d)(%d)} = %s\\text{ N/m}$.", a, b, b, 3*a, a, a, b, ansStr)
	return mkProblem(cid, kp, "cons_stab_keff", q, ansStr, ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "N/m", dimension: "M*T^-2", signConvention: "curvatura positiva U''(x0) > 0 no mínimo estável",
			coordinates: "Cartesiano 1D (x)", modelValidity: "potencial suave em torno de um mínimo não degenerado",
			limitingCase: "b -> 0 leva k_eff -> 0 à medida que o mínimo colapsa em uma inflexão",
		})
}

func consStabSmallOsc(cid string, kp int) generator.Problem {
	// Small-oscillation angular frequency around stable minimum of double well U(x) = a*x^4 - b*x^2:
	// U'(x) = 4ax^3 - 2bx = 0 -> stable minima at x0^2 = b/(2a); U''(x0) = 12a(b/(2a)) - 2b = 4b!
	// So omega = sqrt(4*b / m) independent of a! (Great physics insight!)
	a := rInt(1, 15)
	b := rInt(4, 140)
	m := rInt(1, 25)
	omega := math.Sqrt(4.0 * float64(b) / float64(m))
	ansStr := fmtRound2(omega)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ se move no potencial de poço duplo $U(x) = %d x^4 - %d x^2$ (em joules, $x$ em metros). Encontre a frequência angular $\\omega$ em rad/s de pequenas oscilações em torno de qualquer um dos equilíbrios estáveis. Arredonde para 2 casas decimais.", m, a, b)
	ex := fmt.Sprintf("Os mínimos satisfazem $4(%d)x_0^2 = 2(%d) \\implies x_0^2 = %d/%d$. A curvatura é $U''(x_0) = 12(%d)x_0^2 - 2(%d) = 4(%d) = %d\\text{ N/m}$, resultando em $\\omega = \\sqrt{%d/%d} = %s\\text{ rad/s}$.", a, b, b, 2*a, a, b, b, 4*b, 4*b, m, ansStr)
	return mkProblem(cid, kp, "cons_stab_omega", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência angular positiva de pequenas oscilações",
			coordinates: "Cartesiano 1D (x)", modelValidity: "pequena amplitude |x - x0| << x0 em torno do mínimo estável",
			limitingCase: "b -> 0 dá um poço puramente quártico com ômega harmônico -> 0",
		})
}

// 26. mech.cons.linear_momentum (baseline floor = 59 -> huge support!)
func consMomImpulseForce(cid string, kp int) generator.Problem {
	// Average force during rebound: F_avg = m*(v2 - v1)/dt with v1 > 0, v2 < 0 (rebound magnitude!)
	m := rInt(1, 20)
	v1 := rInt(5, 40)
	v2 := -rInt(3, 35)
	dtMs := rInt(5, 80) // dt in [0.005..0.080] s -> display in seconds with 3 decimals
	dt := float64(dtMs) / 1000.0
	fAvg := float64(m*(v2-v1)) / dt
	ansStr := fmtRound2(fAvg)
	q := fmt.Sprintf("Uma bola de massa $m = %d\\text{ kg}$ se aproxima de uma parede rígida a $v_1 = %d\\text{ m/s}$ ($+x$ em direção à parede) e ricocheteia a $v_2 = %d\\text{ m/s}$ após uma duração de contato $\\Delta t = %.3f\\text{ s}$. Encontre a força média $F_{\\text{avg},x}$ em newtons exercida pela parede sobre a bola. Arredonde para 2 casas decimais.", m, v1, v2, dt)
	ex := fmt.Sprintf("O impulso é $J_x = m(v_2 - v_1) = %d(%d - %d) = %d\\text{ N}\\cdot\\text{s}$. Dividindo por $\\Delta t = %.3f\\text{ s}$ obtém-se $F_{\\text{avg},x} = %s\\text{ N}$.", m, v2, v1, m*(v2-v1), dt, ansStr)
	return mkProblem(cid, kp, "cons_mom_avg_force", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v1": strconv.Itoa(v1), "v2": strconv.Itoa(v2), "dt": fmt.Sprintf("%.3f", dt)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+x em direção à parede, força negativa se afastando da parede",
			coordinates: "1D normal à parede (x)", modelValidity: "teorema do impulso-momento durante um contato breve dt",
			limitingCase: "v2 = 0 (parada total) reduz |F_avg| para m*v1/dt",
		})
}

func consMomRecoil(cid string, kp int) generator.Problem {
	// Isolated 1D recoil from initial moving or stationary state: (m1+m2)*v0 = m1*v1 + m2*v2 -> v2 = ((m1+m2)*v0 - m1*v1)/m2
	m1 := rInt(2, 30)
	m2 := rInt(5, 60)
	v0 := rInt(-10, 20)
	v1 := rInt(v0+5, v0+45)
	v2 := float64((m1+m2)*v0-m1*v1) / float64(m2)
	ansStr := fmtRound2(v2)
	q := fmt.Sprintf("Uma sonda de massa $m_1 = %d\\text{ kg}$ e seu propulsor de massa $m_2 = %d\\text{ kg}$ viajam juntos no espaço livre a $v_0 = %d\\text{ m/s}$. Uma mola interna os separa de modo que a sonda se move a $v_1 = %d\\text{ m/s}$. Encontre a velocidade final $v_2$ do propulsor em m/s. Arredonde para 2 casas decimais.", m1, m2, v0, v1)
	ex := fmt.Sprintf("Conservando o momento $(m_1 + m_2)v_0 = m_1 v_1 + m_2 v_2$ obtém-se $v_2 = ((%d + %d)(%d) - %d(%d))/%d = %s\\text{ m/s}$.", m1, m2, v0, m1, v1, m2, ansStr)
	return mkProblem(cid, kp, "cons_mom_recoil", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "v0": strconv.Itoa(v0), "v1": strconv.Itoa(v1)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para frente",
			coordinates: "eixo espacial inercial 1D (x)", modelValidity: "sistema isolado de dois corpos, impulso externo nulo",
			limitingCase: "v0 = 0 reduz para v2 = -(m1/m2)*v1",
		})
}

func consMomPulseRebound(cid string, kp int) generator.Problem {
	// Triangular force pulse peaking at Fmax over duration T acting on mass m starting at v0 -> v_f = v0 + (Fmax*T)/(2*m)
	m := rInt(2, 25)
	v0 := rInt(-10, 25)
	fMax := rInt(20, 240)
	T := rInt(1, 15)
	vf := float64(v0) + 0.5*float64(fMax*T)/float64(m)
	ansStr := fmtRound2(vf)
	q := fmt.Sprintf("Um carrinho de massa $m = %d\\text{ kg}$ se move a $v_0 = %d\\text{ m/s}$ em um trilho sem atrito quando um pulso de força triangular simétrico com pico em $F_{\\max} = %d\\text{ N}$ atua para frente durante uma duração total $T = %d\\text{ s}$. Encontre a velocidade final $v_f$ do carrinho em m/s. Arredonde para 2 casas decimais.", m, v0, fMax, T)
	ex := fmt.Sprintf("A área do pulso triangular é $J = \\frac{1}{2} F_{\\max} T = \\frac{1}{2}(%d)(%d) = %.2f\\text{ N}\\cdot\\text{s}$. Assim, $v_f = v_0 + J/m = %d + %.2f/%d = %s\\text{ m/s}$.", fMax, T, 0.5*float64(fMax*T), v0, 0.5*float64(fMax*T), m, ansStr)
	return mkProblem(cid, kp, "cons_mom_tri_pulse", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v0": strconv.Itoa(v0), "f_max": strconv.Itoa(fMax), "T": strconv.Itoa(T)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para frente",
			coordinates: "trilho 1D sem atrito (x)", modelValidity: "impulso é a integral de F(t) dt, massa constante",
			limitingCase: "F_max = 0 ou T = 0 deixa v_f = v0",
		})
}

// 27. mech.cons.elastic_collisions
func consElastRelVel(cid string, kp int) generator.Problem {
	// 1D elastic collision of two moving masses m1, m2 with v1i > v2i -> find v2f = (2*m1*v1i + (m2-m1)*v2i)/(m1+m2)
	m1 := rInt(2, 22)
	m2 := rInt(2, 22)
	v2i := rInt(-15, 10)
	v1i := rInt(v2i+4, v2i+30)
	v2f := float64(2*m1*v1i+(m2-m1)*v2i) / float64(m1+m2)
	ansStr := fmtRound2(v2f)
	q := fmt.Sprintf("Dois carrinhos em um trilho de ar sem atrito têm massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ com velocidades iniciais $v_{1i} = %d\\text{ m/s}$ e $v_{2i} = %d\\text{ m/s}$. Eles sofrem uma colisão elástica frontal 1D. Encontre a velocidade final $v_{2f}$ do carrinho 2 em m/s. Arredonde para 2 casas decimais.", m1, m2, v1i, v2i)
	ex := fmt.Sprintf("Usando a conservação do momento e $v_{2f} - v_{1f} = v_{1i} - v_{2i}$, $v_{2f} = (2 m_1 v_{1i} + (m_2 - m_1)v_{2i})/(m_1 + m_2) = %s\\text{ m/s}$.", ansStr)
	return mkProblem(cid, kp, "cons_elast_v2f", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "v1i": strconv.Itoa(v1i), "v2i": strconv.Itoa(v2i)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para a direita",
			coordinates: "trilho de ar 1D (x)", modelValidity: "colisão elástica 1D isolada (e = 1, v1i > v2i)",
			limitingCase: "m1 = m2 troca as velocidades, então v2f = v1i",
		})
}

func consElast1DFormula(cid string, kp int) generator.Problem {
	// 1D elastic collision hitting stationary target m2 (v2i = 0) -> find v1f = ((m1 - m2)/(m1 + m2))*v1i
	m1 := rInt(2, 30)
	m2 := rInt(2, 30)
	if m1 == m2 {
		m2 += 4
	}
	v1i := rInt(4, 36)
	v1f := float64(m1-m2) * float64(v1i) / float64(m1+m2)
	ansStr := fmtRound2(v1f)
	q := fmt.Sprintf("Uma esfera de aço de massa $m_1 = %d\\text{ kg}$ viajando a $v_{1i} = %d\\text{ m/s}$ atinge frontalmente uma esfera estacionária de massa $m_2 = %d\\text{ kg}$ em uma colisão perfeitamente elástica. Encontre a velocidade final $v_{1f}$ da primeira esfera em m/s (negativa se ela ricochetear). Arredonde para 2 casas decimais.", m1, v1i, m2)
	ex := fmt.Sprintf("Com $v_{2i} = 0$, $v_{1f} = \\frac{m_1 - m_2}{m_1 + m_2} v_{1i} = \\frac{%d - %d}{%d + %d}(%d) = %s\\text{ m/s}$.", m1, m2, m1, m2, v1i, ansStr)
	return mkProblem(cid, kp, "cons_elast_v1f_rest", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "v1i": strconv.Itoa(v1i)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x ao longo do movimento incidente",
			coordinates: "linha de colisão 1D (x)", modelValidity: "impacto elástico 1D isolado, alvo em repouso",
			limitingCase: "m1 = m2 dá v1f = 0; m2 >> m1 dá v1f -> -v1i",
		})
}

func consElast2DGlancing(cid string, kp int) generator.Problem {
	// Equal-mass 2D glancing elastic collision with stationary target: v1i^2 = v1f^2 + v2f^2 -> v2f = sqrt(v1i^2 - v1f^2)
	v1i := rInt(10, 60)
	v1f := rInt(3, v1i-2)
	m := rInt(1, 15) // identical mass cancels out
	v2f := math.Sqrt(float64(v1i*v1i - v1f*v1f))
	ansStr := fmtRound2(v2f)
	q := fmt.Sprintf("Uma bola de bilhar de massa $m = %d\\text{ kg}$ movendo-se a $v_{1i} = %d\\text{ m/s}$ faz uma colisão elástica 2D de raspão com uma bola estacionária idêntica. Após o impacto, a bola que chega se afasta com velocidade $v_{1f} = %d\\text{ m/s}$. Encontre a velocidade de saída $v_{2f}$ da bola alvo em m/s. Arredonde para 2 casas decimais.", m, v1i, v1f)
	ex := fmt.Sprintf("Para massas iguais em uma colisão elástica com um alvo estacionário, a conservação da energia cinética fornece $v_{1i}^2 = v_{1f}^2 + v_{2f}^2$, então $v_{2f} = \\sqrt{%d^2 - %d^2} = %s\\text{ m/s}$.", v1i, v1f, ansStr)
	return mkProblem(cid, kp, "cons_elast_2d_equal", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v1i": strconv.Itoa(v1i), "v1f": strconv.Itoa(v1f)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade de saída não negativa",
			coordinates: "plano de colisão 2D (x, y)", modelValidity: "massas iguais, sem rotação, impacto elástico 2D (abertura de 90 graus)",
			limitingCase: "v1f = 0 (frontal) recupera v2f = v1i",
		})
}

// 28. mech.cons.inelastic_collisions (baseline floor = 56)
func consInelastStickLoss(cid string, kp int) generator.Problem {
	// Perfectly inelastic collision (e=0): kinetic energy lost Delta K = 1/2 * (m1*m2/(m1+m2)) * (v1i - v2i)^2
	m1 := rInt(2, 24)
	m2 := rInt(2, 24)
	v1i := rInt(4, 30)
	v2i := rInt(-20, v1i-3)
	mu := float64(m1*m2) / float64(m1+m2)
	dK := 0.5 * mu * float64((v1i-v2i)*(v1i-v2i))
	ansStr := fmtRound2(dK)
	q := fmt.Sprintf("Dois vagões de carga de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ movem-se ao longo de um trilho reto a $v_{1i} = %d\\text{ m/s}$ e $v_{2i} = %d\\text{ m/s}$, então se acoplam em uma colisão perfeitamente inelástica. Encontre a energia cinética dissipada $\\Delta K_{\\text{loss}}$ em joules. Arredonde para 2 casas decimais.", m1, m2, v1i, v2i)
	ex := fmt.Sprintf("A massa reduzida é $\\mu = m_1 m_2/(m_1 + m_2) = %.4f\\text{ kg}$. A perda perfeitamente inelástica é $\\Delta K_{\\text{loss}} = \\frac{1}{2}\\mu(v_{1i} - v_{2i})^2 = \\frac{1}{2}(%.4f)(%d - (%d))^2 = %s\\text{ J}$.", mu, mu, v1i, v2i, ansStr)
	return mkProblem(cid, kp, "cons_inelast_loss", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "v1i": strconv.Itoa(v1i), "v2i": strconv.Itoa(v2i)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "energia cinética dissipada positiva K_i - K_f",
			coordinates: "eixo do trilho 1D (x)", modelValidity: "impacto perfeitamente inelástico isolado (e = 0)",
			limitingCase: "v1i = v2i dá perda zero",
		})
}

func consInelastRestitution(cid string, kp int) generator.Problem {
	// Partially inelastic with restitution e: v2f = (m1*(1+e)*v1i + (m2 - e*m1)*v2i) / (m1 + m2)
	m1 := rInt(2, 22)
	m2 := rInt(2, 22)
	v1i := rInt(5, 32)
	v2i := rInt(-12, v1i-3)
	ePct := rInt(15, 85)
	e := float64(ePct) / 100.0
	v2f := (float64(m1)*(1.0+e)*float64(v1i) + (float64(m2)-e*float64(m1))*float64(v2i)) / float64(m1+m2)
	ansStr := fmtRound2(v2f)
	q := fmt.Sprintf("O carrinho 1 ($m_1 = %d\\text{ kg}$, $v_{1i} = %d\\text{ m/s}$) colide frontalmente com o carrinho 2 ($m_2 = %d\\text{ kg}$, $v_{2i} = %d\\text{ m/s}$) com coeficiente de restituição $e = %.2f$. Encontre a velocidade final $v_{2f}$ do carrinho 2 em m/s. Arredonde para 2 casas decimais.", m1, v1i, m2, v2i, e)
	ex := fmt.Sprintf("Resolver a conservação do momento com $v_{2f} - v_{1f} = e(v_{1i} - v_{2i})$ fornece $v_{2f} = (m_1(1 + e)v_{1i} + (m_2 - e m_1)v_{2i})/(m_1 + m_2) = %s\\text{ m/s}$.", ansStr)
	return mkProblem(cid, kp, "cons_inelast_rest_v2f", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "v1i": strconv.Itoa(v1i), "m2": strconv.Itoa(m2), "v2i": strconv.Itoa(v2i), "e": fmt.Sprintf("%.2f", e)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para a direita",
			coordinates: "linha de colisão 1D (x)", modelValidity: "impacto 1D isolado com 0 <= e <= 1",
			limitingCase: "e = 0 dá V_cm; e = 1 recupera v2f elástico",
		})
}

func consInelastBallistic(cid string, kp int) generator.Problem {
	// Ballistic pendulum: bullet m at v0 embeds in stationary block M -> max rise height h = (m*v0/(m+M))^2 / (2*g)
	m := rInt(1, 10)
	M := rInt(15, 120)
	v0 := rInt(40, 260)
	g := 10.0
	vf := float64(m*v0) / float64(m+M)
	h := vf * vf / (2.0 * g)
	ansStr := fmtRound2(h)
	q := fmt.Sprintf("Em um pêndulo balístico, um projétil de massa $m = %d\\text{ kg}$ movendo-se horizontalmente a $v_0 = %d\\text{ m/s}$ se aloja em um bloco suspenso de massa $M = %d\\text{ kg}$ inicialmente em repouso ($g = 10\\text{ m/s}^2$). Encontre a altura vertical máxima $h$ em metros até a qual o bloco combinado oscila. Arredonde para 2 casas decimais.", m, v0, M)
	ex := fmt.Sprintf("A conservação do momento durante o impacto fornece $v_f = m v_0/(m + M) = %.4f\\text{ m/s}$. A conservação da energia durante a oscilação fornece $h = v_f^2/(2g) = %s\\text{ m}$.", vf, ansStr)
	return mkProblem(cid, kp, "cons_inelast_ballistic", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v0": strconv.Itoa(v0), "M": strconv.Itoa(M), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+y para cima a partir da posição de repouso",
			coordinates: "impacto horizontal seguido de arco de pêndulo", modelValidity: "captura isolada breve seguida de oscilação sem atrito",
			limitingCase: "M >> m leva v_f -> 0 e h -> 0",
		})
}

// 29. mech.cons.cm_frame_collisions (baseline floor = 55)
func consCMTransform(cid string, kp int) generator.Problem {
	// Transform particle 1 velocity into CM frame: v1' = m2*(v1 - v2)/(m1 + m2)
	m1 := rInt(2, 28)
	m2 := rInt(2, 28)
	v1 := rInt(-15, 35)
	v2 := rInt(-20, 30)
	if v1 == v2 {
		v1 += 5
	}
	v1p := float64(m2*(v1-v2)) / float64(m1+m2)
	ansStr := fmtRound2(v1p)
	q := fmt.Sprintf("A partícula 1 ($m_1 = %d\\text{ kg}$, $v_1 = %d\\text{ m/s}$) e a partícula 2 ($m_2 = %d\\text{ kg}$, $v_2 = %d\\text{ m/s}$) movem-se ao longo do eixo x no referencial do laboratório. Encontre a velocidade $v_1'$ da partícula 1 no referencial do centro de massa em m/s. Arredonde para 2 casas decimais.", m1, v1, m2, v2)
	ex := fmt.Sprintf("A velocidade do centro de massa é $V_{\\text{cm}} = (m_1 v_1 + m_2 v_2)/(m_1 + m_2) = %.4f\\text{ m/s}$, então $v_1' = v_1 - V_{\\text{cm}} = m_2(v_1 - v_2)/(m_1 + m_2) = %s\\text{ m/s}$.", float64(m1*v1+m2*v2)/float64(m1+m2), ansStr)
	return mkProblem(cid, kp, "cons_cm_v1prime", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "v1": strconv.Itoa(v1), "m2": strconv.Itoa(m2), "v2": strconv.Itoa(v2)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para a direita",
			coordinates: "Referenciais de laboratório e de centro de massa em 1D", modelValidity: "Transformação inercial galileana (v << c)",
			limitingCase: "m2 >> m1 resulta em V_cm -> v2 e v1' -> v1 - v2",
		})
}

func consCMReflectScale(cid string, kp int) generator.Problem {
	// Final lab velocity via CM reflection & scaling: v1f = V_cm - e*(v1i - V_cm) = ((m1 - e*m2)*v1i + m2*(1+e)*v2i)/(m1+m2)
	m1 := rInt(2, 24)
	m2 := rInt(2, 24)
	v1i := rInt(4, 30)
	v2i := rInt(-18, v1i-3)
	ePct := rInt(20, 100)
	e := float64(ePct) / 100.0
	vcm := float64(m1*v1i+m2*v2i) / float64(m1+m2)
	v1f := vcm - e*(float64(v1i)-vcm)
	ansStr := fmtRound2(v1f)
	q := fmt.Sprintf("Dois discos ($m_1 = %d\\text{ kg}$ a $v_{1i} = %d\\text{ m/s}$ e $m_2 = %d\\text{ kg}$ a $v_{2i} = %d\\text{ m/s}$) colidem em 1D com escala de velocidade no CM $v_{1f}' = -e v_{1i}'$ onde $e = %.2f$. Transforme de volta para o referencial de laboratório para encontrar $v_{1f}$ em m/s. Arredonde para 2 casas decimais.", m1, v1i, m2, v2i, e)
	ex := fmt.Sprintf("Aqui $V_{\\text{cm}} = %.4f\\text{ m/s}$ e $v_{1i}' = v_{1i} - V_{\\text{cm}} = %.4f\\text{ m/s}$. A escala fornece $v_{1f}' = -%.2f v_{1i}'$ e $v_{1f} = V_{\\text{cm}} + v_{1f}' = %s\\text{ m/s}$.", vcm, float64(v1i)-vcm, e, ansStr)
	return mkProblem(cid, kp, "cons_cm_v1f_scale", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "v1i": strconv.Itoa(v1i), "m2": strconv.Itoa(m2), "v2i": strconv.Itoa(v2i), "e": fmt.Sprintf("%.2f", e)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para a direita",
			coordinates: "Referenciais de laboratório e CM em 1D", modelValidity: "colisão isolada em 1D, V_cm constante",
			limitingCase: "e = 1 resulta em elástica 2*V_cm - v1i; e = 0 resulta em V_cm",
		})
}

func consCMAvailableKE(cid string, kp int) generator.Problem {
	// Locked CM kinetic energy K_cm = 1/2 * (m1 + m2) * V_cm^2 (minimum final kinetic energy possible!)
	m1 := rInt(2, 22)
	m2 := rInt(2, 22)
	v1 := rInt(-15, 32)
	v2 := rInt(-15, 32)
	if m1*v1+m2*v2 == 0 {
		v1 += 5
	}
	pTot := float64(m1*v1 + m2*v2)
	kcm := 0.5 * pTot * pTot / float64(m1+m2)
	ansStr := fmtRound2(kcm)
	q := fmt.Sprintf("Dois corpos de massas $m_1 = %d\\text{ kg}$ ($v_1 = %d\\text{ m/s}$) e $m_2 = %d\\text{ kg}$ ($v_2 = %d\\text{ m/s}$) colidem isoladamente ao longo de uma linha. Encontre a energia cinética do centro de massa travada $K_{\\text{cm}}$ em joules que não pode ser dissipada pelas forças internas da colisão. Arredonde para 2 casas decimais.", m1, v1, m2, v2)
	ex := fmt.Sprintf("O momento total é $P = %d(%d) + %d(%d) = %d\\text{ kg}\\cdot\\text{m/s}$, então $K_{\\text{cm}} = P^2/(2(m_1 + m_2)) = %d^2/(2(%d)) = %s\\text{ J}$.", m1, v1, m2, v2, m1*v1+m2*v2, m1*v1+m2*v2, m1+m2, ansStr)
	return mkProblem(cid, kp, "cons_cm_kcm", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "v1": strconv.Itoa(v1), "m2": strconv.Itoa(m2), "v2": strconv.Itoa(v2)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "energia cinética translacional não negativa",
			coordinates: "referencial inercial de laboratório em 1D", modelValidity: "colisão isolada de dois corpos, P conservado",
			limitingCase: "momento total nulo P = 0 resulta em K_cm = 0 (toda a energia disponível)",
		})
}

// 30. mech.cons.rocket_equation
func consRocketThrust(cid string, kp int) generator.Problem {
	// Vertical liftoff acceleration a0 = (u_ex * R / m0) - g
	m0 := rInt(200, 1800)
	uEx := rInt(15, 45) * 100 // 1500..4500 m/s
	minR := int(math.Ceil(float64(m0*10)/float64(uEx))) + 2
	R := rInt(minR, minR+25)
	g := 10.0
	a0 := float64(uEx*R)/float64(m0) - g
	ansStr := fmtRound2(a0)
	q := fmt.Sprintf("Um veículo de lançamento de massa inicial $m_0 = %d\\text{ kg}$ dispara verticalmente de uma plataforma ($g = 10\\text{ m/s}^2$) com velocidade de exaustão $u_{\\text{ex}} = %d\\text{ m/s}$ e taxa de queima constante $R = %d\\text{ kg/s}$. Encontre sua aceleração inicial para cima em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m0, uEx, R)
	ex := fmt.Sprintf("O empuxo é $F_{\\text{thrust}} = u_{\\text{ex}} R = %d\\text{ N}$. Subtraindo o peso $m_0 g = %d\\text{ N}$ e dividindo por $m_0$ obtém-se $a_0 = %s\\text{ m/s}^2$.", uEx*R, m0*10, ansStr)
	return mkProblem(cid, kp, "cons_rocket_a0", q, ansStr, ex,
		map[string]string{"m0": strconv.Itoa(m0), "u_ex": strconv.Itoa(uEx), "R": strconv.Itoa(R), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+y para cima",
			coordinates: "eixo de lançamento vertical em 1D (y)", modelValidity: "u_ex*R > m0*g, gravidade uniforme, arrasto do ar nulo",
			limitingCase: "u_ex*R = m0*g resulta em pairar a0 = 0",
		})
}

func consRocketDeltaV(cid string, kp int) generator.Problem {
	// Tsiolkovsky delta-v = u_ex * ln(m0 / mf)
	uEx := rInt(12, 48) * 100
	mf := rInt(100, 600)
	m0 := rInt(mf+150, mf+2000)
	dv := float64(uEx) * math.Log(float64(m0)/float64(mf))
	ansStr := fmtRound2(dv)
	q := fmt.Sprintf("Uma espaçonave em espaço profundo de massa úmida inicial $m_0 = %d\\text{ kg}$ queima propelente em espaço sem gravidade a velocidade de exaustão $u_{\\text{ex}} = %d\\text{ m/s}$ até sua massa seca final ser $m_f = %d\\text{ kg}$. Encontre seu ganho total de velocidade $\\Delta v$ em m/s. Arredonde para 2 casas decimais.", m0, uEx, mf)
	ex := fmt.Sprintf("Pela equação do foguete de Tsiolkovsky, $\\Delta v = u_{\\text{ex}}\\ln(m_0/m_f) = %d\\ln(%d/%d) = %s\\text{ m/s}$.", uEx, m0, mf, ansStr)
	return mkProblem(cid, kp, "cons_rocket_dv", q, ansStr, ex,
		map[string]string{"m0": strconv.Itoa(m0), "u_ex": strconv.Itoa(uEx), "mf": strconv.Itoa(mf)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "ganho de velocidade para frente positivo",
			coordinates: "trajetória inercial em 1D", modelValidity: "vácuo sem gravidade, velocidade de exaustão constante, u_ex << c",
			limitingCase: "m0 = mf resulta em Delta v = 0",
		})
}

func consRocketGravConveyor(cid string, kp int) generator.Problem {
	// Vertical burn with gravity loss: dv = u_ex*ln(m0/mf) - g*t_b where t_b = (m0 - mf)/R
	uEx := rInt(20, 45) * 100
	mf := rInt(150, 500)
	fuel := rInt(200, 1200)
	m0 := mf + fuel
	R := rInt(15, 60)
	g := 10.0
	tb := float64(fuel) / float64(R)
	dv := float64(uEx)*math.Log(float64(m0)/float64(mf)) - g*tb
	if dv < 50 {
		uEx += 2000
		dv = float64(uEx)*math.Log(float64(m0)/float64(mf)) - g*tb
	}
	ansStr := fmtRound2(dv)
	q := fmt.Sprintf("Um foguete de sondagem de massa inicial $m_0 = %d\\text{ kg}$ e massa seca $m_f = %d\\text{ kg}$ queima diretamente para cima em gravidade uniforme $g = 10\\text{ m/s}^2$ (despreze o arrasto) com velocidade de exaustão $u_{\\text{ex}} = %d\\text{ m/s}$ e taxa de queima constante $R = %d\\text{ kg/s}$. Encontre seu ganho líquido de velocidade para cima $\\Delta v$ em m/s no fim da queima. Arredonde para 2 casas decimais.", m0, mf, uEx, R)
	ex := fmt.Sprintf("A duração da queima é $t_b = (%d - %d)/%d = %.2f\\text{ s}$. Incluindo a perda por gravidade obtém-se $\\Delta v = %d\\ln(%d/%d) - 10(%.2f) = %s\\text{ m/s}$.", m0, mf, R, tb, uEx, m0, mf, tb, ansStr)
	return mkProblem(cid, kp, "cons_rocket_grav_dv", q, ansStr, ex,
		map[string]string{"m0": strconv.Itoa(m0), "mf": strconv.Itoa(mf), "u_ex": strconv.Itoa(uEx), "R": strconv.Itoa(R), "g": "10"},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+y para cima",
			coordinates: "eixo de lançamento vertical em 1D (y)", modelValidity: "g uniforme, arrasto nulo, taxa de queima constante e contínua",
			limitingCase: "g -> 0 recupera o Delta v de Tsiolkovsky no espaço livre",
		})
}
