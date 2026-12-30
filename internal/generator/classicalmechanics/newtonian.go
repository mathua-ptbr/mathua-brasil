package classicalmechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 11. mech.newt.first_law
func newtFirstForceFree(cid string, kp int) generator.Problem {
	// Force-free drift in inertial frame: x(t) = x0 + vx*t (with given y0, vy for 2D distance from origin or x-coord)
	x0 := rInt(-25, 25)
	vx := rNonZero(-18, 22)
	t := rInt(3, 25)
	xf := x0 + vx*t
	q := fmt.Sprintf("Uma sonda espacial experimenta força externa resultante nula em um referencial inercial. Em $t = 0$ ela está em $x_0 = %d\\text{ m}$ movendo-se com velocidade constante $v_x = %d\\text{ m/s}$. Qual é a sua posição $x$ em metros em $t = %d\\text{ s}$? (insira um número)", x0, vx, t)
	ex := fmt.Sprintf("Pela primeira lei de Newton, força resultante nula mantém a velocidade constante, logo $x(%d) = %d + (%d)(%d) = %d\\text{ m}$.", t, x0, vx, t, xf)
	return mkProblem(cid, kp, "newt_first_drift", q, strconv.Itoa(xf), ex,
		map[string]string{"x0": strconv.Itoa(x0), "vx": strconv.Itoa(vx), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para a direita",
			coordinates: "cartesiano inercial 1D (x)", modelValidity: "referencial inercial, força externa resultante nula",
			limitingCase: "vx = 0 mantém a sonda em repouso em x0 para sempre",
		})
}

func newtFirstEquilibrant(cid string, kp int) generator.Problem {
	// Equilibrant force magnitude balancing two 2D forces F1=(fx1, fy1), F2=(fx2, fy2)
	fx1 := rInt(-25, 25)
	fy1 := rInt(-25, 25)
	fx2 := rInt(-25, 25)
	fy2 := rInt(-25, 25)
	if fx1+fx2 == 0 && fy1+fy2 == 0 {
		fx2 += 5
	}
	exF := -(fx1 + fx2)
	eyF := -(fy1 + fy2)
	mag := math.Hypot(float64(exF), float64(eyF))
	ansStr := fmtRound2(mag)
	q := fmt.Sprintf("Duas forças horizontais $\\mathbf{F}_1 = (%d, %d)\\text{ N}$ e $\\mathbf{F}_2 = (%d, %d)\\text{ N}$ atuam sobre um disco que se move com velocidade constante em gelo sem atrito. Encontre a magnitude em newtons da terceira força de equilíbrio $\\mathbf{F}_3$ necessária para o equilíbrio de translação. Arredonde para 2 casas decimais.", fx1, fy1, fx2, fy2)
	ex := fmt.Sprintf("O equilíbrio exige $\\mathbf{F}_3 = -(\\mathbf{F}_1 + \\mathbf{F}_2) = (%d, %d)\\text{ N}$, cuja magnitude é $\\sqrt{(%d)^2 + (%d)^2} = %s\\text{ N}$.", exF, eyF, exF, eyF, ansStr)
	return mkProblem(cid, kp, "newt_first_equilibrant", q, ansStr, ex,
		map[string]string{"fx1": strconv.Itoa(fx1), "fy1": strconv.Itoa(fy1), "fx2": strconv.Itoa(fx2), "fy2": strconv.Itoa(fy2)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+x leste, +y norte",
			coordinates: "Cartesiano inercial 2D (x, y)", modelValidity: "referencial inercial, equilíbrio de translação soma F = 0",
			limitingCase: "F1 = -F2 resulta em F3 = 0",
		})
}

func newtFirstSteadyCruise(cid string, kp int) generator.Problem {
	// Drone cruising at constant velocity against weight m*g and horizontal drag Fd -> thrust magnitude sqrt(Fd^2 + (m*g)^2)
	m := rInt(2, 30)
	fd := rInt(5, 85)
	v := rInt(4, 28) // cruising speed (does not alter equilibrium force!)
	g := 10
	w := m * g
	mag := math.Hypot(float64(fd), float64(w))
	ansStr := fmtRound2(mag)
	q := fmt.Sprintf("Um drone de carga de massa $m = %d\\text{ kg}$ voa horizontalmente a velocidade constante $v = %d\\text{ m/s}$ ($g = 10\\text{ m/s}^2$) contra uma resistência do ar horizontal de $F_d = %d\\text{ N}$. Encontre o módulo do empuxo total dos rotores em newtons. Arredonde para 2 casas decimais.", m, v, fd)
	ex := fmt.Sprintf("A velocidade constante, a força resultante é nula, então $T_x = %d\\text{ N}$ e $T_y = mg = %d\\text{ N}$. O módulo do empuxo é $\\sqrt{%d^2 + %d^2} = %s\\text{ N}$.", fd, w, fd, w, ansStr)
	return mkProblem(cid, kp, "newt_first_cruise", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v": strconv.Itoa(v), "fd": strconv.Itoa(fd), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+x para frente, +y para cima",
			coordinates: "Cartesiano inercial 2D (x, y)", modelValidity: "velocidade constante em referencial inercial, g uniforme",
			limitingCase: "Fd -> 0 deixa empuxo de pairar puramente vertical T = mg",
		})
}

// 12. mech.newt.second_law (baseline floor = 59 -> huge support!)
func newtSecondVectorAcc(cid string, kp int) generator.Problem {
	// 2D acceleration magnitude from two forces F1=(fx1,fy1) and F2=(fx2,fy2) on mass m
	m := rInt(2, 25)
	fx1 := rInt(-30, 40)
	fy1 := rInt(-30, 40)
	fx2 := rInt(-30, 40)
	fy2 := rInt(-30, 40)
	if fx1+fx2 == 0 && fy1+fy2 == 0 {
		fx1 += 6
	}
	fx := float64(fx1 + fx2)
	fy := float64(fy1 + fy2)
	acc := math.Hypot(fx, fy) / float64(m)
	ansStr := fmtRound2(acc)
	q := fmt.Sprintf("Duas forças horizontais $\\mathbf{F}_1 = (%d, %d)\\text{ N}$ e $\\mathbf{F}_2 = (%d, %d)\\text{ N}$ atuam sobre um bloco de massa $m = %d\\text{ kg}$ em um plano sem atrito. Encontre o módulo de sua aceleração em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", fx1, fy1, fx2, fy2, m)
	ex := fmt.Sprintf("A força resultante é $\\mathbf{F}_{\\text{net}} = (%d, %d)\\text{ N}$ com módulo $\\sqrt{(%d)^2 + (%d)^2}$. Dividindo por $m = %d\\text{ kg}$ obtém-se $a = %s\\text{ m/s}^2$.", fx1+fx2, fy1+fy2, fx1+fx2, fy1+fy2, m, ansStr)
	return mkProblem(cid, kp, "newt_second_vec_acc", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "fx1": strconv.Itoa(fx1), "fy1": strconv.Itoa(fy1), "fx2": strconv.Itoa(fx2), "fy2": strconv.Itoa(fy2)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo da aceleração não negativo",
			coordinates: "Cartesiano inercial 2D (x, y)", modelValidity: "massa constante, referencial inercial, v << c",
			limitingCase: "F1 + F2 = 0 resulta em a = 0",
		})
}

func newtSecondTimeVarying(cid string, kp int) generator.Problem {
	// Sled starts with v0 under F(t) = c*t + f0 -> find velocity v(t) = v0 + (c*t^2/2 + f0*t)/m
	m := rInt(2, 20)
	v0 := rInt(0, 25)
	c := rInt(1, 24)
	f0 := rInt(1, 35)
	t := rInt(2, 16)
	v := float64(v0) + (0.5*float64(c*t*t)+float64(f0*t))/float64(m)
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Um trenó de massa $m = %d\\text{ kg}$ se move em uma pista sem atrito com velocidade inicial $v_0 = %d\\text{ m/s}$ em $t = 0$. Uma força horizontal $F_x(t) = %d t + %d$ (em newtons, $t$ em segundos) o empurra para frente. Encontre sua velocidade $v_x$ em m/s em $t = %d\\text{ s}$. Arredonde para 2 casas decimais.", m, v0, c, f0, t)
	ex := fmt.Sprintf("Integrando $a_x(t) = F_x(t)/m$ de 0 a %d obtém-se $\\Delta v = (\\frac{1}{2}(%d)(%d)^2 + %d(%d))/%d$, então $v_x(%d) = %s\\text{ m/s}$.", t, c, t, f0, t, m, t, ansStr)
	return mkProblem(cid, kp, "newt_second_time_v", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "v0": strconv.Itoa(v0), "c": strconv.Itoa(c), "f0": strconv.Itoa(f0), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x para frente",
			coordinates: "cartesiano inercial 1D (x)", modelValidity: "massa constante, força dependente do tempo, v << c",
			limitingCase: "c = 0 recupera aceleração constante v0 + (f0/m)*t",
		})
}

func newtSecondElevator(cid string, kp int) generator.Problem {
	// Apparent weight N = m*(g + ay) with g = 10, m in [20..120], ay in [-8..12] excluding 0
	m := rInt(20, 120)
	ay := rNonZero(-8, 12)
	g := 10
	N := m * (g + ay)
	q := fmt.Sprintf("Um passageiro de massa $m = %d\\text{ kg}$ está sobre uma balança dentro de um elevador que acelera verticalmente a $a_y = %d\\text{ m/s}^2$ (positivo para cima, $g = 10\\text{ m/s}^2$). Qual força normal em newtons a balança indica? (insira um número)", m, ay)
	ex := fmt.Sprintf("Aplicando $N - mg = m a_y$ obtém-se $N = m(g + a_y) = %d(10 + (%d)) = %d\\text{ N}$.", m, ay, N)
	return mkProblem(cid, kp, "newt_second_elevator", q, strconv.Itoa(N), ex,
		map[string]string{"m": strconv.Itoa(m), "ay": strconv.Itoa(ay), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+y para cima",
			coordinates: "Eixo inercial vertical 1D (y)", modelValidity: "ay > -g então o passageiro permanece em contato com a balança",
			limitingCase: "ay = -g (queda livre) resulta em N = 0; ay = 0 resulta em N = mg",
		})
}

// 13. mech.newt.third_law
func newtThirdCoupledBlocks(cid string, kp int) generator.Problem {
	// Three blocks m1, m2, m3 pushed on frictionless floor by force F on m1 -> contact force between m2 and m3 is m3*F/(m1+m2+m3)
	m1 := rInt(2, 16)
	m2 := rInt(2, 16)
	m3 := rInt(2, 18)
	M := m1 + m2 + m3
	a := rInt(2, 15)
	F := M * a
	f23 := m3 * a
	q := fmt.Sprintf("Três blocos de massas $m_1 = %d\\text{ kg}$, $m_2 = %d\\text{ kg}$ e $m_3 = %d\\text{ kg}$ estão em contato em fila sobre um piso horizontal sem atrito. Uma força horizontal $F = %d\\text{ N}$ é aplicada à face esquerda de $m_1$. Qual é o módulo da força de contato em newtons exercida por $m_3$ de volta sobre $m_2$? (insira um número)", m1, m2, m3, F)
	ex := fmt.Sprintf("A aceleração comum é $a = F/(m_1 + m_2 + m_3) = %d/%d = %d\\text{ m/s}^2$. O bloco 3 requer força de contato para frente $F_{23} = m_3 a = %d(%d) = %d\\text{ N}$, e pela terceira lei de Newton $m_3$ empurra de volta $m_2$ com %d N.", F, M, a, m3, a, f23, f23)
	return mkProblem(cid, kp, "newt_third_contact", q, strconv.Itoa(f23), ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "m3": strconv.Itoa(m3), "F": strconv.Itoa(F)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "módulo da força mútua de ação e reação",
			coordinates: "Cartesiano horizontal 1D (x)", modelValidity: "blocos rígidos em contato, atrito nulo com o piso",
			limitingCase: "m3 -> 0 resulta em F23 -> 0",
		})
}

func newtThirdRecoilAcc(cid string, kp int) generator.Problem {
	// Two isolated bodies m1 and m2 push off each other; m1 accelerates at a1 -> |a2| = m1*a1/m2
	m1 := rInt(3, 40)
	m2 := rInt(3, 40)
	if m1 == m2 {
		m2 += 3
	}
	a1 := rInt(2, 24)
	a2 := float64(m1*a1) / float64(m2)
	ansStr := fmtRound2(a2)
	q := fmt.Sprintf("No espaço profundo, um astronauta de massa $m_1 = %d\\text{ kg}$ se empurra a partir de um satélite de massa $m_2 = %d\\text{ kg}$ e acelera para longe a $a_1 = %d\\text{ m/s}^2$. Encontre o módulo da aceleração de recuo do satélite $a_2$ em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m1, m2, a1)
	ex := fmt.Sprintf("Pela terceira lei de Newton, ambos os corpos experimentam força de mesmo módulo $F = m_1 a_1 = %d\\text{ N}$, então $a_2 = F/m_2 = %d/%d = %s\\text{ m/s}^2$.", m1*a1, m1*a1, m2, ansStr)
	return mkProblem(cid, kp, "newt_third_recoil", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "a1": strconv.Itoa(a1)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo oposto à aceleração do astronauta",
			coordinates: "Eixo inercial de separação 1D", modelValidity: "interação mútua de contato entre dois corpos isolados",
			limitingCase: "m2 >> m1 resulta em a2 -> 0",
		})
}

func newtThirdStackedNormal(cid string, kp int) generator.Problem {
	// Two stacked crates mTop on mBot in an upward-accelerating lift at a_y -> force bottom crate exerts on floor = (mTop+mBot)*(g+ay)
	mTop := rInt(3, 35)
	mBot := rInt(4, 45)
	ay := rInt(1, 10)
	g := 10
	ans := (mTop + mBot) * (g + ay)
	q := fmt.Sprintf("Um engradado de massa $m_1 = %d\\text{ kg}$ está sobre um engradado inferior de massa $m_2 = %d\\text{ kg}$ no piso de um elevador de carga que acelera para cima a $a_y = %d\\text{ m/s}^2$ ($g = 10\\text{ m/s}^2$). Qual força normal para baixo em newtons o engradado inferior exerce sobre o piso do elevador? (insira um número)", mTop, mBot, ay)
	ex := fmt.Sprintf("O piso do elevador empurra para cima a pilha de dois engradados com $N = (m_1 + m_2)(g + a_y) = (%d + %d)(10 + %d) = %d\\text{ N}$. Pela terceira lei de Newton, o engradado inferior empurra para baixo o piso com %d N.", mTop, mBot, ay, ans, ans)
	return mkProblem(cid, kp, "newt_third_stacked", q, strconv.Itoa(ans), ex,
		map[string]string{"m1": strconv.Itoa(mTop), "m2": strconv.Itoa(mBot), "ay": strconv.Itoa(ay), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "módulo da força normal para baixo no piso",
			coordinates: "Eixo inercial vertical 1D (y)", modelValidity: "caixotes empilhados rígidos, gravidade uniforme",
			limitingCase: "ay = 0 recupera o peso total estático (m1 + m2)*g",
		})
}

// 14. mech.newt.free_body (baseline floor = 57 -> high variety!)
func newtFBDIncline(cid string, kp int) generator.Problem {
	// Block of mass m on frictionless ramp of angle deg (15..70) pulled up ramp by tension T -> a_up = (T - m*g*sin(deg))/m
	m := rInt(2, 30)
	deg := rInt(15, 70)
	T := rInt(20, 350)
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	aUp := (float64(T) - float64(m)*g*math.Sin(rad)) / float64(m)
	ansStr := fmtRound2(aUp)
	q := fmt.Sprintf("Um caixote de massa $m = %d\\text{ kg}$ repousa sobre uma rampa sem atrito inclinada de $\\theta = %d^\\circ$ acima da horizontal ($g = 10\\text{ m/s}^2$). Um guincho puxa reto para cima ao longo da rampa com tração $T = %d\\text{ N}$. Encontre a aceleração do caixote rampa acima em $\\text{m/s}^2$ (negativa se acelerar rampa abaixo). Arredonde para 2 casas decimais.", m, deg, T)
	ex := fmt.Sprintf("Decompondo o peso paralelamente à rampa, obtém-se $W_\\parallel = mg\\sin(%d^\\circ)$. Assim, $a = (%d - %d(10)\\sin(%d^\\circ))/%d = %s\\text{ m/s}^2$.", deg, T, m, deg, m, ansStr)
	return mkProblem(cid, kp, "newt_fbd_incline", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "T": strconv.Itoa(T), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x rampa acima",
			coordinates: "eixos da rampa rotacionados (paralelo, perpendicular)", modelValidity: "plano inclinado rígido sem atrito, gravidade uniforme",
			limitingCase: "T = 0 dá a = -g*sin(theta); theta -> 0 dá a = T/m",
		})
}

func newtFBDAngledPull(cid string, kp int) generator.Problem {
	// Normal force N = m*g - F*sin(phi) on horizontal floor (ensure no lift-off: F*sin(phi) < m*g)
	m := rInt(8, 45)
	deg := rInt(15, 70)
	g := 10.0
	maxF := int(float64(m)*g*0.85) - 2
	if maxF < 15 {
		maxF = 15
	}
	F := rInt(10, maxF)
	rad := float64(deg) * math.Pi / 180.0
	N := float64(m)*g - float64(F)*math.Sin(rad)
	ansStr := fmtRound2(N)
	q := fmt.Sprintf("Um trenó de massa $m = %d\\text{ kg}$ desliza ao longo de um piso nivelado ($g = 10\\text{ m/s}^2$) enquanto é puxado por uma corda com tração $F = %d\\text{ N}$ inclinada de $\\phi = %d^\\circ$ acima da horizontal. Encontre a força normal $N$ em newtons exercida pelo piso. Arredonde para 2 casas decimais.", m, F, deg)
	ex := fmt.Sprintf("O equilíbrio vertical dá $N + F\\sin\\phi = mg$, então $N = %d(10) - %d\\sin(%d^\\circ) = %s\\text{ N}$.", m, F, deg, ansStr)
	return mkProblem(cid, kp, "newt_fbd_angled_n", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "F": strconv.Itoa(F), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+y verticalmente para cima",
			coordinates: "2D cartesiano (x horizontal, y vertical)", modelValidity: "F sin(phi) <= mg, então o trenó permanece em contato com o piso",
			limitingCase: "phi = 0 recupera N = mg",
		})
}

func newtFBDTwoCable(cid string, kp int) generator.Problem {
	// Symmetric V-cables each at angle deg above horizontal supporting mass m -> T = m*g / (2*sin(deg))
	m := rInt(4, 80)
	deg := rInt(15, 78)
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	T := float64(m) * g / (2.0 * math.Sin(rad))
	ansStr := fmtRound2(T)
	q := fmt.Sprintf("Um semáforo de massa $m = %d\\text{ kg}$ pende em repouso de dois cabos simétricos, cada um inclinado de $\\theta = %d^\\circ$ acima da horizontal ($g = 10\\text{ m/s}^2$). Encontre a tração $T$ em cada cabo em newtons. Arredonde para 2 casas decimais.", m, deg)
	ex := fmt.Sprintf("Por simetria, ambos os cabos suportam tração igual $T$, e o equilíbrio vertical $2 T\\sin(%d^\\circ) = mg$ dá $T = %d/(2\\sin(%d^\\circ)) = %s\\text{ N}$.", deg, m*10, deg, ansStr)
	return mkProblem(cid, kp, "newt_fbd_two_cable", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "módulo da tração positiva no cabo",
			coordinates: "2D cartesiano (x horizontal, y vertical)", modelValidity: "equilíbrio estático, cabos sem massa, 0 < theta <= 90 graus",
			limitingCase: "theta = 90 graus dá T = mg/2; theta -> 0 faz T -> infinito",
		})
}

// 15. mech.newt.static_kinetic_friction (baseline floor = 57)
func newtFricStaticThresh(cid string, kp int) generator.Problem {
	// Block of mass m on level floor with mu_s (0.20..0.75) and applied horizontal force F -> actual static friction if F <= mu_s*mg, OR ask max force to start motion on ramp!
	// Better: ask minimum horizontal force F_min = mu_s*m*g / (cos(phi) + mu_s*sin(phi)) OR maximum static friction on incline with angle deg!
	// Let's do: block on incline at angle deg (10..55), mass m (3..40), mu_s (0.20..0.85) -> maximum static friction f_s,max = mu_s * m * g * cos(deg) (huge variety!)
	m := rInt(3, 40)
	deg := rInt(10, 55)
	musInt := rInt(20, 85)
	mus := float64(musInt) / 100.0
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	fsMax := mus * float64(m) * g * math.Cos(rad)
	ansStr := fmtRound2(fsMax)
	q := fmt.Sprintf("Um caixote de madeira de massa $m = %d\\text{ kg}$ está sobre uma rampa rugosa inclinada de $\\theta = %d^\\circ$ acima da horizontal com coeficiente de atrito estático $\\mu_s = %.2f$ ($g = 10\\text{ m/s}^2$). Encontre a força de atrito estático máxima $f_{s,\\max}$ em newtons que a rampa pode exercer. Arredonde para 2 casas decimais.", m, deg, mus)
	ex := fmt.Sprintf("A força normal é $N = mg\\cos(%d^\\circ)$, então $f_{s,\\max} = \\mu_s N = %.2f(%d)(10)\\cos(%d^\\circ) = %s\\text{ N}$.", deg, mus, m, deg, ansStr)
	return mkProblem(cid, kp, "newt_fric_static_max", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "mu_s": fmt.Sprintf("%.2f", mus), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "módulo ao longo da superfície da rampa",
			coordinates: "eixos da rampa rotacionados (paralelo, perpendicular)", modelValidity: "modelo de atrito seco estático de Coulomb, gravidade uniforme",
			limitingCase: "theta = 0 recupera f_{s,max} = mu_s*m*g; theta -> 90 graus dá 0",
		})
}

func newtFricKineticSlide(cid string, kp int) generator.Problem {
	// Sliding down rough incline: a = g*(sin(deg) - mu_k*cos(deg)) ensuring sin(deg) > mu_k*cos(deg)
	deg := rInt(25, 65)
	rad := float64(deg) * math.Pi / 180.0
	maxMuk := int(math.Floor(math.Tan(rad)*100)) - 8
	if maxMuk > 65 {
		maxMuk = 65
	}
	if maxMuk < 12 {
		maxMuk = 12
	}
	mukInt := rInt(10, maxMuk)
	muk := float64(mukInt) / 100.0
	m := rInt(2, 35) // stated in prompt; cancels out of a!
	g := 10.0
	acc := g * (math.Sin(rad) - muk*math.Cos(rad))
	ansStr := fmtRound2(acc)
	q := fmt.Sprintf("Um bloco de massa $m = %d\\text{ kg}$ desliza para baixo ao longo de uma rampa rugosa inclinada de $\\theta = %d^\\circ$ com coeficiente de atrito cinético $\\mu_k = %.2f$ ($g = 10\\text{ m/s}^2$). Encontre sua aceleração para baixo ao longo da rampa em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m, deg, muk)
	ex := fmt.Sprintf("Ao longo da rampa, $ma = mg\\sin\\theta - \\mu_k mg\\cos\\theta$, então a massa se cancela e $a = 10(\\sin(%d^\\circ) - %.2f\\cos(%d^\\circ)) = %s\\text{ m/s}^2$.", deg, muk, deg, ansStr)
	return mkProblem(cid, kp, "newt_fric_incline_a", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "mu_k": fmt.Sprintf("%.2f", muk), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x rampa abaixo",
			coordinates: "eixos da rampa rotacionados (paralelo, perpendicular)", modelValidity: "deslizamento cinético (tan theta > mu_k), atrito seco de Coulomb",
			limitingCase: "mu_k = 0 recupera sem atrito a = g*sin(theta)",
		})
}

func newtFricBrakingStack(cid string, kp int) generator.Problem {
	// Stopping distance d = v0^2 / (2 * mu_k * g) on level road
	v0 := rInt(8, 42)
	mukInt := rInt(15, 85)
	muk := float64(mukInt) / 100.0
	g := 10.0
	d := float64(v0*v0) / (2.0 * muk * g)
	ansStr := fmtRound2(d)
	q := fmt.Sprintf("Um veículo viajando a $v_0 = %d\\text{ m/s}$ em uma estrada de asfalto nivelada trava as rodas e derrapa até parar com coeficiente de atrito cinético $\\mu_k = %.2f$ ($g = 10\\text{ m/s}^2$). Encontre a distância de parada em metros. Arredonde para 2 casas decimais.", v0, muk)
	ex := fmt.Sprintf("O atrito cinético causa desaceleração $a = -\\mu_k g = -%.2f\\text{ m/s}^2$. De $0 = v_0^2 + 2 a d$, $d = %d^2 / (2(%.2f)(10)) = %s\\text{ m}$.", muk*g, v0, muk, ansStr)
	return mkProblem(cid, kp, "newt_fric_brake_d", q, ansStr, ex,
		map[string]string{"v0": strconv.Itoa(v0), "mu_k": fmt.Sprintf("%.2f", muk), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "distância de parada positiva",
			coordinates: "estrada horizontal 1D (x)", modelValidity: "atrito cinético seco constante, estrada plana, sem resistência do ar",
			limitingCase: "v0 = 0 dá d = 0; dobrar v0 quadruplica d",
		})
}

// 16. mech.newt.fluid_drag (baseline floor = 55)
func newtDragLinear(cid string, kp int) generator.Problem {
	// Linear drag vertical velocity v(t) = (m*g/b)*(1 - exp(-b*t/m))
	m := rInt(2, 24)
	b := rInt(1, 18)
	t := rInt(1, 12)
	g := 10.0
	vt := float64(m) * g / float64(b)
	v := vt * (1.0 - math.Exp(-float64(b*t)/float64(m)))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Uma esfera de massa $m = %d\\text{ kg}$ é solta do repouso em um fluido viscoso ($g = 10\\text{ m/s}^2$) com arrasto linear $F_d = b v$, onde $b = %d\\text{ kg/s}$. Encontre sua velocidade descendente em m/s em $t = %d\\text{ s}$. Arredonde para 2 casas decimais.", m, b, t)
	ex := fmt.Sprintf("A velocidade terminal é $v_t = mg/b = %.4f\\text{ m/s}$ e o tempo de relaxação é $\\tau = m/b = %.4f\\text{ s}$. Assim, $v(%d) = v_t(1 - e^{-%d/\\tau}) = %s\\text{ m/s}$.", vt, float64(m)/float64(b), t, t, ansStr)
	return mkProblem(cid, kp, "newt_drag_linear_v", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "b": strconv.Itoa(b), "t": strconv.Itoa(t), "g": "10"},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+y para baixo",
			coordinates: "Eixo vertical 1D (y)", modelValidity: "arrasto de Stokes linear de baixo número de Reynolds, fluido uniforme",
			limitingCase: "t -> infinito tende a v_t = mg/b; t << tau dá v aprox g*t",
		})
}

func newtDragQuadratic(cid string, kp int) generator.Problem {
	// Quadratic drag terminal speed v_t = sqrt(m*g/c)
	m := rInt(2, 95)
	ci := rInt(2, 65) // c = ci * 0.01 in [0.02..0.65] kg/m
	cVal := float64(ci) / 100.0
	g := 10.0
	vt := math.Sqrt(float64(m) * g / cVal)
	ansStr := fmtRound2(vt)
	q := fmt.Sprintf("Um instrumento meteorológico de massa $m = %d\\text{ kg}$ cai pelo ar ($g = 10\\text{ m/s}^2$) sob arrasto quadrático $F_d = c v^2$ com $c = %.2f\\text{ kg/m}$. Encontre sua velocidade terminal $v_t$ em m/s. Arredonde para 2 casas decimais.", m, cVal)
	ex := fmt.Sprintf("Na velocidade terminal, $c v_t^2 = mg$, então $v_t = \\sqrt{(%d)(10)/%.2f} = %s\\text{ m/s}$.", m, cVal, ansStr)
	return mkProblem(cid, kp, "newt_drag_quad_vt", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "c": fmt.Sprintf("%.2f", cVal), "g": "10"},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+y para baixo",
			coordinates: "Eixo vertical 1D (y)", modelValidity: "arrasto quadrático de alto número de Reynolds, densidade do ar uniforme",
			limitingCase: "c -> 0 dá v_t -> infinito (queda livre no vácuo)",
		})
}

func newtDragInstantAcc(cid string, kp int) generator.Problem {
	// Instantaneous downward acceleration under quadratic drag: a = g - (c/m)*v^2
	m := rInt(4, 35)
	ci := rInt(1, 20)
	cVal := float64(ci) / 100.0
	v := rInt(3, 25)
	g := 10.0
	a := g - (cVal/float64(m))*float64(v*v)
	ansStr := fmtRound2(a)
	q := fmt.Sprintf("Uma carga em queda de massa $m = %d\\text{ kg}$ sofre arrasto quadrático do ar $F_d = c v^2$ com $c = %.2f\\text{ kg/m}$ ($g = 10\\text{ m/s}^2$). No instante em que sua velocidade descendente é $v = %d\\text{ m/s}$, encontre sua aceleração descendente $a_y$ em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m, cVal, v)
	ex := fmt.Sprintf("Pela segunda lei de Newton, $a_y = g - (c/m)v^2 = 10 - (%.2f/%d)(%d)^2 = %s\\text{ m/s}^2$.", cVal, m, v, ansStr)
	return mkProblem(cid, kp, "newt_drag_inst_a", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "c": fmt.Sprintf("%.2f", cVal), "v": strconv.Itoa(v), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+y para baixo",
			coordinates: "Eixo vertical 1D (y)", modelValidity: "movimento descendente sob arrasto quadrático, g uniforme",
			limitingCase: "v = 0 dá a_y = g; v = v_t dá a_y = 0",
		})
}

// 17. mech.newt.constrained_pulleys (baseline floor = 56)
func newtAtwoodStandard(cid string, kp int) generator.Problem {
	// Ideal Atwood tension T = 2*m1*m2*g / (m1 + m2)
	m1 := rInt(2, 35)
	m2 := rInt(2, 40)
	if m1 == m2 {
		m2 += 3
	}
	g := 10.0
	T := 2.0 * float64(m1*m2) * g / float64(m1+m2)
	ansStr := fmtRound2(T)
	q := fmt.Sprintf("Uma máquina de Atwood ideal suspende massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ sobre uma polia sem massa e sem atrito ($g = 10\\text{ m/s}^2$). Encontre a tração uniforme $T$ no fio em newtons. Arredonde para 2 casas decimais.", m1, m2)
	ex := fmt.Sprintf("Resolvendo $T - m_1 g = m_1 a$ e $m_2 g - T = m_2 a$ obtém-se $T = 2 m_1 m_2 g / (m_1 + m_2) = 2(%d)(%d)(10)/(%d + %d) = %s\\text{ N}$.", m1, m2, m1, m2, ansStr)
	return mkProblem(cid, kp, "newt_atwood_tension", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "tração positiva no fio",
			coordinates: "coordenadas verticais acopladas 1D (y1, y2)", modelValidity: "corda inextensível sem massa, polia sem massa e sem atrito",
			limitingCase: "m1 = m2 recupera o equilíbrio estático T = m1*g",
		})
}

func newtAtwoodModified(cid string, kp int) generator.Problem {
	// Half-Atwood on rough horizontal table: m1 on table with mu_k, m2 hanging -> a = (m2 - mu_k*m1)*g / (m1 + m2)
	m1 := rInt(3, 30)
	mukInt := rInt(10, 45)
	muk := float64(mukInt) / 100.0
	minM2 := int(math.Ceil(muk*float64(m1))) + 2
	m2 := rInt(minM2, minM2+30)
	g := 10.0
	acc := (float64(m2) - muk*float64(m1)) * g / float64(m1+m2)
	ansStr := fmtRound2(acc)
	q := fmt.Sprintf("Um bloco de massa $m_1 = %d\\text{ kg}$ desliza sobre uma mesa horizontal rugosa ($\\mu_k = %.2f$) e está preso por um fio ideal que passa por uma polia de canto sem atrito a um bloco suspenso de massa $m_2 = %d\\text{ kg}$ ($g = 10\\text{ m/s}^2$). Encontre o módulo da aceleração dos blocos em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m1, muk, m2)
	ex := fmt.Sprintf("Combinando $T - \\mu_k m_1 g = m_1 a$ e $m_2 g - T = m_2 a$ obtém-se $a = (m_2 - \\mu_k m_1)g/(m_1 + m_2) = (%d - %.2f(%d))(10)/(%d + %d) = %s\\text{ m/s}^2$.", m2, muk, m1, m1, m2, ansStr)
	return mkProblem(cid, kp, "newt_atwood_modified", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "mu_k": fmt.Sprintf("%.2f", muk), "m2": strconv.Itoa(m2), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+a para m2 descendo e m1 deslizando em direção à polia",
			coordinates: "coordenadas acopladas 1D de mesa e queda", modelValidity: "m2 > mu_s*m1 (deslizamento), polia e fio sem massa",
			limitingCase: "mu_k = 0 dá a = m2*g/(m1 + m2)",
		})
}

func newtAtwoodMovable(cid string, kp int) generator.Problem {
	// Movable pulley hoist: rope anchored to ceiling, under movable pulley holding m2 (depth y2), over fixed pulley to m1 (depth y1).
	// Constraint y1 + 2*y2 = L -> a1 = -2*a2 (take a2 downward, a1 upward = 2*a2).
	// Eqs: m2*g - 2*T = m2*a2, T - m1*g = m1*(2*a2) -> T = m1*g + 2*m1*a2 -> m2*g - 2*m1*g = (m2 + 4*m1)*a2 -> a2 = (m2 - 2*m1)*g / (m2 + 4*m1).
	m1 := rInt(2, 25)
	m2 := rInt(2, 60)
	if m2 == 2*m1 {
		m2 += 3
	}
	g := 10.0
	a2 := float64(m2-2*m1) * g / float64(m2+4*m1)
	ansStr := fmtRound2(a2)
	q := fmt.Sprintf("Em um sistema ideal de polia móvel, a massa $m_2 = %d\\text{ kg}$ pende de uma polia móvel sem massa sustentada por dois segmentos verticais de corda ($2T$ para cima), enquanto a única extremidade livre passa por uma polia fixa no teto até a massa $m_1 = %d\\text{ kg}$ ($g = 10\\text{ m/s}^2$). Encontre a aceleração descendente $a_2$ de $m_2$ em $\\text{m/s}^2$ (negativa se para cima). Arredonde para 2 casas decimais.", m2, m1)
	ex := fmt.Sprintf("A restrição de corda 2:1 dá $a_{1,\\text{up}} = 2 a_2$. Eliminando $T$ entre $m_2 g - 2T = m_2 a_2$ e $T - m_1 g = 2 m_1 a_2$ obtém-se $a_2 = (m_2 - 2 m_1)g/(m_2 + 4 m_1) = (%d - %d)(10)/(%d + %d) = %s\\text{ m/s}^2$.", m2, 2*m1, m2, 4*m1, ansStr)
	return mkProblem(cid, kp, "newt_atwood_movable", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+a2 para baixo para m2",
			coordinates: "profundidades verticais acopladas 1D com y1 + 2*y2 = const", modelValidity: "polias sem massa e sem atrito, corda esticada inextensível",
			limitingCase: "m2 = 2*m1 dá equilíbrio a2 = 0",
		})
}

// 18. mech.newt.center_of_mass (baseline floor = 54)
func newtCMDiscrete(cid string, kp int) generator.Problem {
	// 3 point masses on x-axis: X_cm = (m1*x1 + m2*x2 + m3*x3) / (m1 + m2 + m3)
	m1 := rInt(1, 15)
	m2 := rInt(1, 15)
	m3 := rInt(1, 15)
	x1 := rInt(-12, 12)
	x2 := rInt(-12, 15)
	x3 := rInt(-10, 18)
	xcm := float64(m1*x1+m2*x2+m3*x3) / float64(m1+m2+m3)
	ansStr := fmtRound2(xcm)
	q := fmt.Sprintf("Três partículas estão ao longo do eixo x: $m_1 = %d\\text{ kg}$ em $x_1 = %d\\text{ m}$, $m_2 = %d\\text{ kg}$ em $x_2 = %d\\text{ m}$ e $m_3 = %d\\text{ kg}$ em $x_3 = %d\\text{ m}$. Encontre a coordenada do centro de massa $X_{\\text{cm}}$ em metros. Arredonde para 2 casas decimais.", m1, x1, m2, x2, m3, x3)
	ex := fmt.Sprintf("A massa total é $M = %d\\text{ kg}$ e o momento de massa é $\\sum m_i x_i = %d\\text{ kg}\\cdot\\text{m}$, dando $X_{\\text{cm}} = %d/%d = %s\\text{ m}$.", m1+m2+m3, m1*x1+m2*x2+m3*x3, m1*x1+m2*x2+m3*x3, m1+m2+m3, ansStr)
	return mkProblem(cid, kp, "newt_cm_discrete", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "x1": strconv.Itoa(x1), "m2": strconv.Itoa(m2), "x2": strconv.Itoa(x2), "m3": strconv.Itoa(m3), "x3": strconv.Itoa(x3)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para a direita",
			coordinates: "Cartesiano 1D (x)", modelValidity: "massas pontuais discretas com massa positiva",
			limitingCase: "posições iguais x1 = x2 = x3 = x0 recuperam X_cm = x0",
		})
}

func newtCMRodCutout(cid string, kp int) generator.Problem {
	// Nonuniform rod on [0, L] with linear density lambda(x) = a + b*x -> X_cm = (a*L^2/2 + b*L^3/3)/(a*L + b*L^2/2) = L*(3a + 2bL)/(6a + 3bL)
	L := rInt(2, 18)
	a := rInt(1, 15)
	b := rInt(1, 15)
	num := float64(a*L*L)/2.0 + float64(b*L*L*L)/3.0
	den := float64(a*L) + float64(b*L*L)/2.0
	xcm := num / den
	ansStr := fmtRound2(xcm)
	q := fmt.Sprintf("Uma haste fina está ao longo de $0 \\le x \\le %d\\text{ m}$ com densidade linear de massa $\\lambda(x) = %d + %d x$ (em kg/m). Encontre a posição do centro de massa $X_{\\text{cm}}$ em metros. Arredonde para 2 casas decimais.", L, a, b)
	ex := fmt.Sprintf("Integre $M = \\int_0^{%d}(%d + %d x)\\,dx = %.2f\\text{ kg}$ e $\\int_0^{%d} x(%d + %d x)\\,dx = %.2f\\text{ kg}\\cdot\\text{m}$. Dividindo, obtém-se $X_{\\text{cm}} = %s\\text{ m}$.", L, a, b, den, L, a, b, num, ansStr)
	return mkProblem(cid, kp, "newt_cm_rod", q, ansStr, ex,
		map[string]string{"L": strconv.Itoa(L), "a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x a partir da extremidade esquerda da haste",
			coordinates: "coordenada x da haste 1D em [0, L]", modelValidity: "distribuição contínua de massa 1D, lambda(x) > 0",
			limitingCase: "b = 0 dá haste uniforme X_cm = L/2; a = 0 dá X_cm = 2L/3",
		})
}

func newtCMVelocityShift(cid string, kp int) generator.Problem {
	// Person of mass m1 walks distance d relative to a frictionless boat of mass m2 -> boat recoils by d_boat = m1*d / (m1 + m2)
	m1 := rInt(40, 110)
	m2 := rInt(60, 260)
	d := rInt(2, 14)
	recoil := float64(m1*d) / float64(m1+m2)
	ansStr := fmtRound2(recoil)
	q := fmt.Sprintf("Um remador de massa $m_1 = %d\\text{ kg}$ está na popa de um barco estacionário de massa $m_2 = %d\\text{ kg}$ em água parada sem atrito, e então caminha $d = %d\\text{ m}$ para frente ao longo do convés em direção à proa. Em quantos metros o barco se desloca para trás em relação à água? Arredonde para 2 casas decimais.", m1, m2, d)
	ex := fmt.Sprintf("Com força horizontal externa nula, o centro de massa do sistema permanece fixo: $m_1(d - s) - m_2 s = 0 \\implies s = m_1 d/(m_1 + m_2) = (%d)(%d)/(%d + %d) = %s\\text{ m}$.", m1, d, m1, m2, ansStr)
	return mkProblem(cid, kp, "newt_cm_boat_shift", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "d": strconv.Itoa(d)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "magnitude positiva do deslocamento para trás",
			coordinates: "referencial horizontal 1D da água (x)", modelValidity: "arrasto horizontal nulo na água, inicialmente em repouso",
			limitingCase: "m2 >> m1 dá s -> 0",
		})
}

// 19. mech.newt.particle_systems
func newtSysCMAccel(cid string, kp int) generator.Problem {
	// Two particles m1, m2 connected by an internal spring (spring force F_int given as distractor/physics test!) with external forces F1, F2 -> A_cm = (F1 + F2)/(m1 + m2)
	m1 := rInt(2, 22)
	m2 := rInt(2, 22)
	f1 := rInt(-25, 45)
	f2 := rInt(-25, 45)
	if f1+f2 == 0 {
		f1 += 7
	}
	fInt := rInt(5, 40) // internal spring tension cancels!
	acm := float64(f1+f2) / float64(m1+m2)
	ansStr := fmtRound2(acm)
	q := fmt.Sprintf("Dois carrinhos de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ estão unidos por uma mola interna esticada exercendo $%d\\text{ N}$ em cada carrinho. Forças horizontais externas $F_{1x} = %d\\text{ N}$ e $F_{2x} = %d\\text{ N}$ atuam nos dois carrinhos, respectivamente. Encontre a aceleração do centro de massa $A_{\\text{cm},x}$ em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m1, m2, fInt, f1, f2)
	ex := fmt.Sprintf("As forças internas da mola se cancelam em pares pela terceira lei de Newton, restando $A_{\\text{cm},x} = (F_{1x} + F_{2x})/(m_1 + m_2) = (%d + (%d))/(%d + %d) = %s\\text{ m/s}^2$.", f1, f2, m1, m2, ansStr)
	return mkProblem(cid, kp, "newt_sys_acm", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "f_int": strconv.Itoa(fInt), "f1": strconv.Itoa(f1), "f2": strconv.Itoa(f2)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x para a direita",
			coordinates: "cartesiano inercial 1D (x)", modelValidity: "Terceira lei de Newton para forças internas, massas constantes",
			limitingCase: "F1 + F2 = 0 dá A_cm = 0 independentemente da força interna da mola",
		})
}

func newtSysFragmentLand(cid string, kp int) generator.Problem {
	// Shell breaks at apex into m1 (lands at x1) and m2 (lands at x2) given intact CM range R: x2 = ((m1+m2)*R - m1*x1)/m2
	m1 := rInt(2, 16)
	m2 := rInt(2, 16)
	R := rInt(60, 260)
	x1 := rInt(15, R-10)
	x2 := float64((m1+m2)*R-m1*x1) / float64(m2)
	ansStr := fmtRound2(x2)
	q := fmt.Sprintf("Um projétil de teste voando sobre solo plano pousaria intacto a uma distância horizontal $R = %d\\text{ m}$. Em seu ápice, uma carga interna o divide horizontalmente em dois fragmentos de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ (despreze o arrasto do ar). Se $m_1$ pousa em $x_1 = %d\\text{ m}$, em que coordenada horizontal $x_2$ em metros $m_2$ pousa? Arredonde para 2 casas decimais.", R, m1, m2, x1)
	ex := fmt.Sprintf("A gravidade é a única força externa e ambos os fragmentos têm o mesmo tempo de queda, então $m_1 x_1 + m_2 x_2 = (m_1 + m_2)R$. Resolvendo, obtém-se $x_2 = ((%d + %d)(%d) - %d(%d))/%d = %s\\text{ m}$.", m1, m2, R, m1, x1, m2, ansStr)
	return mkProblem(cid, kp, "newt_sys_fragment", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "x1": strconv.Itoa(x1)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x ao longo do alcance a partir do ponto de lançamento",
			coordinates: "plano 2D do projétil (x, y)", modelValidity: "separação horizontal no ápice (tempos de queda iguais), arrasto nulo",
			limitingCase: "x1 = R força x2 = R",
		})
}

func newtSysKoenigKE(cid string, kp int) generator.Problem {
	// Relative kinetic energy K_rel = 1/2 * (m1*m2/(m1+m2)) * (v1 - v2)^2
	m1 := rInt(2, 20)
	m2 := rInt(2, 20)
	v1 := rInt(-15, 25)
	v2 := rInt(-15, 25)
	if v1 == v2 {
		v1 += 6
	}
	mu := float64(m1*m2) / float64(m1+m2)
	vrel := float64(v1 - v2)
	krel := 0.5 * mu * vrel * vrel
	ansStr := fmtRound2(krel)
	q := fmt.Sprintf("Dois planadores de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ se movem ao longo de um trilho de ar reto com velocidades $v_1 = %d\\text{ m/s}$ e $v_2 = %d\\text{ m/s}$. Encontre a energia cinética relativa interna $K_{\\text{rel}}$ (medida no referencial do centro de massa) em joules. Arredonde para 2 casas decimais.", m1, m2, v1, v2)
	ex := fmt.Sprintf("Pelo teorema de Koenig, $K_{\\text{rel}} = \\frac{1}{2}\\mu(v_1 - v_2)^2$ onde $\\mu = m_1 m_2/(m_1 + m_2) = %.4f\\text{ kg}$. Assim, $K_{\\text{rel}} = \\frac{1}{2}(%.4f)(%d - (%d))^2 = %s\\text{ J}$.", mu, mu, v1, v2, ansStr)
	return mkProblem(cid, kp, "newt_sys_krel", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "v1": strconv.Itoa(v1), "v2": strconv.Itoa(v2)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "energia cinética não negativa",
			coordinates: "referenciais inerciais 1D do laboratório e do CM", modelValidity: "sistema newtoniano de dois corpos, v << c",
			limitingCase: "v1 = v2 dá K_rel = 0 (par rígido comovente)",
		})
}

// 20. mech.newt.equilibrium_statics
func newtStatBeamSupport(cid string, kp int) generator.Problem {
	// Uniform beam of length L, mass mb supported at x=0 (A) and x=L (B) with load mh at x=d -> N_B = (mb*L/2 + mh*d)*g / L
	L := rInt(4, 16)
	mb := rInt(10, 60)
	mh := rInt(15, 90)
	d := rInt(1, L-1)
	g := 10.0
	nb := (float64(mb)*float64(L)/2.0 + float64(mh*d)) * g / float64(L)
	ansStr := fmtRound2(nb)
	q := fmt.Sprintf("Uma viga horizontal uniforme de comprimento $L = %d\\text{ m}$ e massa $m_b = %d\\text{ kg}$ repousa sobre apoios A em $x = 0$ e B em $x = %d\\text{ m}$. Uma carga de massa $m_L = %d\\text{ kg}$ está em $x = %d\\text{ m}$ ($g = 10\\text{ m/s}^2$). Encontre a força normal para cima $N_B$ no apoio B em newtons. Arredonde para 2 casas decimais.", L, mb, L, mh, d)
	ex := fmt.Sprintf("Tomando torques em relação ao apoio A ($x = 0$): $N_B(%d) = m_b g(%d/2) + m_L g(%d)$, obtendo $N_B = %s\\text{ N}$.", L, L, d, ansStr)
	return mkProblem(cid, kp, "newt_stat_beam_nb", q, ansStr, ex,
		map[string]string{"L": strconv.Itoa(L), "mb": strconv.Itoa(mb), "ml": strconv.Itoa(mh), "d": strconv.Itoa(d), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+y para cima, torque anti-horário positivo",
			coordinates: "vão da viga 1D x em [0, L]", modelValidity: "viga rígida uniforme em equilíbrio estático",
			limitingCase: "d = L/2 dá N_B simétrico = (mb + mL)*g/2",
		})
}

func newtStatOverhangTip(cid string, kp int) generator.Problem {
	// Uniform plank of length L, mass mb sits on two supports at x=0 and x=s (with L/2 < s < L); max overhang mass mMax at x=L before tipping about x=s:
	// Torque about s: mb*g*(s - L/2) = mMax*g*(L - s) => mMax = mb*(s - L/2)/(L - s)
	halfL := rInt(3, 12)
	L := 2 * halfL
	s := rInt(halfL+1, L-1)
	mb := rInt(12, 80)
	mMax := float64(mb*(s-halfL)) / float64(L-s)
	ansStr := fmtRound2(mMax)
	q := fmt.Sprintf("Uma prancha uniforme de comprimento $L = %d\\text{ m}$ e massa $m_b = %d\\text{ kg}$ apoia-se em um suporte traseiro em $x = 0$ e um fulcro dianteiro em $x = %d\\text{ m}$, com balanço até $x = %d\\text{ m}$. Qual massa máxima $m_{\\max}$ em quilogramas pode ser colocada na extremidade em balanço $x = %d\\text{ m}$ antes que a prancha levante do suporte traseiro? Arredonde para 2 casas decimais.", L, mb, s, L, L)
	ex := fmt.Sprintf("No limiar de tombamento $N_0 = 0$. O equilíbrio de torques em relação ao fulcro $x = %d\\text{ m}$ dá $m_b(%d - %d) = m_{\\max}(%d - %d)$, logo $m_{\\max} = %s\\text{ kg}$.", s, s, halfL, L, s, ansStr)
	return mkProblem(cid, kp, "newt_stat_overhang", q, ansStr, ex,
		map[string]string{"L": strconv.Itoa(L), "mb": strconv.Itoa(mb), "s": strconv.Itoa(s)},
		physicsMeta{
			unit: "kg", dimension: "M", signConvention: "torque de tombamento no sentido horário equilibrado pelo peso da viga",
			coordinates: "extensão da prancha 1D x em [0, L]", modelValidity: "prancha rígida uniforme, início de tombamento N_0 = 0",
			limitingCase: "s -> L/2 dá m_max -> 0; s -> L dá m_max -> infinito",
		})
}

func newtStatLadderFriction(cid string, kp int) generator.Problem {
	// Uniform ladder of mass m leaning at angle deg against frictionless wall on rough floor -> wall normal = floor friction = (1/2)*m*g*cot(deg)
	m := rInt(8, 65)
	deg := rInt(30, 75)
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	fs := 0.5 * float64(m) * g / math.Tan(rad)
	ansStr := fmtRound2(fs)
	q := fmt.Sprintf("Uma escada uniforme de massa $m = %d\\text{ kg}$ apoia-se a $\\theta = %d^\\circ$ acima de um piso horizontal rugoso contra uma parede vertical sem atrito ($g = 10\\text{ m/s}^2$). Encontre a força de atrito estático horizontal $f_s$ em newtons exercida pelo piso para manter a escada em equilíbrio estático. Arredonde para 2 casas decimais.", m, deg)
	ex := fmt.Sprintf("O equilíbrio de torques em relação à base da escada dá $N_w L\\sin\\theta = mg(L/2)\\cos\\theta$, e o equilíbrio de forças horizontais dá $f_s = N_w = \\frac{1}{2} mg\\cot(%d^\\circ) = %s\\text{ N}$.", deg, ansStr)
	return mkProblem(cid, kp, "newt_stat_ladder", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "força horizontal em direção à parede",
			coordinates: "plano vertical parede-piso 2D (x, y)", modelValidity: "escada rígida uniforme, parede sem atrito, equilíbrio estático",
			limitingCase: "theta -> 90 graus dá f_s -> 0",
		})
}
