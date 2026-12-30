package classicalmechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. mech.kin.position_velocity
func kinPosDisp(cid string, kp int) generator.Problem {
	// 2D displacement magnitude squared or signed 1D displacement on quadratic path:
	// Use 1D polynomial x(t) = a t^2 + b t + c from t1 to t2 (huge variety: 12*21*15*12 = 45k+).
	a := rInt(1, 12)
	b := rInt(-10, 10)
	c := rInt(-15, 15)
	t1 := rInt(1, 6)
	dt := rInt(2, 10)
	t2 := t1 + dt
	x1 := a*t1*t1 + b*t1 + c
	x2 := a*t2*t2 + b*t2 + c
	ans := x2 - x1
	q := fmt.Sprintf("Um carrinho se move ao longo do eixo x com posição $x(t) = %d t^2 + (%d) t + (%d)$ (em metros, com $t$ em segundos). Qual é o seu deslocamento líquido $\\Delta x$ em metros de $t_1 = %d\\text{ s}$ a $t_2 = %d\\text{ s}$? (insira um número)", a, b, c, t1, t2)
	ex := fmt.Sprintf("Calcule $x(%d) = %d\\text{ m}$ e $x(%d) = %d\\text{ m}$. Subtraindo, obtém-se $\\Delta x = %d - (%d) = %d\\text{ m}$.", t1, x1, t2, x2, x2, x1, ans)
	return mkProblem(cid, kp, "kin_pos_disp", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t1": strconv.Itoa(t1), "t2": strconv.Itoa(t2)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para a direita",
			coordinates: "Cartesiano 1D (x)", modelValidity: "partícula pontual, trajetória suave, v << c",
			limitingCase: "t2 -> t1 dá Delta x -> 0; a constante c se cancela no deslocamento",
		})
}

func kinPosAvgInstVel(cid string, kp int) generator.Problem {
	// Instantaneous velocity of cubic x(t) = a t^3 + b t^2 + c t + d at time t
	a := rInt(1, 8)
	b := rInt(-12, 12)
	c := rInt(-15, 15)
	d := rInt(-10, 10)
	t := rInt(2, 12)
	ans := 3*a*t*t + 2*b*t + c
	q := fmt.Sprintf("Uma partícula se move ao longo do eixo x com posição $x(t) = %d t^3 + (%d) t^2 + (%d) t + (%d)$ (em metros, $t$ em segundos). Qual é a sua velocidade instantânea $v_x$ em m/s em $t = %d\\text{ s}$? (insira um número)", a, b, c, d, t)
	ex := fmt.Sprintf("Derivando $x(t)$, obtém-se $v_x(t) = 3(%d)t^2 + 2(%d)t + (%d)$. Em $t = %d\\text{ s}$, $v_x = %d\\text{ m/s}$.", a, b, c, t, ans)
	return mkProblem(cid, kp, "kin_pos_inst_vel", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para a direita",
			coordinates: "Cartesiano 1D (x)", modelValidity: "partícula pontual, trajetória diferenciável, v << c",
			limitingCase: "a = b = 0 recupera velocidade constante v_x = c",
		})
}

func kinPosIntVel(cid string, kp int) generator.Problem {
	// Final position from initial x0 and integrating v(t) = 3 a t^2 + 2 b t + c from 0 to t
	x0 := rInt(-20, 25)
	a := rInt(1, 6)
	b := rInt(-8, 12)
	c := rInt(-10, 15)
	t := rInt(2, 10)
	ans := x0 + a*t*t*t + b*t*t + c*t
	q := fmt.Sprintf("Uma sonda parte de $x_0 = %d\\text{ m}$ em $t = 0$ e se move ao longo do eixo x com velocidade $v_x(t) = %d t^2 + (%d) t + (%d)$ (em m/s, $t$ em segundos). Qual é a sua posição $x(%d)$ em metros? (insira um número)", x0, 3*a, 2*b, c, t)
	ex := fmt.Sprintf("Integrando $v_x(t)$ de 0 a %d, obtém-se $\\Delta x = %d(%d)^3 + (%d)(%d)^2 + (%d)(%d) = %d\\text{ m}$. Somando $x_0 = %d\\text{ m}$, obtém-se $x(%d) = %d\\text{ m}$.", t, a, t, b, t, c, t, ans-x0, x0, t, ans)
	return mkProblem(cid, kp, "kin_pos_int_vel", q, strconv.Itoa(ans), ex,
		map[string]string{"x0": strconv.Itoa(x0), "c2": strconv.Itoa(3 * a), "c1": strconv.Itoa(2 * b), "c0": strconv.Itoa(c), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para a direita",
			coordinates: "Cartesiano 1D (x)", modelValidity: "partícula pontual, histórico de velocidade integrável, v << c",
			limitingCase: "t = 0 recupera x(0) = x0",
		})
}

// 2. mech.kin.acceleration_1d
func kinAccAvgInst(cid string, kp int) generator.Problem {
	// Instantaneous acceleration from x(t) = a t^3 + b t^2 + c t at time t
	a := rInt(1, 10)
	b := rInt(-15, 15)
	c := rInt(-12, 12)
	t := rInt(2, 14)
	ans := 6*a*t + 2*b
	q := fmt.Sprintf("Um trenó de teste se move ao longo de um trilho reto com $x(t) = %d t^3 + (%d) t^2 + (%d) t$ (metros, $t$ em segundos). Qual é a sua aceleração instantânea $a_x$ em $\\text{m/s}^2$ em $t = %d\\text{ s}$? (insira um número)", a, b, c, t)
	ex := fmt.Sprintf("Derivando duas vezes, obtém-se $a_x(t) = 6(%d)t + 2(%d)$. Calculando em $t = %d\\text{ s}$, obtém-se %d $\\text{m/s}^2$.", a, b, t, ans)
	return mkProblem(cid, kp, "kin_acc_inst", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x para frente",
			coordinates: "Cartesiano 1D (x)", modelValidity: "partícula pontual, movimento suave, v << c",
			limitingCase: "a = 0 dá aceleração constante 2b",
		})
}

func kinAccConstKin(cid string, kp int) generator.Problem {
	// Displacement x - x0 = v0*t + 1/2 * a * t^2 with even a
	v0 := rInt(-15, 30)
	halfA := rNonZero(-8, 12)
	a := 2 * halfA
	t := rInt(2, 16)
	ans := v0*t + halfA*t*t
	q := fmt.Sprintf("Um veículo sobre trilhos parte com velocidade $v_0 = %d\\text{ m/s}$ e mantém aceleração constante $a = %d\\text{ m/s}^2$ ao longo de uma pista reta. Qual é o seu deslocamento líquido $\\Delta x$ em metros após $t = %d\\text{ s}$? (insira um número)", v0, a, t)
	ex := fmt.Sprintf("Aplique $\\Delta x = v_0 t + \\frac{1}{2} a t^2 = (%d)(%d) + \\frac{1}{2}(%d)(%d)^2 = %d\\text{ m}$.", v0, t, a, t, ans)
	return mkProblem(cid, kp, "kin_acc_const_disp", q, strconv.Itoa(ans), ex,
		map[string]string{"v0": strconv.Itoa(v0), "a": strconv.Itoa(a), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x ao longo da pista",
			coordinates: "Cartesiano 1D (x)", modelValidity: "aceleração constante, arrasto nulo",
			limitingCase: "a = 0 reduz para Delta x = v0*t",
		})
}

func kinAccTimeless(cid string, kp int) generator.Problem {
	// Stopping distance d = v0^2 / (2*decel) constructed cleanly as exact integer or half-integer
	// Pick decel = k, v0 = 2*k*m -> d = (4 k^2 m^2) / (2 k) = 2 k m^2, or more flexible:
	// Pick v0 even in [6..48], a_mag in [1..12] dividing v0^2/2, or float clean/exact!
	// Even better: v^2 = v0^2 + 2 a dx -> solve for dx = (v^2 - v0^2)/(2a) with v = v0 + 2*a*k -> dx = 2*k*(v0 + a*k)!
	v0 := rInt(4, 36)
	a := rInt(1, 10)
	k := rInt(1, 10)
	v := v0 + 2*a*k
	dx := 2 * k * (v0 + a*k)
	q := fmt.Sprintf("Um lançador magnético acelera um planador de $v_0 = %d\\text{ m/s}$ até $v = %d\\text{ m/s}$ com aceleração constante $a = %d\\text{ m/s}^2$. Que distância $\\Delta x$ em metros o planador percorre nesse intervalo? (insira um número)", v0, v, a)
	ex := fmt.Sprintf("De $v^2 = v_0^2 + 2 a \\Delta x$, $\\Delta x = (%d^2 - %d^2)/(2 \\cdot %d) = %d\\text{ m}$.", v, v0, a, dx)
	return mkProblem(cid, kp, "kin_acc_timeless", q, strconv.Itoa(dx), ex,
		map[string]string{"v0": strconv.Itoa(v0), "v": strconv.Itoa(v), "a": strconv.Itoa(a)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x ao longo do movimento",
			coordinates: "Cartesiano 1D (x)", modelValidity: "aceleração constante, trajetória retilínea 1D",
			limitingCase: "v = v0 dá Delta x = 0",
		})
}

// 3. mech.kin.projectile_motion
func kinProjComponents(cid string, kp int) generator.Problem {
	// Height y(t) = y0 + v0y*t - 1/2*g*t^2 with g = 10 m/s^2
	g := 10
	y0 := rInt(5, 60)
	v0y := rInt(12, 55)
	t := rInt(1, 5)
	// Ensure projectile is still airborne (y >= 0)
	for y0+v0y*t-5*t*t <= 0 {
		v0y += 10
	}
	y := y0 + v0y*t - (g/2)*t*t
	q := fmt.Sprintf("Uma pedra é lançada de uma altura $y_0 = %d\\text{ m}$ com velocidade vertical inicial $v_{0y} = %d\\text{ m/s}$ sob gravidade uniforme $g = 10\\text{ m/s}^2$ (despreze a resistência do ar). Qual é a sua altura $y$ em metros em $t = %d\\text{ s}$? (insira um número)", y0, v0y, t)
	ex := fmt.Sprintf("Usando $y(t) = y_0 + v_{0y} t - \\frac{1}{2} g t^2$, $y(%d) = %d + %d(%d) - 5(%d)^2 = %d\\text{ m}$.", t, y0, v0y, t, t, y)
	return mkProblem(cid, kp, "kin_proj_height_t", q, strconv.Itoa(y), ex,
		map[string]string{"y0": strconv.Itoa(y0), "v0y": strconv.Itoa(v0y), "g": "10", "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+y para cima",
			coordinates: "Cartesiano 2D (x, y)", modelValidity: "gravidade uniforme, Terra plana, resistência do ar nula",
			limitingCase: "t = 0 recupera y = y0; g -> 0 recupera subida retilínea",
		})
}

func kinProjRangeHeight(cid string, kp int) generator.Problem {
	// Level-ground range R = 2 * v0x * v0y / g with g = 10 m/s^2
	g := 10
	v0x := rInt(6, 45)
	v0y := 5 * rInt(2, 16) // multiple of 5 so 2*v0x*v0y/10 is exact integer
	R := (2 * v0x * v0y) / g
	q := fmt.Sprintf("Um projétil é lançado do solo nivelado com componentes de velocidade $v_{0x} = %d\\text{ m/s}$ e $v_{0y} = %d\\text{ m/s}$ sob gravidade uniforme $g = 10\\text{ m/s}^2$ (sem resistência do ar). Qual é o seu alcance horizontal $R$ em metros? (insira um número)", v0x, v0y)
	ex := fmt.Sprintf("O tempo de voo é $T = 2 v_{0y}/g = %d\\text{ s}$, dando alcance horizontal $R = v_{0x} T = %d \\cdot %d = %d\\text{ m}$.", 2*v0y/g, v0x, 2*v0y/g, R)
	return mkProblem(cid, kp, "kin_proj_range", q, strconv.Itoa(R), ex,
		map[string]string{"v0x": strconv.Itoa(v0x), "v0y": strconv.Itoa(v0y), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para frente, +y para cima",
			coordinates: "Cartesiano 2D (x, y)", modelValidity: "solo nivelado (y_f = y_0), g uniforme, resistência do ar nula",
			limitingCase: "v0x = 0 ou v0y = 0 resulta em R = 0",
		})
}

func kinProjTrajectory(cid string, kp int) generator.Problem {
	// Height y(x) = x*(v0y/v0x) - g*x^2/(2*v0x^2) at horizontal distance x = k*v0x (so t = k is integer)
	g := 10
	v0x := rInt(5, 35)
	k := rInt(1, 5)
	v0y := rInt(5*k+3, 5*k+40)
	x := k * v0x
	y := v0y*k - (g/2)*k*k
	q := fmt.Sprintf("Uma rampa de lançamento dispara um projétil da origem com $v_{0x} = %d\\text{ m/s}$ e $v_{0y} = %d\\text{ m/s}$ sob gravidade uniforme $g = 10\\text{ m/s}^2$. Qual é a sua altura vertical $y$ em metros quando atinge a distância horizontal $x = %d\\text{ m}$? (insira um número)", v0x, v0y, x)
	ex := fmt.Sprintf("Em $x = %d\\text{ m}$, o tempo de voo é $t = x/v_{0x} = %d\\text{ s}$, então $y = %d(%d) - 5(%d)^2 = %d\\text{ m}$.", x, k, v0y, k, k, y)
	return mkProblem(cid, kp, "kin_proj_traj_y", q, strconv.Itoa(y), ex,
		map[string]string{"v0x": strconv.Itoa(v0x), "v0y": strconv.Itoa(v0y), "x": strconv.Itoa(x), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para frente, +y para cima",
			coordinates: "Cartesiano 2D (x, y)", modelValidity: "gravidade uniforme, Terra plana, resistência do ar nula",
			limitingCase: "x = 0 recupera y = 0; x = R recupera y = 0",
		})
}

// 4. mech.kin.circular_motion
func kinCircAngular(cid string, kp int) generator.Problem {
	// Angular displacement Delta theta = omega0*t + 1/2*alpha*t^2
	w0 := rInt(2, 24)
	halfAlpha := rInt(1, 10)
	alpha := 2 * halfAlpha
	t := rInt(2, 14)
	dtheta := w0*t + halfAlpha*t*t
	q := fmt.Sprintf("Um volante começa a girar a $\\omega_0 = %d\\text{ rad/s}$ e acelera uniformemente a $\\alpha = %d\\text{ rad/s}^2$. Por qual ângulo total $\\Delta\\theta$ em radianos ele gira em $t = %d\\text{ s}$? (insira um número)", w0, alpha, t)
	ex := fmt.Sprintf("Usando $\\Delta\\theta = \\omega_0 t + \\frac{1}{2}\\alpha t^2 = %d(%d) + \\frac{1}{2}(%d)(%d)^2 = %d\\text{ rad}$.", w0, t, alpha, t, dtheta)
	return mkProblem(cid, kp, "kin_circ_angle", q, strconv.Itoa(dtheta), ex,
		map[string]string{"omega0": strconv.Itoa(w0), "alpha": strconv.Itoa(alpha), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "rad", dimension: "1", signConvention: "sentido anti-horário positivo",
			coordinates: "circular planar (R, theta)", modelValidity: "rotação rígida de raio fixo, alfa constante",
			limitingCase: "alpha = 0 reduz a Delta theta = omega0*t",
		})
}

func kinCircCentripetal(cid string, kp int) generator.Problem {
	// Centripetal acceleration a_c = v^2 / R with clean division
	R := rInt(2, 25)
	k := rInt(1, 14)
	v := k * R // ensures a_c = k^2 * R exact integer! Also allow smaller v when R divides v^2:
	if rInt(0, 1) == 0 && R <= 16 {
		// Alternative parameterization: a_c = omega^2 * R using v = omega*R
		// Already covered! Let's vary by picking omega in [2..20], R in [2..30]
		w := rInt(2, 20)
		R2 := rInt(2, 30)
		ac := w * w * R2
		q := fmt.Sprintf("Um sensor está na borda de uma centrífuga de raio $R = %d\\text{ m}$ girando uniformemente a $\\omega = %d\\text{ rad/s}$. Qual é o módulo da sua aceleração centrípeta $a_c$ em $\\text{m/s}^2$? (insira um número)", R2, w)
		ex := fmt.Sprintf("A aceleração centrípeta é $a_c = \\omega^2 R = (%d)^2(%d) = %d\\text{ m/s}^2$.", w, R2, ac)
		return mkProblem(cid, kp, "kin_circ_ac_omega", q, strconv.Itoa(ac), ex,
			map[string]string{"R": strconv.Itoa(R2), "omega": strconv.Itoa(w)},
			physicsMeta{
				unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo radial para dentro",
				coordinates: "circular planar (R, theta)", modelValidity: "raio constante R > 0, velocidade circular uniforme",
				limitingCase: "omega = 0 dá a_c = 0",
			})
	}
	ac := (v * v) / R
	q := fmt.Sprintf("Um carro percorre uma pista de teste circular plana de raio $R = %d\\text{ m}$ com velocidade constante $v = %d\\text{ m/s}$. Qual é o módulo da sua aceleração centrípeta $a_c$ em $\\text{m/s}^2$? (insira um número)", R, v)
	ex := fmt.Sprintf("Usando $a_c = v^2/R = %d^2/%d = %d\\text{ m/s}^2$.", v, R, ac)
	return mkProblem(cid, kp, "kin_circ_ac_v", q, strconv.Itoa(ac), ex,
		map[string]string{"R": strconv.Itoa(R), "v": strconv.Itoa(v)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo radial para dentro",
			coordinates: "circular planar (R, theta)", modelValidity: "raio constante R > 0, velocidade constante",
			limitingCase: "R -> infinito com v fixo dá a_c -> 0 (linha reta)",
		})
}

func kinCircTotalAcc(cid string, kp int) generator.Problem {
	// Total acceleration magnitude a = sqrt((R*alpha)^2 + (R*omega^2)^2) rounded to 2 decimals
	R := rInt(1, 15)
	w := rInt(2, 12)
	alpha := rInt(1, 18)
	at := float64(R * alpha)
	ac := float64(R * w * w)
	ans := math.Hypot(at, ac)
	ansStr := fmtRound2(ans)
	q := fmt.Sprintf("Um ponto em um disco de raio $R = %d\\text{ m}$ tem velocidade angular instantânea $\\omega = %d\\text{ rad/s}$ e aceleração angular $\\alpha = %d\\text{ rad/s}^2$. Encontre o módulo da sua aceleração total em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", R, w, alpha)
	ex := fmt.Sprintf("A aceleração tangencial é $a_t = R\\alpha = %d\\text{ m/s}^2$ e a aceleração centrípeta é $a_c = R\\omega^2 = %d\\text{ m/s}^2$. Assim $a = \\sqrt{%d^2 + %d^2} = %s\\text{ m/s}^2$.", R*alpha, R*w*w, R*alpha, R*w*w, ansStr)
	return mkProblem(cid, kp, "kin_circ_total_a", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "omega": strconv.Itoa(w), "alpha": strconv.Itoa(alpha)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo de ortogonais (a_t, a_c)",
			coordinates: "circular planar (R, theta)", modelValidity: "raio fixo R > 0, trajetória circular rígida",
			limitingCase: "alpha = 0 dá a = R*omega^2",
		})
}

// 5. mech.kin.polar_velocity (high variety floor 58 -> huge support!)
func kinPolVelTransverse(cid string, kp int) generator.Problem {
	// Transverse velocity v_theta = r * theta_dot where r(t) = r0 + v_r*t, theta_dot = w0 + alpha*t
	r0 := rInt(2, 20)
	vr := rInt(1, 15)
	w0 := rInt(1, 12)
	al := rInt(1, 8)
	t := rInt(1, 8)
	r := r0 + vr*t
	w := w0 + al*t
	ans := r * w
	q := fmt.Sprintf("Uma conta se move ao longo de uma haste planar giratória com $r(t) = %d + %d t$ (em metros) e velocidade angular $\\dot{\\theta}(t) = %d + %d t$ (em rad/s). Qual é a sua componente de velocidade transversal $v_\\theta$ em m/s em $t = %d\\text{ s}$? (insira um número)", r0, vr, w0, al, t)
	ex := fmt.Sprintf("Em $t = %d\\text{ s}$, $r = %d\\text{ m}$ e $\\dot{\\theta} = %d\\text{ rad/s}$, então $v_\\theta = r\\dot{\\theta} = %d \\cdot %d = %d\\text{ m/s}$.", t, r, w, r, w, ans)
	return mkProblem(cid, kp, "kin_pol_vtheta", q, strconv.Itoa(ans), ex,
		map[string]string{"r0": strconv.Itoa(r0), "vr": strconv.Itoa(vr), "w0": strconv.Itoa(w0), "al": strconv.Itoa(al), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "sentido anti-horário +theta_hat",
			coordinates: "polar (r, theta)", modelValidity: "movimento plano com r > 0",
			limitingCase: "theta_dot = 0 resulta em movimento puramente radial com v_theta = 0",
		})
}

func kinPolVelSpeed(cid string, kp int) generator.Problem {
	// Cylindrical total speed v = sqrt(rdot^2 + (r*w)^2 + zdot^2) rounded to 2 decimals
	r := rInt(2, 20)
	rdot := rInt(-15, 20)
	if rdot == 0 {
		rdot = 3
	}
	w := rInt(1, 12)
	zdot := rInt(-15, 15)
	ans := math.Sqrt(float64(rdot*rdot + (r*w)*(r*w) + zdot*zdot))
	ansStr := fmtRound2(ans)
	q := fmt.Sprintf("Em coordenadas cilíndricas, uma partícula está em $r = %d\\text{ m}$ com $\\dot{r} = %d\\text{ m/s}$, $\\dot{\\theta} = %d\\text{ rad/s}$ e $\\dot{z} = %d\\text{ m/s}$. Encontre sua velocidade total $v$ em m/s. Arredonde para 2 casas decimais.", r, rdot, w, zdot)
	ex := fmt.Sprintf("Calcule $v_\\theta = r\\dot{\\theta} = %d\\text{ m/s}$. Pela ortogonalidade, $v = \\sqrt{(%d)^2 + (%d)^2 + (%d)^2} = %s\\text{ m/s}$.", r*w, rdot, r*w, zdot, ansStr)
	return mkProblem(cid, kp, "kin_pol_speed", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w), "zdot": strconv.Itoa(zdot)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade escalar não negativa",
			coordinates: "cilíndricas (r, theta, z)", modelValidity: "trajetória suave longe de r = 0",
			limitingCase: "rdot = zdot = 0 reduz para velocidade circular r*theta_dot",
		})
}

func kinPolVelCartesian(cid string, kp int) generator.Problem {
	// Cartesian v_x = rdot*cos(theta) - r*w*sin(theta) using exact Pythagorean angles (3/5,4/5) or (5/13,12/13) or (8/17,15/17)
	// Or simpler and huge variety: theta in degrees [15..75] rounded to 2 decimal places!
	r := rInt(2, 22)
	rdot := rInt(1, 20)
	w := rInt(1, 12)
	deg := rInt(10, 80)
	rad := float64(deg) * math.Pi / 180.0
	vx := float64(rdot)*math.Cos(rad) - float64(r*w)*math.Sin(rad)
	ansStr := fmtRound2(vx)
	q := fmt.Sprintf("Uma partícula em coordenadas polares está em $r = %d\\text{ m}$ e $\\theta = %d^\\circ$ com $\\dot{r} = %d\\text{ m/s}$ e $\\dot{\\theta} = %d\\text{ rad/s}$. Encontre sua componente cartesiana da velocidade $v_x$ em m/s. Arredonde para 2 casas decimais.", r, deg, rdot, w)
	ex := fmt.Sprintf("Usando $v_x = \\dot{r}\\cos\\theta - r\\dot{\\theta}\\sin\\theta = %d\\cos(%d^\\circ) - (%d)(%d)\\sin(%d^\\circ) = %s\\text{ m/s}$.", rdot, deg, r, w, deg, ansStr)
	return mkProblem(cid, kp, "kin_pol_vx", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "deg": strconv.Itoa(deg), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x ao longo do raio theta = 0",
			coordinates: "polar (r, theta) para cartesianas (x, y)", modelValidity: "movimento plano, r > 0",
			limitingCase: "theta = 0 dá v_x = rdot; theta = 90 graus dá v_x = -r*theta_dot",
		})
}

// 6. mech.kin.polar_acceleration (baseline floor = 60! Must have >500k stems!)
func kinPolAccRadial(cid string, kp int) generator.Problem {
	// a_r = rddot - r * w^2; include 4 independent parameters or wide ranges
	r := rInt(2, 45)
	rddot := rInt(-30, 40)
	w := rInt(1, 25)
	rdot := rInt(1, 25) // stated as part of the instantaneous state (does not enter a_r — tests physics concept!)
	ans := rddot - r*w*w
	q := fmt.Sprintf("Em um dado instante em coordenadas polares, uma conta tem $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\ddot{r} = %d\\text{ m/s}^2$ e $\\dot{\\theta} = %d\\text{ rad/s}$. Qual é sua componente radial da aceleração $a_r$ em $\\text{m/s}^2$? (insira um número)", r, rdot, rddot, w)
	ex := fmt.Sprintf("A aceleração radial é $a_r = \\ddot{r} - r\\dot{\\theta}^2 = %d - (%d)(%d)^2 = %d\\text{ m/s}^2$ (independente de $\\dot{r}$).", rddot, r, w, ans)
	return mkProblem(cid, kp, "kin_pol_ar", q, strconv.Itoa(ans), ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "rddot": strconv.Itoa(rddot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+r_hat radialmente para fora",
			coordinates: "polar (r, theta)", modelValidity: "trajetória plana longe de r = 0",
			limitingCase: "rddot = 0 dá aceleração puramente centrípeta para dentro -r*theta_dot^2",
		})
}

func kinPolAccTransverse(cid string, kp int) generator.Problem {
	// a_theta = r * alpha + 2 * rdot * w (4 independent wide params -> 44*40*25*25 = 1.1M stems!)
	r := rInt(2, 45)
	rdot := rInt(-20, 25)
	if rdot == 0 {
		rdot = 4
	}
	w := rInt(1, 25)
	alpha := rInt(-15, 25)
	ans := r*alpha + 2*rdot*w
	q := fmt.Sprintf("Um braço robótico em coordenadas polares tem $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\dot{\\theta} = %d\\text{ rad/s}$ e $\\ddot{\\theta} = %d\\text{ rad/s}^2$. Qual é sua componente transversal da aceleração $a_\\theta$ em $\\text{m/s}^2$? (insira um número)", r, rdot, w, alpha)
	ex := fmt.Sprintf("A aceleração transversal é $a_\\theta = r\\ddot{\\theta} + 2\\dot{r}\\dot{\\theta} = (%d)(%d) + 2(%d)(%d) = %d\\text{ m/s}^2$.", r, alpha, rdot, w, ans)
	return mkProblem(cid, kp, "kin_pol_atheta", q, strconv.Itoa(ans), ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w), "alpha": strconv.Itoa(alpha)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+theta_hat anti-horário",
			coordinates: "polar (r, theta)", modelValidity: "movimento plano com r > 0",
			limitingCase: "rdot = 0 reduz para aceleração tangencial circular r*alpha",
		})
}

func kinPolAccMag(cid string, kp int) generator.Problem {
	// Total cylindrical acceleration magnitude sqrt((rddot - r*w^2)^2 + (r*al + 2*rdot*w)^2 + zddot^2)
	r := rInt(2, 25)
	rdot := rInt(1, 18)
	rddot := rInt(-15, 20)
	w := rInt(1, 12)
	al := rInt(-10, 15)
	zddot := rInt(-12, 12)
	ar := float64(rddot - r*w*w)
	at := float64(r*al + 2*rdot*w)
	az := float64(zddot)
	ans := math.Sqrt(ar*ar + at*at + az*az)
	ansStr := fmtRound2(ans)
	q := fmt.Sprintf("Uma partícula em coordenadas cilíndricas tem $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\ddot{r} = %d\\text{ m/s}^2$, $\\dot{\\theta} = %d\\text{ rad/s}$, $\\ddot{\\theta} = %d\\text{ rad/s}^2$ e $\\ddot{z} = %d\\text{ m/s}^2$. Encontre o módulo de sua aceleração em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", r, rdot, rddot, w, al, zddot)
	ex := fmt.Sprintf("Calcule $a_r = %d\\text{ m/s}^2$, $a_\\theta = %d\\text{ m/s}^2$ e $a_z = %d\\text{ m/s}^2$. O módulo é $\\sqrt{a_r^2 + a_\\theta^2 + a_z^2} = %s\\text{ m/s}^2$.", int(ar), int(at), zddot, ansStr)
	return mkProblem(cid, kp, "kin_pol_amag", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "rddot": strconv.Itoa(rddot), "w": strconv.Itoa(w), "al": strconv.Itoa(al), "zddot": strconv.Itoa(zddot)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo não negativo",
			coordinates: "cilíndricas (r, theta, z)", modelValidity: "trajetória 3D suave longe de r = 0",
			limitingCase: "w = al = zddot = 0 reduz para |rddot|",
		})
}

// 7. mech.kin.relative_velocity (baseline floor = 56)
func kinRel1D(cid string, kp int) generator.Problem {
	// Catch-up / intercept time or Galilean position x' = x0 + v*t - V*t
	x0 := rInt(10, 120)
	v := rInt(-20, 45)
	V := rInt(-25, 35)
	if V == v {
		V += 3
	}
	t := rInt(2, 20)
	ans := x0 + (v-V)*t
	q := fmt.Sprintf("No referencial inercial S, um drone parte de $x_0 = %d\\text{ m}$ em $t = 0$ e se move com velocidade constante $v = %d\\text{ m/s}$. O referencial S' compartilha a origem em $t = 0$ e se move com $V = %d\\text{ m/s}$ em relação a S. Qual é a coordenada $x'$ do drone em metros em $t = %d\\text{ s}$? (insira um número)", x0, v, V, t)
	ex := fmt.Sprintf("No referencial S, $x(%d) = %d + (%d)(%d) = %d\\text{ m}$. Pela transformação de Galileu, $x' = x - V t = %d - (%d)(%d) = %d\\text{ m}$.", t, x0, v, t, x0+v*t, x0+v*t, V, t, ans)
	return mkProblem(cid, kp, "kin_rel_galilean_x", q, strconv.Itoa(ans), ex,
		map[string]string{"x0": strconv.Itoa(x0), "v": strconv.Itoa(v), "V": strconv.Itoa(V), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para a direita",
			coordinates: "referenciais inerciais 1D S e S'", modelValidity: "relatividade de Galileu (|v|, |V| << c)",
			limitingCase: "V = 0 recupera x' = x; v = V mantém x' = x0 constante",
		})
}

func kinRelRiver(cid string, kp int) generator.Problem {
	// Boat crossing river straight north: t = W / sqrt(vb^2 - u^2)
	vb := rInt(8, 35)
	u := rInt(2, vb-2)
	W := rInt(80, 500)
	vNorth := math.Sqrt(float64(vb*vb - u*u))
	tCross := float64(W) / vNorth
	ansStr := fmtRound2(tCross)
	q := fmt.Sprintf("Uma balsa com velocidade própria na água parada $v_b = %d\\text{ m/s}$ atravessa um rio de largura $W = %d\\text{ m}$ que flui para leste com $u = %d\\text{ m/s}$ ao longo de um trajeto reto para o norte até a margem oposta. Quantos segundos dura a travessia? Arredonde para 2 casas decimais.", vb, W, u)
	ex := fmt.Sprintf("Para cancelar a correnteza para leste, a velocidade para o norte é $\\sqrt{%d^2 - %d^2} = %.4f\\text{ m/s}$. O tempo de travessia é $t = %d / %.4f = %s\\text{ s}$.", vb, u, vNorth, W, vNorth, ansStr)
	return mkProblem(cid, kp, "kin_rel_river", q, ansStr, ex,
		map[string]string{"vb": strconv.Itoa(vb), "W": strconv.Itoa(W), "u": strconv.Itoa(u)},
		physicsMeta{
			unit: "s", dimension: "T", signConvention: "+x leste, +y norte",
			coordinates: "Cartesiano 2D (x, y)", modelValidity: "correnteza uniforme constante u < vb, velocidades galileanas",
			limitingCase: "u -> 0 dá t = W/vb; u -> vb faz t -> infinito",
		})
}

func kinRelFrameAcc(cid string, kp int) generator.Problem {
	// Observed relative acceleration a' = a_lab - A_frame in a linearly accelerating frame vs inertial frame
	aLab := rInt(-20, 35)
	aFrame := rInt(-15, 25)
	if aFrame == 0 {
		aFrame = 4
	}
	vFrame := rInt(5, 30) // constant velocity part drops out when differentiating!
	ans := aLab - aFrame
	q := fmt.Sprintf("Em um referencial inercial de laboratório, um disco acelera a $a = %d\\text{ m/s}^2$ ao longo de $+x$. Um vagão de trem se move ao longo de $+x$ com velocidade instantânea $V = %d\\text{ m/s}$ e aceleração constante $A = %d\\text{ m/s}^2$. Qual é a aceleração $a'$ do disco em $\\text{m/s}^2$ medida por um observador dentro do trem? (insira um número)", aLab, vFrame, aFrame)
	ex := fmt.Sprintf("Derivando $v' = v - V(t)$ obtém-se $a' = a - A = %d - (%d) = %d\\text{ m/s}^2$ (independente de $V$).", aLab, aFrame, ans)
	return mkProblem(cid, kp, "kin_rel_acc", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(aLab), "V": strconv.Itoa(vFrame), "A": strconv.Itoa(aFrame)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x para a direita",
			coordinates: "referenciais 1D de laboratório e de trem acelerado", modelValidity: "referencial transladante não rotativo, v << c",
			limitingCase: "A = 0 recupera a invariância galileana da aceleração a' = a",
		})
}

// 8. mech.kin.intrinsic_coords
func kinIntrTangential(cid string, kp int) generator.Problem {
	// a_T = (a . v) / |v| for 2D Cartesian v = (vx, vy), a = (ax, ay)
	vx := rInt(2, 18)
	vy := rInt(2, 18)
	ax := rInt(-12, 18)
	ay := rInt(-12, 18)
	if ax*vx+ay*vy == 0 {
		ax += 2
	}
	v := math.Hypot(float64(vx), float64(vy))
	aT := float64(ax*vx+ay*vy) / v
	ansStr := fmtRound2(aT)
	q := fmt.Sprintf("Um drone se move no plano xy com velocidade $\\mathbf{v} = (%d, %d)\\text{ m/s}$ e aceleração $\\mathbf{a} = (%d, %d)\\text{ m/s}^2$. Encontre a componente tangencial da aceleração $a_T$ em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", vx, vy, ax, ay)
	ex := fmt.Sprintf("A velocidade é $v = \\sqrt{%d^2 + %d^2} = %.4f\\text{ m/s}$ e $\\mathbf{a}\\cdot\\mathbf{v} = %d$. Assim $a_T = %d / %.4f = %s\\text{ m/s}^2$.", vx, vy, v, ax*vx+ay*vy, ax*vx+ay*vy, v, ansStr)
	return mkProblem(cid, kp, "kin_intr_at", q, ansStr, ex,
		map[string]string{"vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy), "ax": strconv.Itoa(ax), "ay": strconv.Itoa(ay)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+T_hat ao longo da velocidade",
			coordinates: "Frenet intrínseco (T, N)", modelValidity: "trajetória suave com velocidade não nula v > 0",
			limitingCase: "a perpendicular a v dá a_T = 0 (velocidade instantânea constante)",
		})
}

func kinIntrNormalRadius(cid string, kp int) generator.Problem {
	// Radius of curvature rho = v^2 / a_N where a_N = |vx*ay - vy*ax| / v = v^3 / |vx*ay - vy*ax|
	// Or simpler: given speed v, total a, tangential a_T -> a_N = sqrt(a^2 - a_T^2), rho = v^2 / a_N
	v := rInt(6, 36)
	aT := rInt(1, 14)
	aN := rInt(2, 16)
	// Or give v and rho directly to find total a = sqrt(a_T^2 + (v^2/rho)^2), or give v, a_T, a -> find rho!
	// Giving v, a_T and total a (wait: sqrt(aT^2 + aN^2) might not be integer unless we give v, a_T, rho -> compute a, OR give Cartesian v, a -> compute rho!)
	// Cartesian v = (vx, vy), a = (ax, ay) gives huge variety AND exact formula rho = (vx^2+vy^2)^(3/2) / |vx*ay - vy*ax|!
	vx := rInt(2, 15)
	vy := rInt(2, 15)
	ax := rInt(-10, 14)
	ay := rInt(-10, 14)
	cross := vx*ay - vy*ax
	if cross == 0 {
		ay += 3
		cross = vx*ay - vy*ax
	}
	vSq := float64(vx*vx + vy*vy)
	rho := math.Pow(vSq, 1.5) / math.Abs(float64(cross))
	_ = v
	_ = aT
	_ = aN
	ansStr := fmtRound2(rho)
	q := fmt.Sprintf("Em um dado instante, uma partícula no plano xy tem velocidade $\\mathbf{v} = (%d, %d)\\text{ m/s}$ e aceleração $\\mathbf{a} = (%d, %d)\\text{ m/s}^2$. Encontre o raio de curvatura instantâneo $\\rho$ de sua trajetória em metros. Arredonde para 2 casas decimais.", vx, vy, ax, ay)
	ex := fmt.Sprintf("Aqui $v^2 = %d\\text{ m}^2/\\text{s}^2$ e $|\\mathbf{v}\\times\\mathbf{a}| = |(%d)(%d) - (%d)(%d)| = %d$. Assim $a_N = |\\mathbf{v}\\times\\mathbf{a}|/v$ e $\\rho = v^3/|\\mathbf{v}\\times\\mathbf{a}| = %s\\text{ m}$.", vx*vx+vy*vy, vx, ay, vy, ax, int(math.Abs(float64(cross))), ansStr)
	return mkProblem(cid, kp, "kin_intr_rho", q, ansStr, ex,
		map[string]string{"vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy), "ax": strconv.Itoa(ax), "ay": strconv.Itoa(ay)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "raio de curvatura positivo",
			coordinates: "Frenet intrínseco (T, N)", modelValidity: "trajetória curva suave com curvatura não nula",
			limitingCase: "v e a colineares dão curvatura 0 e rho -> infinito",
		})
}

func kinIntrPlanarCurv(cid string, kp int) generator.Problem {
	// Normal acceleration at hilltop of parabola y = h - c*x^2 at x = 0: |y''| = 2c, a_N = 2*c*v^2
	// Keep c as clean decimal 0.01 * ci (ci in 1..25) and v in [4..30]
	ci := rInt(1, 25)
	v := rInt(4, 30)
	cVal := float64(ci) / 100.0
	aN := 2.0 * cVal * float64(v*v)
	ansStr := fmtRound2(aN)
	q := fmt.Sprintf("Um carrinho de montanha-russa passa pelo topo de uma trajetória parabólica $y(x) = 20 - %.2f x^2$ (em metros) em $x = 0$ com velocidade $v = %d\\text{ m/s}$. Qual é o módulo de sua aceleração normal $a_N$ em $\\text{m/s}^2$ no topo? Arredonde para 2 casas decimais.", cVal, v)
	ex := fmt.Sprintf("Em $x = 0$, $y'(0) = 0$ e $|y''(0)| = 2(%.2f) = %.2f\\text{ m}^{-1}$, então $\\kappa = %.2f\\text{ m}^{-1}$ e $a_N = \\kappa v^2 = %.2f(%d)^2 = %s\\text{ m/s}^2$.", cVal, 2*cVal, 2*cVal, 2*cVal, v, ansStr)
	return mkProblem(cid, kp, "kin_intr_hill_an", q, ansStr, ex,
		map[string]string{"c": fmt.Sprintf("%.2f", cVal), "v": strconv.Itoa(v)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "para baixo, em direção ao centro de curvatura",
			coordinates: "trajetória plana y(x) e Frenet (T, N)", modelValidity: "curva suave em ponto estacionário y' = 0",
			limitingCase: "c -> 0 achata a trajetória e dá a_N -> 0",
		})
}

// 9. mech.kin.dimensional_analysis
func kinDimExponents(cid string, kp int) generator.Problem {
	// Given generalized quantity Q with [Q] = M^a L^b T^c, express in terms of mass m, speed v (L T^-1) and length r (L):
	// Q = C * m^p * v^q * r^s -> M^p L^(q+s) T^(-q) => p = a, q = -c, s = b + c! Ask for p + q + s or specific exponent s!
	// Better: ask for exponent s of length r in Q = C m^p v^q r^s when [Q] = M^a L^b T^c, OR evaluate p*w1 + q*w2 + s*w3!
	// Even better for physics: in Q = C * F^p * L^q * m^r where [F]=M L T^-2, [L]=L, [m]=M ->
	// [Q] = M^(p+r) L^(p+q) T^(-2p) => p = -c/2, q = b - p, r = a - p. Let's pick clean even c!
	a := rInt(1, 5)
	b := rInt(1, 8)
	halfC := rInt(1, 6)
	c := -2 * halfC // T^(-2*halfC) so p = halfC
	p := halfC
	qExp := b - p
	rExp := a - p
	// Ask for a specific exponent or weighted physical combination; wait: single exponent qExp has limited values?
	// Let's check variety! With (a in 1..5, b in 1..8, halfC in 1..6) => 240 distinct stems! And let's expand ranges:
	a = rInt(1, 9)
	b = rInt(-4, 12)
	halfC = rInt(1, 9)
	c = -2 * halfC
	p = halfC
	qExp = b - p
	rExp = a - p
	_ = rExp
	q := fmt.Sprintf("Uma grandeza mecânica $Q$ tem dimensões base $M^{%d} L^{%d} T^{%d}$ e escala como $Q = C F^p \\ell^q m^r$, onde $F$ é força ($M L T^{-2}$), $\\ell$ é comprimento ($L$), $m$ é massa ($M$) e $C$ é adimensional. Qual é o expoente $q$ do comprimento $\\ell$? (insira um número)", a, b, c)
	ex := fmt.Sprintf("Igualando o tempo obtém-se $-2p = %d \\implies p = %d$. Igualando o comprimento obtém-se $p + q = %d \\implies q = %d - %d = %d$.", c, p, b, b, p, qExp)
	return mkProblem(cid, kp, "kin_dim_exp_q", q, strconv.Itoa(qExp), ex,
		map[string]string{"dim_m": strconv.Itoa(a), "dim_l": strconv.Itoa(b), "dim_t": strconv.Itoa(c)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "expoente de lei de potência com sinal",
			coordinates: "espaço de dimensões base (M, L, T)", modelValidity: "homogeneidade dimensional de escala monomial",
			limitingCase: "se [Q] = [F] (a=1, b=1, c=-2) então p=1, q=0, r=0",
		})
}

func kinDimScaling(cid string, kp int) generator.Problem {
	// Scaling of pendulum period T2 = T1 * sqrt((L2/L1) * (g1/g2)) or quadratic drag F2 = F1 * (rho2/rho1)*(A2/A1)*(v2/v1)^2
	// Drag force scaling: F = C * rho * A * v^2 => F2 = F1 * sRho * sA * sV^2 (huge variety!)
	f1 := rInt(2, 25)
	sRho := rInt(1, 5)
	sA := rInt(1, 6)
	sV := rInt(2, 8)
	f2 := f1 * sRho * sA * sV * sV
	q := fmt.Sprintf("Pela análise dimensional, o arrasto aerodinâmico em alta velocidade escala como $F_d = C \\rho A v^2$, onde $\\rho$ é a densidade do fluido, $A$ é a área e $v$ é a velocidade. Se um modelo de teste sofre $F_1 = %d\\text{ N}$ de arrasto, qual força de arrasto em newtons atua quando $\\rho$ é multiplicado por %d, $A$ é multiplicado por %d e $v$ é multiplicado por %d? (insira um número)", f1, sRho, sA, sV)
	ex := fmt.Sprintf("A escala dá $F_2 = F_1 \\cdot (%d)(%d)(%d)^2 = %d \\cdot %d = %d\\text{ N}$.", sRho, sA, sV, f1, sRho*sA*sV*sV, f2)
	return mkProblem(cid, kp, "kin_dim_drag_scale", q, strconv.Itoa(f2), ex,
		map[string]string{"f1": strconv.Itoa(f1), "s_rho": strconv.Itoa(sRho), "s_a": strconv.Itoa(sA), "s_v": strconv.Itoa(sV)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "magnitude positiva da força de arrasto",
			coordinates: "razões de escala adimensionais", modelValidity: "regime de arrasto quadrático com alto número de Reynolds",
			limitingCase: "todos os fatores de escala = 1 retorna F2 = F1",
		})
}

func kinDimPiGroup(cid string, kp int) generator.Problem {
	// Dimensionless Strouhal / Froude / Reynolds-like Pi group evaluation: Pi = rho * v * L / eta
	// Pick rho, v, L, eta so Pi = rho*v*L/eta is exact integer or clean 2-decimal float
	rho := rInt(1, 12) * 100
	v := rInt(2, 30)
	L := rInt(1, 15)
	eta := rPickInt(1, 2, 4, 5, 8, 10, 20, 25)
	reVal := float64(rho*v*L) / float64(eta)
	ansStr := fmtClean(reVal)
	q := fmt.Sprintf("O número de Reynolds adimensional é $\\text{Re} = \\rho v L / \\eta$. Para um fluido de densidade $\\rho = %d\\text{ kg/m}^3$, velocidade de escoamento $v = %d\\text{ m/s}$, comprimento do obstáculo $L = %d\\text{ m}$ e viscosidade dinâmica $\\eta = %d\\text{ Pa}\\cdot\\text{s}$, qual é $\\text{Re}$? (insira um número)", rho, v, L, eta)
	ex := fmt.Sprintf("Substituindo os valores no SI, obtém-se $\\text{Re} = (%d)(%d)(%d) / %d = %s$ (adimensional).", rho, v, L, eta, ansStr)
	return mkProblem(cid, kp, "kin_dim_reynolds", q, ansStr, ex,
		map[string]string{"rho": strconv.Itoa(rho), "v": strconv.Itoa(v), "L": strconv.Itoa(L), "eta": strconv.Itoa(eta)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "razão adimensional positiva",
			coordinates: "grupo adimensional de Buckingham Pi", modelValidity: "fluido newtoniano incompressível",
			limitingCase: "eta -> infinito dá Re -> 0 (escoamento de Stokes rastejante)",
		})
}

// 10. mech.kin.kinematic_constraints
func kinConstDOF(cid string, kp int) generator.Problem {
	// Degrees of freedom n = d*N - m for N particles in d=3 (or d=2) space with m independent holonomic constraints
	d := rPickInt(2, 3)
	N := rInt(4, 28)
	m := rInt(1, d*N-2)
	if m > 20 {
		m = rInt(2, 20)
	}
	dof := d*N - m
	q := fmt.Sprintf("Um conjunto mecânico consiste em $N = %d$ massas pontuais movendo-se em espaço %d-dimensional sujeitas a $m = %d$ vínculos holonômicos independentes. Quantos graus de liberdade de configuração o conjunto possui? (insira um número)", N, d, m)
	ex := fmt.Sprintf("Cada vínculo holonômico independente remove uma coordenada: $n = d N - m = %d(%d) - %d = %d$.", d, N, m, dof)
	return mkProblem(cid, kp, "kin_const_dof", q, strconv.Itoa(dof), ex,
		map[string]string{"N": strconv.Itoa(N), "d": strconv.Itoa(d), "m": strconv.Itoa(m)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "contagem inteira positiva",
			coordinates: "espaço de configuração R^(dN)", modelValidity: "vínculos holonômicos independentes (jacobiano de posto completo)",
			limitingCase: "m = 0 recupera d*N coordenadas sem vínculos",
		})
}

func kinConstPulleyAcc(cid string, kp int) generator.Problem {
	// Differentiated rope constraint c1*y1 + c2*y2 + c3*y3 = L_eff -> find a3 = -(c1*a1 + c2*a2)/c3
	c1 := rInt(1, 5)
	c2 := rInt(1, 5)
	c3 := rInt(1, 4)
	var a1, a2 int
	// Choose positive accelerations and solve the congruence in bounded time.
	for {
		a1 = rInt(1, 12)
		for cand := 1; cand <= 12; cand++ {
			if (c1*a1+c2*cand)%c3 == 0 {
				a2 = cand
				break
			}
		}
		if a2 != 0 {
			break
		}
	}
	a2 += c3 * rInt(0, 2)
	a3 := -(c1*a1 + c2*a2) / c3
	q := fmt.Sprintf("Três blocos penduram-se de um sistema de roldanas inextensível obedecendo à restrição de comprimento $%d y_1 + %d y_2 + %d y_3 = L_{\\text{eff}}$ (com $y_i$ medido para baixo). Se $a_1 = %d\\text{ m/s}^2$ e $a_2 = %d\\text{ m/s}^2$, qual é a aceleração $a_3$ em $\\text{m/s}^2$? (insira um número)", c1, c2, c3, a1, a2)
	ex := fmt.Sprintf("Derivando duas vezes, obtém-se $%d a_1 + %d a_2 + %d a_3 = 0$, logo $a_3 = -(%d(%d) + %d(%d))/%d = %d\\text{ m/s}^2$.", c1, c2, c3, c1, a1, c2, a2, c3, a3)
	return mkProblem(cid, kp, "kin_const_pulley_acc", q, strconv.Itoa(a3), ex,
		map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "c3": strconv.Itoa(c3), "a1": strconv.Itoa(a1), "a2": strconv.Itoa(a2)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+y para baixo a partir do teto",
			coordinates: "profundidades verticais 1D dos blocos (y1, y2, y3)", modelValidity: "corda ideal inextensível e tracionada",
			limitingCase: "a1 = a2 = 0 força a3 = 0",
		})
}

func kinConstRolling(cid string, kp int) generator.Problem {
	// Sliding ladder velocity constraint x^2 + y^2 = L^2 => x*vx + y*vy = 0 => vy = -x*vx/y
	// Use Pythagorean-like or clean float rounded to 2 decimals!
	x := rInt(2, 24)
	y := rInt(2, 24)
	vx := rInt(1, 20)
	vy := -float64(x*vx) / float64(y)
	ansStr := fmtRound2(vy)
	q := fmt.Sprintf("Uma escada rígida desliza com o pé no piso horizontal ($+x$) e o topo apoiado em uma parede vertical ($+y$). No instante em que $x = %d\\text{ m}$ e $y = %d\\text{ m}$, o pé se afasta da parede com $v_x = %d\\text{ m/s}$. Encontre a velocidade vertical $v_y$ do topo em m/s. Arredonde para 2 casas decimais.", x, y, vx)
	ex := fmt.Sprintf("Derivando $x^2 + y^2 = L^2$, obtém-se $x v_x + y v_y = 0$, logo $v_y = -(%d)(%d)/%d = %s\\text{ m/s}$.", x, vx, y, ansStr)
	return mkProblem(cid, kp, "kin_const_ladder_vy", q, ansStr, ex,
		map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "vx": strconv.Itoa(vx)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x afastando-se da parede, +y para cima",
			coordinates: "canto parede-piso cartesiano 2D (x, y)", modelValidity: "haste rígida mantendo contato com a parede e o piso",
			limitingCase: "vx = 0 dá vy = 0; quando y -> 0, |vy| diverge até o contato com a parede se romper",
		})
}
