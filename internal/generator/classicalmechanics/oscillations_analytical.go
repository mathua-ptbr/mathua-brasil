package classicalmechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. mech.osc.simple_harmonic
func oscSHMKinematics(cid string, kp int) generator.Problem {
	// Amplitude A = sqrt(x0^2 + (v0/omega)^2) where omega = sqrt(k/m) -> A = sqrt(x0^2 + m*v0^2/k)
	m := rInt(1, 16)
	k := rInt(16, 200)
	x0 := rInt(1, 12)
	v0 := rInt(1, 18)
	A := math.Sqrt(float64(x0*x0) + float64(m*v0*v0)/float64(k))
	ansStr := fmtRound2(A)
	q := fmt.Sprintf("Uma massa $m = %d\\text{ kg}$ sobre uma mesa sem atrito está presa a uma mola de rigidez $k = %d\\text{ N/m}$. Em $t = 0$ ela está em $x_0 = %d\\text{ m}$ com velocidade $v_0 = %d\\text{ m/s}$. Encontre sua amplitude de oscilação $A$ em metros. Arredonde para 2 casas decimais.", m, k, x0, v0)
	ex := fmt.Sprintf("Com $\\omega^2 = k/m = %d/%d$, a conservação de energia dá $A = \\sqrt{x_0^2 + (m/k)v_0^2} = \\sqrt{%d^2 + (%d/%d)(%d)^2} = %s\\text{ m}$.", k, m, x0, m, k, v0, ansStr)
	return mkProblem(cid, kp, "osc_shm_amp", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "x0": strconv.Itoa(x0), "v0": strconv.Itoa(v0)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "amplitude de oscilação positiva",
			coordinates: "deslocamento 1D x a partir do equilíbrio da mola", modelValidity: "mola linear de Hooke sem amortecimento",
			limitingCase: "v0 = 0 dá A = |x0|",
		})
}

func oscSHMEnergy(cid string, kp int) generator.Problem {
	// Speed at displacement x: v = sqrt((k/m)*(A^2 - x^2))
	m := rInt(1, 15)
	k := rInt(10, 180)
	A := rInt(4, 24)
	x := rInt(1, A-1)
	v := math.Sqrt((float64(k) / float64(m)) * float64(A*A-x*x))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Um oscilador harmônico simples de massa $m = %d\\text{ kg}$ e rigidez $k = %d\\text{ N/m}$ oscila com amplitude $A = %d\\text{ m}$. Encontre sua velocidade em m/s quando seu deslocamento em relação ao equilíbrio é $x = %d\\text{ m}$. Arredonde para 2 casas decimais.", m, k, A, x)
	ex := fmt.Sprintf("De $\\frac{1}{2}m v^2 + \\frac{1}{2}k x^2 = \\frac{1}{2}k A^2$, $v = \\sqrt{(%d/%d)(%d^2 - %d^2)} = %s\\text{ m/s}$.", k, m, A, x, ansStr)
	return mkProblem(cid, kp, "osc_shm_speed_x", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "A": strconv.Itoa(A), "x": strconv.Itoa(x)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "magnitude não negativa da velocidade",
			coordinates: "deslocamento 1D x em [-A, A]", modelValidity: "MHS linear sem amortecimento, |x| <= A",
			limitingCase: "x = A dá v = 0; x = 0 dá v_max = A*sqrt(k/m)",
		})
}

func oscSHMPendulum(cid string, kp int) generator.Problem {
	// Physical pendulum angular frequency omega = sqrt(m*g*d / I)
	m := rInt(2, 25)
	d := rInt(1, 10)
	I := rInt(2, 80)
	g := 10.0
	omega := math.Sqrt(float64(m*d) * g / float64(I))
	ansStr := fmtRound2(omega)
	q := fmt.Sprintf("Um pêndulo físico rígido de massa $m = %d\\text{ kg}$ tem momento de inércia $I = %d\\text{ kg}\\cdot\\text{m}^2$ em relação a um pivô horizontal sem atrito localizado a $d = %d\\text{ m}$ de seu centro de massa ($g = 10\\text{ m/s}^2$). Encontre sua frequência angular de pequenas oscilações $\\omega$ em rad/s. Arredonde para 2 casas decimais.", m, I, d)
	ex := fmt.Sprintf("Para pequenos ângulos ($\\sin\\theta \\approx \\theta$), $\\omega = \\sqrt{m g d / I} = \\sqrt{(%d)(10)(%d)/%d} = %s\\text{ rad/s}$.", m, d, I, ansStr)
	return mkProblem(cid, kp, "osc_shm_phys_pend", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "I": strconv.Itoa(I), "d": strconv.Itoa(d), "g": "10"},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência angular positiva de pequenas oscilações",
			coordinates: "ângulo do pêndulo theta em relação ao pivô", modelValidity: "pequenos ângulos |theta| << 1 rad, pivô sem atrito",
			limitingCase: "massa pontual I = m*d^2 recupera pêndulo simples sqrt(g/d)",
		})
}

// 42. mech.osc.damped_oscillator
func oscDampCritical(cid string, kp int) generator.Problem {
	// Critical damping coefficient b_c = 2 * sqrt(k * m)
	m := rInt(1, 35)
	k := rInt(4, 240)
	bc := 2.0 * math.Sqrt(float64(k*m))
	ansStr := fmtRound2(bc)
	q := fmt.Sprintf("Um amortecedor sustenta uma massa $m = %d\\text{ kg}$ em uma mola de rigidez $k = %d\\text{ N/m}$ com força de amortecimento viscoso $F_d = -b\\dot{x}$. Encontre o coeficiente de amortecimento crítico $b_c$ em kg/s que produz o retorno ao equilíbrio mais rápido sem oscilação. Arredonde para 2 casas decimais.", m, k)
	ex := fmt.Sprintf("O amortecimento crítico ocorre quando $\\gamma = \\omega_0$, ou seja, $b_c = 2\\sqrt{k m} = 2\\sqrt{(%d)(%d)} = %s\\text{ kg/s}$.", k, m, ansStr)
	return mkProblem(cid, kp, "osc_damp_bc", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k)},
		physicsMeta{
			unit: "kg/s", dimension: "M*T^-1", signConvention: "coeficiente de amortecimento viscoso positivo",
			coordinates: "deslocamento 1D x", modelValidity: "amortecimento viscoso linear, mola harmônica",
			limitingCase: "b < b_c subamortecido; b > b_c superamortecido",
		})
}

func oscDampFreqDecay(cid string, kp int) generator.Problem {
	// Underdamped frequency omega_d = sqrt(k/m - (b/(2m))^2) ensuring strictly underdamped b < 2*sqrt(k*m)
	m := rInt(1, 14)
	k := rInt(20, 220)
	bc := 2.0 * math.Sqrt(float64(k*m))
	maxB := int(math.Floor(bc*0.85)) - 1
	if maxB < 2 {
		maxB = 2
	}
	b := rInt(1, maxB)
	w0Sq := float64(k) / float64(m)
	gam := float64(b) / (2.0 * float64(m))
	wd := math.Sqrt(w0Sq - gam*gam)
	ansStr := fmtRound2(wd)
	q := fmt.Sprintf("Um oscilador subamortecido tem massa $m = %d\\text{ kg}$, rigidez da mola $k = %d\\text{ N/m}$ e coeficiente de amortecimento linear $b = %d\\text{ kg/s}$. Encontre sua frequência angular de oscilação amortecida $\\omega_d$ em rad/s. Arredonde para 2 casas decimais.", m, k, b)
	ex := fmt.Sprintf("Com $\\omega_0^2 = k/m = %.4f$ e $\\gamma = b/(2m) = %.4f\\text{ s}^{-1}$, $\\omega_d = \\sqrt{\\omega_0^2 - \\gamma^2} = %s\\text{ rad/s}$.", w0Sq, gam, ansStr)
	return mkProblem(cid, kp, "osc_damp_wd", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência angular amortecida positiva",
			coordinates: "deslocamento 1D x", modelValidity: "oscilador linear subamortecido (b < 2*sqrt(k*m))",
			limitingCase: "b -> 0 recupera omega_0 não amortecido = sqrt(k/m)",
		})
}

func oscDampQuality(cid string, kp int) generator.Problem {
	// Quality factor Q = sqrt(k * m) / b
	m := rInt(1, 30)
	k := rInt(15, 250)
	b := rInt(1, 20)
	Q := math.Sqrt(float64(k*m)) / float64(b)
	ansStr := fmtRound2(Q)
	q := fmt.Sprintf("Um ressonador mecânico tem massa $m = %d\\text{ kg}$, rigidez $k = %d\\text{ N/m}$ e amortecimento linear $b = %d\\text{ kg/s}$. Encontre seu fator de qualidade adimensional $Q = \\omega_0/(2\\gamma) = \\sqrt{k m}/b$. Arredonde para 2 casas decimais.", m, k, b)
	ex := fmt.Sprintf("Substituindo em $Q = \\sqrt{k m}/b$ obtém-se $Q = \\sqrt{(%d)(%d)}/%d = %s$.", k, m, b, ansStr)
	return mkProblem(cid, kp, "osc_damp_q", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "fator de qualidade positivo",
			coordinates: "oscilador harmônico amortecido 1D", modelValidity: "mola linear e amortecedor viscoso",
			limitingCase: "b -> 0 dá Q -> infinito (não amortecido)",
		})
}

// 43. mech.osc.driven_resonance
func oscDrivAmpRes(cid string, kp int) generator.Problem {
	// Steady-state amplitude A(w) = (F0/m) / sqrt((k/m - w^2)^2 + (b*w/m)^2) = F0 / sqrt((k - m*w^2)^2 + (b*w)^2)
	m := rInt(1, 10)
	k := rInt(20, 150)
	b := rInt(2, 16)
	F0 := rInt(15, 160)
	w := rInt(1, 14)
	den := math.Hypot(float64(k-m*w*w), float64(b*w))
	A := float64(F0) / den
	ansStr := fmtRound2(A)
	q := fmt.Sprintf("Um oscilador amortecido ($m = %d\\text{ kg}$, $k = %d\\text{ N/m}$, $b = %d\\text{ kg/s}$) é forçado por $F(t) = %d\\cos(%d t)$ (força em newtons, $t$ em segundos). Encontre sua amplitude de oscilação em regime estacionário $A$ em metros. Arredonde para 2 casas decimais.", m, k, b, F0, w)
	ex := fmt.Sprintf("A amplitude em regime estacionário é $A = F_0 / \\sqrt{(k - m\\omega^2)^2 + (b\\omega)^2} = %d / \\sqrt{(%d - %d(%d)^2)^2 + (%d(%d))^2} = %s\\text{ m}$.", F0, k, m, w, b, w, ansStr)
	return mkProblem(cid, kp, "osc_driv_amp", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b), "F0": strconv.Itoa(F0), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "amplitude positiva em regime estacionário",
			coordinates: "oscilação forçada 1D x(t)", modelValidity: "regime estacionário após os transientes decaírem (t >> 2m/b)",
			limitingCase: "w -> 0 recupera a deformação estática F0/k",
		})
}

func oscDrivPeakFreq(cid string, kp int) generator.Problem {
	// Displacement resonance frequency omega_res = sqrt(omega_0^2 - 2*gamma^2) with omega_0 > sqrt(2)*gamma
	m := rInt(1, 12)
	k := rInt(30, 240)
	// Ensure 2*(b/(2m))^2 < k/m => b^2 < 2*k*m
	maxB := int(math.Floor(math.Sqrt(1.6 * float64(k*m))))
	if maxB < 2 {
		maxB = 2
	}
	b := rInt(1, maxB)
	w0Sq := float64(k) / float64(m)
	gam := float64(b) / (2.0 * float64(m))
	wRes := math.Sqrt(w0Sq - 2.0*gam*gam)
	ansStr := fmtRound2(wRes)
	q := fmt.Sprintf("Um oscilador forçado harmonicamente tem massa $m = %d\\text{ kg}$, rigidez $k = %d\\text{ N/m}$ e amortecimento linear $b = %d\\text{ kg/s}$. Encontre a frequência angular de excitação $\\omega_{\\text{res}}$ em rad/s que maximiza sua amplitude de deslocamento em regime estacionário. Arredonde para 2 casas decimais.", m, k, b)
	ex := fmt.Sprintf("Com $\\omega_0^2 = k/m = %.4f$ e $\\gamma = b/(2m) = %.4f\\text{ s}^{-1}$, a amplitude atinge o pico em $\\omega_{\\text{res}} = \\sqrt{\\omega_0^2 - 2\\gamma^2} = %s\\text{ rad/s}$.", w0Sq, gam, ansStr)
	return mkProblem(cid, kp, "osc_driv_wres", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência de ressonância positiva",
			coordinates: "resposta em frequência A(omega)", modelValidity: "regime levemente amortecido (omega_0 > sqrt(2)*gamma)",
			limitingCase: "b -> 0 leva omega_res -> omega_0",
		})
}

func oscDrivPowerBand(cid string, kp int) generator.Problem {
	// Peak average absorbed power at resonance omega = omega_0: <P>_max = F0^2 / (2*b)
	F0 := rInt(10, 120)
	b := rInt(1, 25)
	m := rInt(1, 15) // cancels out of peak power!
	k := rInt(20, 160)
	pMax := float64(F0*F0) / (2.0 * float64(b))
	ansStr := fmtRound2(pMax)
	q := fmt.Sprintf("Um oscilador amortecido forçado ($m = %d\\text{ kg}$, $k = %d\\text{ N/m}$, $b = %d\\text{ kg/s}$) é excitado em sua frequência natural $\\omega = \\omega_0$ com amplitude de força $F_0 = %d\\text{ N}$. Encontre a potência média absorvida no tempo $\\langle P \\rangle_{\\max}$ em watts. Arredonde para 2 casas decimais.", m, k, b, F0)
	ex := fmt.Sprintf("Em $\\omega = \\omega_0$, os termos reativos se cancelam e a potência média de pico é $\\langle P \\rangle_{\\max} = F_0^2/(2b) = %d^2/(2(%d)) = %s\\text{ W}$ (independente de $m$ e $k$).", F0, b, ansStr)
	return mkProblem(cid, kp, "osc_driv_pmax", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b), "F0": strconv.Itoa(F0)},
		physicsMeta{
			unit: "W", dimension: "M*L^2*T^-3", signConvention: "potência média positiva absorvida e dissipada",
			coordinates: "ressonância de potência em regime estacionário em omega = omega_0", modelValidity: "amortecimento viscoso linear b > 0, regime estacionário",
			limitingCase: "F0 = 0 dá <P> = 0; b menor torna o pico de potência mais agudo e mais alto",
		})
}

// 44. mech.osc.coupled_normal_modes
func oscCoupTwoMass(cid string, kp int) generator.Problem {
	// Antisymmetric normal mode frequency omega_2 = sqrt((k + 2*kc)/m)
	m := rInt(1, 18)
	k := rInt(6, 120)
	kc := rInt(4, 100)
	w2 := math.Sqrt(float64(k+2*kc) / float64(m))
	ansStr := fmtRound2(w2)
	q := fmt.Sprintf("Duas massas idênticas $m = %d\\text{ kg}$ estão conectadas a paredes fixas por molas externas $k = %d\\text{ N/m}$ e unidas entre si por uma mola central $k_c = %d\\text{ N/m}$. Encontre a frequência angular do modo normal mais alto (antissimétrico) $\\omega_2$ em rad/s. Arredonde para 2 casas decimais.", m, k, kc)
	ex := fmt.Sprintf("No modo antissimétrico ($x_1 = -x_2$), a mola central se distende por $2 x_1$, dando $\\omega_2 = \\sqrt{(k + 2 k_c)/m} = \\sqrt{(%d + 2(%d))/%d} = %s\\text{ rad/s}$.", k, kc, m, ansStr)
	return mkProblem(cid, kp, "osc_coup_w2", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "kc": strconv.Itoa(kc)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência angular positiva do modo normal",
			coordinates: "modo normal x1 = -x2", modelValidity: "massas idênticas, molas lineares sem massa, pequenas oscilações",
			limitingCase: "kc -> 0 funde ômega_2 -> ômega_1 = sqrt(k/m)",
		})
}

func oscCoupBeats(cid string, kp int) generator.Problem {
	// Energy-transfer beat time t_transfer = pi / (omega_2 - omega_1) where omega_1 = sqrt(k/m), omega_2 = sqrt((k+2*kc)/m)
	m := rInt(1, 14)
	k := rInt(8, 120)
	kc := rInt(2, 60)
	w1 := math.Sqrt(float64(k) / float64(m))
	w2 := math.Sqrt(float64(k+2*kc) / float64(m))
	tTrans := math.Pi / (w2 - w1)
	ansStr := fmtRound2(tTrans)
	q := fmt.Sprintf("Dois carrinhos idênticos ($m = %d\\text{ kg}$) presos às paredes por molas $k = %d\\text{ N/m}$ e acoplados por uma mola central $k_c = %d\\text{ N/m}$ partem com o carrinho 1 deslocado e o carrinho 2 em repouso. Encontre o tempo $t_{\\text{transfer}} = \\pi/(\\omega_2 - \\omega_1)$ em segundos para que a energia se transfira completamente ao carrinho 2. Arredonde para 2 casas decimais.", m, k, kc)
	ex := fmt.Sprintf("As frequências normais são $\\omega_1 = \\sqrt{%d/%d} = %.4f\\text{ rad/s}$ e $\\omega_2 = \\sqrt{(%d + 2(%d))/%d} = %.4f\\text{ rad/s}$. Assim, $t_{\\text{transfer}} = \\pi/(\\omega_2 - \\omega_1) = %s\\text{ s}$.", k, m, w1, k, kc, m, w2, ansStr)
	return mkProblem(cid, kp, "osc_coup_beat_t", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "kc": strconv.Itoa(kc)},
		physicsMeta{
			unit: "s", dimension: "T", signConvention: "duração positiva da primeira transferência",
			coordinates: "coordenadas normais q1 = (x1+x2)/sqrt(2), q2 = (x1-x2)/sqrt(2)", modelValidity: "osciladores acoplados lineares simétricos sem amortecimento",
			limitingCase: "kc -> 0 faz t_transfer -> infinito (sem acoplamento)",
		})
}

func oscCoupDiatomic(cid string, kp int) generator.Problem {
	// Free two-mass diatomic stretch frequency omega = sqrt(k * (1/m1 + 1/m2))
	m1 := rInt(2, 30)
	m2 := rInt(2, 30)
	k := rInt(15, 220)
	w := math.Sqrt(float64(k) * (1.0/float64(m1) + 1.0/float64(m2)))
	ansStr := fmtRound2(w)
	q := fmt.Sprintf("Dois blocos livres de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ deslizam sobre uma linha sem atrito unidos apenas por uma mola de rigidez $k = %d\\text{ N/m}$ (sem paredes). Encontre a frequência angular de vibração interna não nula $\\omega$ em rad/s. Arredonde para 2 casas decimais.", m1, m2, k)
	ex := fmt.Sprintf("Usando a massa reduzida $\\mu = m_1 m_2/(m_1 + m_2)$, o modo de estiramento interno tem $\\omega = \\sqrt{k/\\mu} = \\sqrt{%d(1/%d + 1/%d)} = %s\\text{ rad/s}$.", k, m1, m2, ansStr)
	return mkProblem(cid, kp, "osc_coup_diatomic", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "k": strconv.Itoa(k)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência positiva de estiramento interno",
			coordinates: "estiramento relativo s = x2 - x1 - L0", modelValidity: "sistema harmônico isolado 1D de duas massas",
			limitingCase: "m2 -> infinito recupera sqrt(k/m1) com parede fixa",
		})
}

// 45. mech.osc.generalized_coords (baseline floor = 54)
func oscGenCoordKE(cid string, kp int) generator.Problem {
	// Kinetic energy of pendulum of mass m, length L hanging from horizontally moving cart of mass M at xdot, theta=0 (bottom) and theta_dot:
	// At theta = 0: v_bob_x = xdot + L*theta_dot, v_bob_y = 0 => T = 1/2*M*xdot^2 + 1/2*m*(xdot + L*theta_dot)^2!
	// General angle theta (deg): T = 1/2*(M+m)*xdot^2 + m*L*xdot*theta_dot*cos(theta) + 1/2*m*L^2*theta_dot^2
	M := rInt(2, 20)
	m := rInt(1, 12)
	L := rInt(1, 8)
	xdot := rInt(1, 12)
	tdot := rInt(1, 10)
	deg := rPickInt(0, 30, 45, 60, 90)
	rad := float64(deg) * math.Pi / 180.0
	T := 0.5*float64(M+m)*float64(xdot*xdot) + float64(m*L*xdot*tdot)*math.Cos(rad) + 0.5*float64(m*L*L*tdot*tdot)
	ansStr := fmtRound2(T)
	q := fmt.Sprintf("Um pêndulo simples (massa $m = %d\\text{ kg}$, comprimento da haste $\\ell = %d\\text{ m}$) pende de um carrinho de massa $M = %d\\text{ kg}$ que se move horizontalmente. Em coordenadas generalizadas $(x, \\theta)$, num instante em que $\\dot{x} = %d\\text{ m/s}$, $\\theta = %d^\\circ$ e $\\dot{\\theta} = %d\\text{ rad/s}$, encontre a energia cinética total $T$ em joules. Arredonde para 2 casas decimais.", m, L, M, xdot, deg, tdot)
	ex := fmt.Sprintf("Usando $T = \\frac{1}{2}(M + m)\\dot{x}^2 + m\\ell\\dot{x}\\dot{\\theta}\\cos\\theta + \\frac{1}{2}m\\ell^2\\dot{\\theta}^2$, a substituição fornece $T = %s\\text{ J}$.", ansStr)
	return mkProblem(cid, kp, "osc_gen_cart_ke", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "L": strconv.Itoa(L), "M": strconv.Itoa(M), "xdot": strconv.Itoa(xdot), "deg": strconv.Itoa(deg), "tdot": strconv.Itoa(tdot)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "theta medido no sentido anti-horário a partir da vertical para baixo",
			coordinates: "coordenadas generalizadas (x, theta)", modelValidity: "haste de pêndulo rígida sem massa, trilho horizontal do carrinho",
			limitingCase: "xdot = 0 recupera a energia cinética do pêndulo simples 1/2 m L^2 theta_dot^2",
		})
}

func oscGenForce(cid string, kp int) generator.Problem {
	// Generalized torque Q_theta = F_x*(-r*sin theta) + F_y*(r*cos theta) for polar coordinate theta
	r := rInt(2, 20)
	fx := rInt(-25, 25)
	fy := rInt(-25, 25)
	if fx == 0 && fy == 0 {
		fy = 5
	}
	deg := rInt(15, 75)
	rad := float64(deg) * math.Pi / 180.0
	qTheta := float64(r) * (-float64(fx)*math.Sin(rad) + float64(fy)*math.Cos(rad))
	ansStr := fmtRound2(qTheta)
	q := fmt.Sprintf("Uma força planar $\\mathbf{F} = (%d, %d)\\text{ N}$ atua sobre uma partícula localizada em coordenadas polares em $r = %d\\text{ m}$ e $\\theta = %d^\\circ$. Calcule a força generalizada $Q_\\theta = \\mathbf{F}\\cdot\\frac{\\partial\\mathbf{r}}{\\partial\\theta}$ em $\\text{N}\\cdot\\text{m}$. Arredonde para 2 casas decimais.", fx, fy, r, deg)
	ex := fmt.Sprintf("Como $\\frac{\\partial\\mathbf{r}}{\\partial\\theta} = (-r\\sin\\theta, r\\cos\\theta)$, $Q_\\theta = %d(-(%d)\\sin(%d^\\circ) + (%d)\\cos(%d^\\circ)) = %s\\text{ N}\\cdot\\text{m}$.", r, fx, deg, fy, deg, ansStr)
	return mkProblem(cid, kp, "osc_gen_qtheta", q, ansStr, ex,
		map[string]string{"fx": strconv.Itoa(fx), "fy": strconv.Itoa(fy), "r": strconv.Itoa(r), "deg": strconv.Itoa(deg)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "+Q_theta no sentido anti-horário",
			coordinates: "coordenadas generalizadas polares (r, theta)", modelValidity: "transformação de coordenadas polares holonômica",
			limitingCase: "theta = 0 fornece Q_theta = r*F_y (braço de alavanca vezes força transversal)",
		})
}

func oscGenVirtualWork(cid string, kp int) generator.Problem {
	// Virtual work on double-inclined wedge or ramp-and-hanging-mass: m1 on ramp1 (deg1) linked by cord over apex to m2 on ramp2 (deg2) -> equilibrium m2 = m1*sin(deg1)/sin(deg2)
	m1 := rInt(4, 55)
	deg1 := rInt(15, 75)
	deg2 := rInt(15, 75)
	if deg1 == deg2 {
		deg2 = (deg2 % 60) + 15
	}
	r1 := float64(deg1) * math.Pi / 180.0
	r2 := float64(deg2) * math.Pi / 180.0
	m2 := float64(m1) * math.Sin(r1) / math.Sin(r2)
	ansStr := fmtRound2(m2)
	q := fmt.Sprintf("Dois blocos ligados por um fio ideal sobre uma polia no ápice sem atrito repousam sobre faces lisas opostas de uma rampa dupla inclinada de $\\theta_1 = %d^\\circ$ e $\\theta_2 = %d^\\circ$ acima da horizontal. Se $m_1 = %d\\text{ kg}$ está na primeira face, use o princípio dos trabalhos virtuais para encontrar a massa de equilíbrio $m_2$ em quilogramas na segunda face. Arredonde para 2 casas decimais.", deg1, deg2, m1)
	ex := fmt.Sprintf("Para um deslocamento virtual $\\delta s$, $\\delta W = (-m_1 g\\sin\\theta_1 + m_2 g\\sin\\theta_2)\\delta s = 0$, resultando em $m_2 = %d\\sin(%d^\\circ)/\\sin(%d^\\circ) = %s\\text{ kg}$.", m1, deg1, deg2, ansStr)
	return mkProblem(cid, kp, "osc_gen_vwork", q, ansStr, ex,
		map[string]string{"deg1": strconv.Itoa(deg1), "deg2": strconv.Itoa(deg2), "m1": strconv.Itoa(m1)},
		physicsMeta{
			unit: "kg", dimension: "M", signConvention: "deslocamento virtual delta s ao longo do fio",
			coordinates: "coordenada generalizada única s", modelValidity: "rampas sem atrito, fio ideal inextensível sem massa",
			limitingCase: "theta1 = theta2 fornece m2 = m1",
		})
}

// 46. mech.osc.lagrangian_mechanics
func oscLagEval(cid string, kp int) generator.Problem {
	// Evaluate L = T - U for 1D mass-spring-gravity system or polar oscillator: L = 1/2*m*(rdot^2 + r^2*w^2) - 1/2*k*r^2
	m := rInt(2, 16)
	r := rInt(1, 10)
	rdot := rInt(1, 14)
	w := rInt(1, 10)
	k := rInt(4, 60)
	Lval := 0.5*float64(m*(rdot*rdot+r*r*w*w)) - 0.5*float64(k*r*r)
	ansStr := fmtRound2(Lval)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ se move num plano sob potencial central elástico $U(r) = \\frac{1}{2} k r^2$ com $k = %d\\text{ N/m}$. Calcule sua lagrangiana $L = T - U$ em joules no estado $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$ e $\\dot{\\theta} = %d\\text{ rad/s}$. Arredonde para 2 casas decimais.", m, k, r, rdot, w)
	ex := fmt.Sprintf("Calcule $T = \\frac{1}{2}(%d)((%d)^2 + (%d)^2(%d)^2)$ e $U = \\frac{1}{2}(%d)(%d)^2$. Subtraindo, obtém-se $L = T - U = %s\\text{ J}$.", m, rdot, r, w, k, r, ansStr)
	return mkProblem(cid, kp, "osc_lag_eval", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "L = T - U (cinética menos potencial)",
			coordinates: "coordenadas generalizadas polares (r, theta)", modelValidity: "oscilador harmônico isotrópico 2D conservativo",
			limitingCase: "em repouso (rdot = w = 0), L = -U",
		})
}

func oscLagMomentumAccel(cid string, kp int) generator.Problem {
	// Polar Euler-Lagrange radial acceleration: m*rddot = m*r*w^2 - k*r => rddot = r*(w^2 - k/m)
	m := rInt(1, 14)
	k := rInt(4, 120)
	r := rInt(1, 15)
	w := rInt(1, 14)
	rddot := float64(r) * (float64(w*w) - float64(k)/float64(m))
	ansStr := fmtRound2(rddot)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ tem lagrangiana polar $L = \\frac{1}{2} m (\\dot{r}^2 + r^2\\dot{\\theta}^2) - \\frac{1}{2} k r^2$ com $k = %d\\text{ N/m}$. Usando a equação de Euler-Lagrange radial, encontre $\\ddot{r}$ em $\\text{m/s}^2$ quando $r = %d\\text{ m}$ e $\\dot{\\theta} = %d\\text{ rad/s}$. Arredonde para 2 casas decimais.", m, k, r, w)
	ex := fmt.Sprintf("De $\\frac{d}{dt}(m\\dot{r}) = \\frac{\\partial L}{\\partial r} = m r\\dot{\\theta}^2 - k r$, dividindo por $m$ obtém-se $\\ddot{r} = %d((%d)^2 - %d/%d) = %s\\text{ m/s}^2$.", r, w, k, m, ansStr)
	return mkProblem(cid, kp, "osc_lag_rddot", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+r radialmente para fora",
			coordinates: "polar (r, theta)", modelValidity: "mola isotrópica planar conservativa",
			limitingCase: "w = sqrt(k/m) dá órbita circular rddot = 0",
		})
}

func oscLagCoupled(cid string, kp int) generator.Problem {
	// Block of mass m sliding down frictionless movable wedge of mass M and angle theta on smooth floor:
	// Exact Lagrangian result for wedge horizontal acceleration magnitude: A_wedge = (m*g*sin(theta)*cos(theta)) / (M + m*sin^2(theta))
	M := rInt(3, 35)
	m := rInt(1, 20)
	deg := rInt(20, 70)
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	s := math.Sin(rad)
	c := math.Cos(rad)
	aWedge := (float64(m) * g * s * c) / (float64(M) + float64(m)*s*s)
	ansStr := fmtRound2(aWedge)
	q := fmt.Sprintf("Um bloco de massa $m = %d\\text{ kg}$ desliza a partir do repouso por uma rampa sem atrito de massa $M = %d\\text{ kg}$ e ângulo $\\theta = %d^\\circ$ apoiada em um piso horizontal sem atrito ($g = 10\\text{ m/s}^2$). A partir da lagrangiana em $(X, s)$, encontre o módulo da aceleração horizontal da rampa $A = \\frac{m g\\sin\\theta\\cos\\theta}{M + m\\sin^2\\theta}$ em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m, M, deg)
	ex := fmt.Sprintf("Avaliando a solução de Euler-Lagrange obtém-se $A = (%d)(10)\\sin(%d^\\circ)\\cos(%d^\\circ) / (%d + %d\\sin^2(%d^\\circ)) = %s\\text{ m/s}^2$.", m, deg, deg, M, m, deg, ansStr)
	return mkProblem(cid, kp, "osc_lag_wedge", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "M": strconv.Itoa(M), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo do recuo horizontal da rampa",
			coordinates: "coordenadas generalizadas (X da rampa, s ao longo do plano inclinado)", modelValidity: "rampa e piso sem atrito, contato rígido",
			limitingCase: "M -> infinito dá rampa fixa A -> 0; theta = 0 ou 90 graus dá A = 0",
		})
}

// 47. mech.osc.symmetries_cyclic
func oscSymCyclicMom(cid string, kp int) generator.Problem {
	// Bead sliding on frictionless cone or horizontal table with cyclic theta: p_theta = m*r^2*theta_dot conserved -> w2 = w1*(r1/r2)^2
	m := rInt(1, 15) // cancels out
	r1 := rInt(2, 16)
	r2 := rInt(2, 16)
	if r2 == r1 {
		r2++
	}
	w1 := rInt(2, 24)
	w2 := float64(w1*r1*r1) / float64(r2*r2)
	ansStr := fmtRound2(w2)
	q := fmt.Sprintf("Uma conta de massa $m = %d\\text{ kg}$ desliza sobre um cone sem atrito cuja lagrangiana tem azimute cíclico $\\theta$, conservando $p_\\theta = m r^2\\dot{\\theta}$. Se $\\dot{\\theta}_1 = %d\\text{ rad/s}$ na distância radial $r_1 = %d\\text{ m}$, encontre $\\dot{\\theta}_2$ em rad/s quando ela se move para $r_2 = %d\\text{ m}$. Arredonde para 2 casas decimais.", m, w1, r1, r2)
	ex := fmt.Sprintf("Como $\\partial L/\\partial\\theta = 0$, $m r_1^2\\dot{\\theta}_1 = m r_2^2\\dot{\\theta}_2$, logo $\\dot{\\theta}_2 = %d(%d/%d)^2 = %s\\text{ rad/s}$.", w1, r1, r2, ansStr)
	return mkProblem(cid, kp, "osc_sym_cyclic_w", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "w1": strconv.Itoa(w1), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "+theta_dot no sentido anti-horário",
			coordinates: "cilíndricas (r, theta) na superfície do cone", modelValidity: "vínculo sem atrito com simetria axial, theta cíclico",
			limitingCase: "r2 = r1 deixa w2 = w1",
		})
}

func oscSymJacobiBead(cid string, kp int) generator.Problem {
	// Bead on horizontal rod spinning at constant Omega: L = 1/2 m (rdot^2 + Omega^2 r^2) -> conserved Jacobi energy h = 1/2 m (rdot^2 - Omega^2 r^2)
	// Released from rest (rdot=0) at r1 -> radial speed at r2 > r1 is rdot = Omega * sqrt(r2^2 - r1^2)
	m := rInt(1, 14) // cancels out
	w := rInt(2, 18)
	r1 := rInt(1, 12)
	r2 := rInt(r1+1, r1+18)
	rdot := float64(w) * math.Sqrt(float64(r2*r2-r1*r1))
	ansStr := fmtRound2(rdot)
	q := fmt.Sprintf("Uma conta de massa $m = %d\\text{ kg}$ desliza sem atrito em um arame horizontal forçado a girar com velocidade angular constante $\\Omega = %d\\text{ rad/s}$ ($\\partial L/\\partial t = 0$). Liberada com velocidade radial nula em $r_1 = %d\\text{ m}$, use a energia de Jacobi conservada $h = \\frac{1}{2}m(\\dot{r}^2 - \\Omega^2 r^2)$ para encontrar sua velocidade radial $\\dot{r}$ em m/s quando ela atinge $r_2 = %d\\text{ m}$. Arredonde para 2 casas decimais.", m, w, r1, r2)
	ex := fmt.Sprintf("Igualando $h(r_2) = h(r_1)$ obtém-se $\\dot{r}^2 - \\Omega^2 r_2^2 = -\\Omega^2 r_1^2$, logo $\\dot{r} = %d\\sqrt{%d^2 - %d^2} = %s\\text{ m/s}$.", w, r2, r1, ansStr)
	return mkProblem(cid, kp, "osc_sym_jacobi", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "Omega": strconv.Itoa(w), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade radial positiva para fora",
			coordinates: "coordenada radial r ao longo da haste em rotação constante", modelValidity: "Omega constante (dL/dt = 0), arame sem atrito",
			limitingCase: "r2 = r1 dá rdot = 0",
		})
}

func oscSymNoetherHelix(cid string, kp int) generator.Problem {
	// Helical symmetry on cylinder of radius R: U = c*(z - alpha*phi) -> conserved Q = m*R^2*phi_dot + alpha*m*z_dot
	// Given R, alpha, phi0_dot, z0_dot and new z1_dot -> solve for new phi1_dot = phi0_dot + (alpha / R^2)*(z0_dot - z1_dot)
	R := rInt(2, 8)
	al := rInt(1, 6)
	m := rInt(1, 10)
	p0 := rInt(2, 18)
	z0 := rInt(2, 20)
	z1 := rInt(-10, 25)
	if z1 == z0 {
		z1 += 4
	}
	p1 := float64(p0) + (float64(al)/float64(R*R))*float64(z0-z1)
	ansStr := fmtRound2(p1)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ se move sobre um cilindro vertical liso de raio $R = %d\\text{ m}$ em um potencial helicoidal $U(\\phi, z) = c(z - %d\\phi)$, conservando a carga de Noether $Q = m R^2\\dot{\\phi} + %d m\\dot{z}$. Inicialmente $\\dot{\\phi}_0 = %d\\text{ rad/s}$ e $\\dot{z}_0 = %d\\text{ m/s}$. Encontre $\\dot{\\phi}$ em rad/s quando $\\dot{z} = %d\\text{ m/s}$. Arredonde para 2 casas decimais.", m, R, al, al, p0, z0, z1)
	ex := fmt.Sprintf("A massa se cancela em $R^2\\dot{\\phi} + %d\\dot{z} = \\text{const}$, dando $\\dot{\\phi} = %d + (%d/%d^2)(%d - (%d)) = %s\\text{ rad/s}$.", al, p0, al, R, z0, z1, ansStr)
	return mkProblem(cid, kp, "osc_sym_noether", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "R": strconv.Itoa(R), "alpha": strconv.Itoa(al), "phi0": strconv.Itoa(p0), "z0": strconv.Itoa(z0), "z1": strconv.Itoa(z1)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "+phi_dot no sentido anti-horário, +z para cima",
			coordinates: "coordenadas cilíndricas de superfície (phi, z)", modelValidity: "simetria helicoidal contínua delta z = alpha delta phi",
			limitingCase: "alpha = 0 torna phi cíclico e mantém phi_dot = phi0_dot",
		})
}

// 48. mech.osc.hamiltonian_phase_space
func oscHamLegendre(cid string, kp int) generator.Problem {
	// Evaluate polar Hamiltonian H = pr^2/(2m) + ptheta^2/(2*m*r^2) + 1/2*k*r^2
	m := rInt(1, 10)
	r := rInt(1, 9)
	pr := rInt(-12, 16)
	pt := rInt(2, 24)
	k := rInt(2, 40)
	H := float64(pr*pr)/(2.0*float64(m)) + float64(pt*pt)/(2.0*float64(m*r*r)) + 0.5*float64(k*r*r)
	ansStr := fmtRound2(H)
	q := fmt.Sprintf("Um oscilador isotrópico planar de massa $m = %d\\text{ kg}$ e rigidez $k = %d\\text{ N/m}$ tem hamiltoniana polar $H = \\frac{p_r^2}{2m} + \\frac{p_\\theta^2}{2 m r^2} + \\frac{1}{2} k r^2$. Calcule $H$ em joules quando $r = %d\\text{ m}$, $p_r = %d\\text{ kg}\\cdot\\text{m/s}$ e $p_\\theta = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$. Arredonde para 2 casas decimais.", m, k, r, pr, pt)
	ex := fmt.Sprintf("Substituindo obtém-se $H = (%d)^2/(2(%d)) + (%d)^2/(2(%d)(%d)^2) + \\frac{1}{2}(%d)(%d)^2 = %s\\text{ J}$.", pr, m, pt, m, r, k, r, ansStr)
	return mkProblem(cid, kp, "osc_ham_eval", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "pr": strconv.Itoa(pr), "pt": strconv.Itoa(pt)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "energia hamiltoniana total não negativa",
			coordinates: "espaço de fase polar (r, theta, p_r, p_theta)", modelValidity: "sistema conservativo esclerônomo (H = E)",
			limitingCase: "pr = pt = 0 reduz H à energia potencial 1/2 k r^2",
		})
}

func oscHamFlowArea(cid string, kp int) generator.Problem {
	// Enclosed phase-space ellipse area A = 2*pi*E / omega for 1D harmonic oscillator H = p^2/(2m) + 1/2*k*q^2
	m := rInt(1, 16)
	k := rInt(4, 120)
	E := rInt(5, 160)
	omega := math.Sqrt(float64(k) / float64(m))
	area := 2.0 * math.Pi * float64(E) / omega
	ansStr := fmtRound2(area)
	q := fmt.Sprintf("Um oscilador harmônico unidimensional de massa $m = %d\\text{ kg}$ e rigidez $k = %d\\text{ N/m}$ se move sobre a curva de energia constante $H(q, p) = E = %d\\text{ J}$ no espaço de fase. Encontre a área do espaço de fase $\\mathcal{A} = 2\\pi E/\\omega$ delimitada por sua órbita elíptica em $\\text{J}\\cdot\\text{s}$. Arredonde para 2 casas decimais.", m, k, E)
	ex := fmt.Sprintf("Com $\\omega = \\sqrt{k/m} = \\sqrt{%d/%d} = %.4f\\text{ rad/s}$, a área da elipse delimitada é $\\mathcal{A} = 2\\pi(%d)/%.4f = %s\\text{ J}\\cdot\\text{s}$.", k, m, omega, E, omega, ansStr)
	return mkProblem(cid, kp, "osc_ham_area", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "E": strconv.Itoa(E)},
		physicsMeta{
			unit: "J*s", dimension: "M*L^2*T^-1", signConvention: "área de ação positiva no espaço de fase",
			coordinates: "espaço de fase canônico 2D (q, p)", modelValidity: "oscilador harmônico unidimensional conservativo",
			limitingCase: "E -> 0 colapsa a área da elipse para 0",
		})
}

func oscHamPoisson(cid string, kp int) generator.Problem {
	// Evaluate canonical Poisson bracket {f, g} at (q, p) for f = a*q^2 + b*p, g = c*p^2 + d*q:
	// df/dq = 2*a*q, df/dp = b; dg/dq = d, dg/dp = 2*c*p -> {f, g} = (2*a*q)*(2*c*p) - b*d = 4*a*c*q*p - b*d
	a := rInt(1, 9)
	b := rNonZero(-9, 9)
	c := rInt(1, 9)
	d := rNonZero(-9, 9)
	qVal := rNonZero(-6, 8)
	pVal := rNonZero(-6, 8)
	pb := 4*a*c*qVal*pVal - b*d
	q := fmt.Sprintf("Para coordenadas canônicas unidimensionais $(q, p)$, considere os observáveis $f(q, p) = %d q^2 + (%d) p$ e $g(q, p) = %d p^2 + (%d) q$. Calcule o colchete de Poisson canônico $\\{f, g\\} = \\frac{\\partial f}{\\partial q}\\frac{\\partial g}{\\partial p} - \\frac{\\partial f}{\\partial p}\\frac{\\partial g}{\\partial q}$ em $q = %d$ e $p = %d$. (insira um número)", a, b, c, d, qVal, pVal)
	ex := fmt.Sprintf("Aqui $\\partial_q f = %d q$, $\\partial_p f = %d$, $\\partial_q g = %d$ e $\\partial_p g = %d p$. Assim, $\\{f, g\\} = (%d)(%d)(%d)(%d) - (%d)(%d) = %d$.", 2*a, b, d, 2*c, 2*a, qVal, 2*c, pVal, b, d, pb)
	return mkProblem(cid, kp, "osc_ham_poisson", q, strconv.Itoa(pb), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "q": strconv.Itoa(qVal), "p": strconv.Itoa(pVal)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "canônico {q, p} = +1",
			coordinates: "espaço de fase canônico (q, p)", modelValidity: "observáveis suaves no espaço de fase",
			limitingCase: "a = 0 e c = 0 reduz {b*p, d*q} = -b*d",
		})
}

// 49. mech.osc.lorentz_kinematics
func oscLorDilationInterval(cid string, kp int) generator.Problem {
	// Time dilation Delta t = gamma * Delta tau with beta = bInt/100 in [0.20..0.95] (strictly < 1!)
	bInt := rInt(20, 95)
	beta := float64(bInt) / 100.0
	tau := rInt(2, 60)
	gamma := 1.0 / math.Sqrt(1.0-beta*beta)
	dt := gamma * float64(tau)
	ansStr := fmtRound2(dt)
	q := fmt.Sprintf("Uma partícula instável com tempo de vida próprio em repouso $\\Delta\\tau = %d\\,\\mu\\text{s}$ viaja por um laboratório à velocidade $v = %.2f c$. Encontre seu tempo de vida dilatado no laboratório $\\Delta t = \\gamma\\Delta\\tau$ em microssegundos ($\\mu\\text{s}$). Arredonde para 2 casas decimais.", tau, beta)
	ex := fmt.Sprintf("O fator de Lorentz é $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, resultando em $\\Delta t = %.4f(%d) = %s\\,\\mu\\text{s}$.", beta, gamma, gamma, tau, ansStr)
	return mkProblem(cid, kp, "osc_lor_dilation", q, ansStr, ex,
		map[string]string{"tau": strconv.Itoa(tau), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "us", dimension: "T", signConvention: "tempo de laboratório dilatado positivo > tempo próprio",
			coordinates: "referenciais inerciais de Minkowski S e referencial de repouso da partícula S'", modelValidity: "relatividade especial, espaço-tempo plano, 0 <= beta < 1",
			limitingCase: "beta -> 0 dá gamma -> 1 e Delta t -> Delta tau",
		})
}

func oscLorBoostSimult(cid string, kp int) generator.Problem {
	// Lorentz boost x' = gamma*(x - beta * ct) in natural length units (x and ct in meters)
	bInt := rInt(20, 90)
	beta := float64(bInt) / 100.0
	ct := rInt(10, 120)
	x := rInt(10, 140)
	gamma := 1.0 / math.Sqrt(1.0-beta*beta)
	xp := gamma * (float64(x) - beta*float64(ct))
	ansStr := fmtRound2(xp)
	q := fmt.Sprintf("No referencial inercial S, um evento ocorre em $x = %d\\text{ m}$ e $c t = %d\\text{ m}$. O referencial S' se move ao longo de $+x$ à velocidade $v = %.2f c$ em relação a S (as origens coincidem em $t = t' = 0$). Encontre a coordenada transformada $x' = \\gamma(x - \\beta c t)$ em metros. Arredonde para 2 casas decimais.", x, ct, beta)
	ex := fmt.Sprintf("Com $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, a transformação de Lorentz dá $x' = %.4f(%d - %.2f(%d)) = %s\\text{ m}$.", beta, gamma, gamma, x, beta, ct, ansStr)
	return mkProblem(cid, kp, "osc_lor_boost_x", q, ansStr, ex,
		map[string]string{"x": strconv.Itoa(x), "ct": strconv.Itoa(ct), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x ao longo da direção do boost",
			coordinates: "coordenadas de Minkowski 1+1D (ct, x)", modelValidity: "referenciais inerciais, |beta| < 1, espaço-tempo plano",
			limitingCase: "beta -> 0 recupera o resultado galileano x' = x - v*t",
		})
}

func oscLorVelAdd(cid string, kp int) generator.Problem {
	// Relativistic collinear velocity addition: u/c = (u'/c + v/c) / (1 + (u'/c)*(v/c))
	upInt := rInt(15, 92)
	vInt := rInt(15, 92)
	up := float64(upInt) / 100.0
	v := float64(vInt) / 100.0
	u := (up + v) / (1.0 + up*v)
	ansStr := fmtRound2(u)
	q := fmt.Sprintf("Uma espaçonave se afasta de uma estação a $v = %.2f c$ ao longo de $+x$ e dispara uma sonda para frente ao longo de $+x$ à velocidade $u' = %.2f c$ em relação à espaçonave. Encontre a velocidade da sonda $u/c$ (como fração de $c$) medida pela estação. Arredonde para 2 casas decimais.", v, up)
	ex := fmt.Sprintf("Pela adição relativística de velocidades, $u/c = (%.2f + %.2f)/(1 + (%.2f)(%.2f)) = %s$ (estritamente menor que 1).", up, v, up, v, ansStr)
	return mkProblem(cid, kp, "osc_lor_veladd", q, ansStr, ex,
		map[string]string{"v": fmt.Sprintf("%.2f", v), "up": fmt.Sprintf("%.2f", up)},
		physicsMeta{
			unit: "c", dimension: "1", signConvention: "+x ao longo do movimento colinear",
			coordinates: "velocidades relativísticas colineares unidimensionais em unidades de c", modelValidity: "relatividade especial, |u'| < c e |v| < c",
			limitingCase: "u' = c retorna u = c identicamente; para v, u' pequenos recupera u' + v",
		})
}

// 50. mech.osc.four_momentum
func oscFourMomEnergy(cid string, kp int) generator.Problem {
	// Relativistic kinetic energy K = (gamma - 1)*E0 where E0 = m c^2 in MeV and beta in [0.30..0.95]
	e0 := rInt(5, 250)
	bInt := rInt(30, 95)
	beta := float64(bInt) / 100.0
	gamma := 1.0 / math.Sqrt(1.0-beta*beta)
	K := (gamma - 1.0) * float64(e0)
	ansStr := fmtRound2(K)
	q := fmt.Sprintf("Uma partícula de energia de repouso $m c^2 = %d\\text{ MeV}$ se move à velocidade $v = %.2f c$. Encontre sua energia cinética relativística $K = (\\gamma - 1) m c^2$ em MeV. Arredonde para 2 casas decimais.", e0, beta)
	ex := fmt.Sprintf("Com $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, a energia cinética é $K = (%.4f - 1)(%d) = %s\\text{ MeV}$.", beta, gamma, gamma, e0, ansStr)
	return mkProblem(cid, kp, "osc_four_ke", q, ansStr, ex,
		map[string]string{"e0": strconv.Itoa(e0), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "energia cinética relativística não negativa",
			coordinates: "quadrimomento p^mu = (E/c, p) em unidades naturais de MeV", modelValidity: "relatividade especial, partícula massiva 0 <= beta < 1",
			limitingCase: "beta << 1 reduz para o newtoniano 1/2 m v^2",
		})
}

func oscFourMomInvMass(cid string, kp int) generator.Problem {
	// Invariant mass M_inv c^2 = sqrt((E1 + E2)^2 - (p1c - p2c)^2) for two collinear opposite-moving particles (or single particle rest mass from E and pc)
	// Better: two particles moving along x with energies E1, E2 and signed momenta p1c, p2c (|p_i c| <= E_i) -> M_inv c^2 = sqrt((E1+E2)^2 - (p1c+p2c)^2)
	e1 := rInt(15, 140)
	p1 := rInt(5, e1-1)
	e2 := rInt(15, 140)
	p2 := -rInt(5, e2-1) // opposing direction
	eTot := e1 + e2
	pTot := p1 + p2
	mInv := math.Sqrt(float64(eTot*eTot - pTot*pTot))
	ansStr := fmtRound2(mInv)
	q := fmt.Sprintf("Duas partículas se movem colinearmente ao longo do eixo x: a partícula 1 tem $E_1 = %d\\text{ MeV}$ e $p_{1x} c = %d\\text{ MeV}$, enquanto a partícula 2 tem $E_2 = %d\\text{ MeV}$ e $p_{2x} c = %d\\text{ MeV}$. Encontre a energia de massa invariante $M_{\\text{inv}} c^2$ do sistema de duas partículas em MeV. Arredonde para 2 casas decimais.", e1, p1, e2, p2)
	ex := fmt.Sprintf("A energia total é $E_{\\text{tot}} = %d\\text{ MeV}$ e o momento total é $P_{\\text{tot}} c = %d\\text{ MeV}$. Assim, $M_{\\text{inv}} c^2 = \\sqrt{%d^2 - (%d)^2} = %s\\text{ MeV}$.", eTot, pTot, eTot, pTot, ansStr)
	return mkProblem(cid, kp, "osc_four_invmass", q, ansStr, ex,
		map[string]string{"e1": strconv.Itoa(e1), "p1": strconv.Itoa(p1), "e2": strconv.Itoa(e2), "p2": strconv.Itoa(p2)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "energia de massa invariante positiva",
			coordinates: "espaço de quadrimomento 1+1D (E, px c)", modelValidity: "quadrimomento total tipo tempo (E_tot > |P_tot c|)",
			limitingCase: "P_tot = 0 (referencial do CM) dá M_inv c^2 = E_tot",
		})
}

func oscFourMomDecay(cid string, kp int) generator.Problem {
	// Stationary parent of rest energy M decays into two daughters of rest energies m1 and m2 (m1 + m2 < M):
	// Daughter 1 total energy E1 = (M^2 + m1^2 - m2^2) / (2*M)
	m1 := rInt(5, 80)
	m2 := rInt(5, 80)
	M := rInt(m1+m2+10, m1+m2+160)
	E1 := float64(M*M+m1*m1-m2*m2) / (2.0 * float64(M))
	ansStr := fmtRound2(E1)
	q := fmt.Sprintf("Uma partícula-mãe estacionária de energia de repouso $M c^2 = %d\\text{ MeV}$ decai em duas partículas-filhas com energias de repouso $m_1 c^2 = %d\\text{ MeV}$ e $m_2 c^2 = %d\\text{ MeV}$. Usando a conservação do quadrimomento, encontre a energia total $E_1$ da filha 1 em MeV. Arredonde para 2 casas decimais.", M, m1, m2)
	ex := fmt.Sprintf("Elevando ao quadrado $p_2^\\mu = P^\\mu - p_1^\\mu$ no referencial de repouso da mãe, obtém-se $E_1 = (M^2 + m_1^2 - m_2^2)c^2/(2M) = (%d^2 + %d^2 - %d^2)/(2(%d)) = %s\\text{ MeV}$.", M, m1, m2, M, ansStr)
	return mkProblem(cid, kp, "osc_four_decay", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "energia total positiva da filha >= m1 c^2",
			coordinates: "quadrimomento no referencial de repouso da mãe", modelValidity: "decaimento de dois corpos cinematicamente permitido (M > m1 + m2)",
			limitingCase: "m1 = m2 dá E1 = E2 = M c^2 / 2",
		})
}
