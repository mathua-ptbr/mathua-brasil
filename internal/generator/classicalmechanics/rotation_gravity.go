package classicalmechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 31. mech.rot.torque_angmom
func rotTorqueCross(cid string, kp int) generator.Problem {
	// Planar torque tau_z = x*Fy - y*Fx
	x := rNonZero(-15, 18)
	y := rNonZero(-15, 18)
	fx := rNonZero(-20, 22)
	fy := rNonZero(-20, 22)
	tz := x*fy - y*fx
	q := fmt.Sprintf("Uma força $\\mathbf{F} = (%d, %d, 0)\\text{ N}$ atua sobre uma partícula localizada em $\\mathbf{r} = (%d, %d, 0)\\text{ m}$ em relação à origem. Qual é a componente z do torque $\\tau_z$ em $\\text{N}\\cdot\\text{m}$ em relação à origem? (insira um número)", fx, fy, x, y)
	ex := fmt.Sprintf("Calculando o produto vetorial, obtém-se $\\tau_z = x F_y - y F_x = (%d)(%d) - (%d)(%d) = %d\\text{ N}\\cdot\\text{m}$.", x, fy, y, fx, tz)
	return mkProblem(cid, kp, "rot_torque_z", q, strconv.Itoa(tz), ex,
		map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "fx": strconv.Itoa(fx), "fy": strconv.Itoa(fy)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "+z anti-horário pela regra da mão direita",
			coordinates: "cartesiano 3D (x, y, z) com movimento no plano xy", modelValidity: "origem inercial fixa",
			limitingCase: "F paralela a r dá tau_z = 0",
		})
}

func rotAngMomParticle(cid string, kp int) generator.Problem {
	// Angular momentum L_z = m*(x*vy - y*vx)
	m := rInt(2, 16)
	x := rNonZero(-12, 14)
	y := rNonZero(-12, 14)
	vx := rNonZero(-12, 14)
	vy := rNonZero(-12, 14)
	lz := m * (x*vy - y*vx)
	q := fmt.Sprintf("Uma partícula de massa $m = %d\\text{ kg}$ passa por $\\mathbf{r} = (%d, %d, 0)\\text{ m}$ com velocidade $\\mathbf{v} = (%d, %d, 0)\\text{ m/s}$. Qual é a componente z do seu momento angular $L_z$ em $\\text{kg}\\cdot\\text{m}^2/\\text{s}$ em relação à origem? (insira um número)", m, x, y, vx, vy)
	ex := fmt.Sprintf("Usando $\\mathbf{L} = \\mathbf{r} \\times m\\mathbf{v}$, $L_z = %d((%d)(%d) - (%d)(%d)) = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$.", m, x, vy, y, vx, lz)
	return mkProblem(cid, kp, "rot_angmom_z", q, strconv.Itoa(lz), ex,
		map[string]string{"m": strconv.Itoa(m), "x": strconv.Itoa(x), "y": strconv.Itoa(y), "vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy)},
		physicsMeta{
			unit: "kg*m^2/s", dimension: "M*L^2*T^-1", signConvention: "+z anti-horário pela regra da mão direita",
			coordinates: "cartesiano 3D (x, y, z) no plano xy", modelValidity: "partícula pontual, momento não relativístico p = m*v",
			limitingCase: "v paralela a r dá L_z = 0",
		})
}

func rotAngMomConserved(cid string, kp int) generator.Problem {
	// Puck on frictionless table pulled inward through hole from r1 to r2: v2 = v1 * r1 / r2 (central force conserves L)
	r1 := rInt(4, 24)
	r2 := rInt(1, r1-1)
	v1 := rInt(2, 22)
	m := rInt(1, 12) // cancels out of v2
	v2 := float64(v1*r1) / float64(r2)
	ansStr := fmtRound2(v2)
	q := fmt.Sprintf("Um disco de massa $m = %d\\text{ kg}$ orbita em uma mesa sem atrito com raio $r_1 = %d\\text{ m}$ e velocidade $v_1 = %d\\text{ m/s}$, preso por um fio que passa por um orifício central. O fio é puxado lentamente para dentro até que o raio da órbita seja $r_2 = %d\\text{ m}$. Encontre a nova velocidade orbital $v_2$ do disco em m/s. Arredonde para 2 casas decimais.", m, r1, v1, r2)
	ex := fmt.Sprintf("A tração puramente radial exerce torque nulo em relação ao orifício, conservando $L = m r v$. Assim, $v_2 = v_1 (r_1/r_2) = %d(%d/%d) = %s\\text{ m/s}$.", v1, r1, r2, ansStr)
	return mkProblem(cid, kp, "rot_angmom_pull", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "r1": strconv.Itoa(r1), "v1": strconv.Itoa(v1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade orbital tangencial positiva",
			coordinates: "polar (r, theta)", modelValidity: "mesa sem atrito, tração central puramente radial",
			limitingCase: "r2 = r1 deixa v2 = v1",
		})
}

// 32. mech.rot.moment_of_inertia
func rotInertiaDiscrete(cid string, kp int) generator.Problem {
	// Three point masses m1, m2, m3 at perpendicular distances r1, r2, r3 -> I = sum m_i r_i^2
	m1 := rInt(1, 14)
	m2 := rInt(1, 14)
	m3 := rInt(1, 14)
	r1 := rInt(1, 9)
	r2 := rInt(1, 9)
	r3 := rInt(1, 9)
	I := m1*r1*r1 + m2*r2*r2 + m3*r3*r3
	q := fmt.Sprintf("Três massas pontuais são montadas em uma estrutura rígida sem massa a distâncias perpendiculares de um eixo de rotação fixo: $m_1 = %d\\text{ kg}$ a $r_1 = %d\\text{ m}$, $m_2 = %d\\text{ kg}$ a $r_2 = %d\\text{ m}$ e $m_3 = %d\\text{ kg}$ a $r_3 = %d\\text{ m}$. Qual é o momento de inércia total $I$ em $\\text{kg}\\cdot\\text{m}^2$ em relação a esse eixo? (insira um número)", m1, r1, m2, r2, m3, r3)
	ex := fmt.Sprintf("Somando $m_i r_i^2$, obtém-se $I = %d(%d)^2 + %d(%d)^2 + %d(%d)^2 = %d\\text{ kg}\\cdot\\text{m}^2$.", m1, r1, m2, r2, m3, r3, I)
	return mkProblem(cid, kp, "rot_inertia_discrete", q, strconv.Itoa(I), ex,
		map[string]string{"m1": strconv.Itoa(m1), "r1": strconv.Itoa(r1), "m2": strconv.Itoa(m2), "r2": strconv.Itoa(r2), "m3": strconv.Itoa(m3), "r3": strconv.Itoa(r3)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "momento de inércia não negativo",
			coordinates: "distâncias radiais perpendiculares ao eixo de rotação", modelValidity: "estrutura rígida sem massa, massas pontuais",
			limitingCase: "todos r_i = 0 dá I = 0",
		})
}

func rotInertiaParallelAxis(cid string, kp int) generator.Problem {
	// Solid disk (I_cm = 1/2 M R^2) shifted by parallel distance d: I = 0.5*M*R^2 + M*d^2
	M := rInt(2, 30)
	R := rInt(1, 12)
	d := rInt(1, 12)
	I := 0.5*float64(M*R*R) + float64(M*d*d)
	ansStr := fmtRound2(I)
	q := fmt.Sprintf("Um disco sólido uniforme de massa $M = %d\\text{ kg}$ e raio $R = %d\\text{ m}$ ($I_{\\text{cm}} = \\frac{1}{2} M R^2$) gira em torno de um eixo paralelo deslocado de uma distância $d = %d\\text{ m}$ do seu centro. Encontre seu momento de inércia $I$ em $\\text{kg}\\cdot\\text{m}^2$ em relação a esse eixo deslocado. Arredonde para 2 casas decimais.", M, R, d)
	ex := fmt.Sprintf("Pelo teorema dos eixos paralelos, $I = \\frac{1}{2} M R^2 + M d^2 = \\frac{1}{2}(%d)(%d)^2 + (%d)(%d)^2 = %s\\text{ kg}\\cdot\\text{m}^2$.", M, R, M, d, ansStr)
	return mkProblem(cid, kp, "rot_inertia_steiner", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "R": strconv.Itoa(R), "d": strconv.Itoa(d)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "inércia rotacional não negativa",
			coordinates: "deslocamento d do eixo paralelo em relação ao CM", modelValidity: "disco sólido uniforme rígido, eixo paralelo",
			limitingCase: "d = 0 recupera I_cm = 0.5*M*R^2",
		})
}

func rotInertiaPerpAxis(cid string, kp int) generator.Problem {
	// Rectangular lamina of mass M, sides a and b -> I_x = M*b^2/12, I_y = M*a^2/12, perpendicular I_z = M*(a^2 + b^2)/12
	M := rInt(3, 36)
	a := rInt(2, 16)
	b := rInt(2, 16)
	Iz := float64(M*(a*a+b*b)) / 12.0
	ansStr := fmtRound2(Iz)
	q := fmt.Sprintf("Uma placa retangular fina e uniforme de massa $M = %d\\text{ kg}$ tem comprimentos de aresta $a = %d\\text{ m}$ ao longo de x e $b = %d\\text{ m}$ ao longo de y. Usando o teorema dos eixos perpendiculares ($I_z = I_x + I_y$ com $I_x = M b^2/12$ e $I_y = M a^2/12$), encontre $I_z$ em $\\text{kg}\\cdot\\text{m}^2$ através do seu centro perpendicular à placa. Arredonde para 2 casas decimais.", M, a, b)
	ex := fmt.Sprintf("Somando os momentos no plano, obtém-se $I_z = \\frac{1}{12} M (a^2 + b^2) = \\frac{1}{12}(%d)(%d^2 + %d^2) = %s\\text{ kg}\\cdot\\text{m}^2$.", M, a, b, ansStr)
	return mkProblem(cid, kp, "rot_inertia_perp", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "momento de inércia não negativo",
			coordinates: "eixos cartesianos centrados na lâmina fina xy", modelValidity: "lâmina plana de espessura desprezível",
			limitingCase: "b -> 0 recupera o momento da haste fina M*a^2/12",
		})
}

// 33. mech.rot.rolling_motion (baseline floor = 57 -> high variety!)
func rotRollFixedAxis(cid string, kp int) generator.Problem {
	// Hanging mass m unwinds cord from solid flywheel (mass M, radius R, I = 1/2 M R^2) -> a = m*g / (m + M/2)
	m := rInt(2, 35)
	M := rInt(2, 45)
	R := rInt(1, 10) // cancels out for solid cylinder I = 1/2 M R^2!
	g := 10.0
	acc := float64(m) * g / (float64(m) + 0.5*float64(M))
	ansStr := fmtRound2(acc)
	q := fmt.Sprintf("Um bloco suspenso de massa $m = %d\\text{ kg}$ desenrola um cordão sem massa enrolado em um volante de cilindro sólido uniforme de massa $M = %d\\text{ kg}$ e raio $R = %d\\text{ m}$ ($I = \\frac{1}{2} M R^2$, eixo sem atrito, $g = 10\\text{ m/s}^2$). Encontre a aceleração descendente $a$ do bloco em $\\text{m/s}^2$. Arredonde para 2 casas decimais.", m, M, R)
	ex := fmt.Sprintf("Combinando $mg - T = ma$, $TR = I(a/R) = \\frac{1}{2} M R a$ obtém-se $a = m g / (m + M/2) = %d(10)/(%d + %.1f) = %s\\text{ m/s}^2$.", m, m, 0.5*float64(M), ansStr)
	return mkProblem(cid, kp, "rot_roll_flywheel", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "M": strconv.Itoa(M), "R": strconv.Itoa(R), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+a para baixo para a massa suspensa",
			coordinates: "queda 1D acoplada ao ângulo do cilindro via a = R*alpha", modelValidity: "sem escorregamento do cordão no cilindro, eixo sem atrito",
			limitingCase: "M -> 0 recupera a queda livre a = g",
		})
}

func rotRollEnergySpeed(cid string, kp int) generator.Problem {
	// Rolling without slipping from rest down height h: v = sqrt(2*g*h / (1 + beta)) for shape beta (solid sphere 2/5, cylinder 1/2, hollow sphere 2/3, hoop 1)
	type shape struct {
		name  string
		bNum  int
		bDen  int
		label string
	}
	shapes := []shape{
		{"esfera sólida", 2, 5, "2/5"},
		{"cilindro sólido", 1, 2, "1/2"},
		{"casca esférica oca", 2, 3, "2/3"},
		{"aro fino", 1, 1, "1"},
	}
	sh := shapes[rInt(0, len(shapes)-1)]
	M := rInt(2, 30)
	h := rInt(2, 60)
	g := 10.0
	beta := float64(sh.bNum) / float64(sh.bDen)
	v := math.Sqrt(2.0 * g * float64(h) / (1.0 + beta))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Um %s uniforme de massa $M = %d\\text{ kg}$ ($I_{\\text{cm}} = (%s) M R^2$) parte do repouso e rola sem deslizar por uma rampa através de uma altura vertical $h = %d\\text{ m}$ ($g = 10\\text{ m/s}^2$). Encontre sua velocidade do centro de massa $v_{\\text{cm}}$ na base em m/s. Arredonde para 2 casas decimais.", sh.name, M, sh.label, h)
	ex := fmt.Sprintf("A conservação de energia $M g h = \\frac{1}{2} M (1 + \\beta) v_{\\text{cm}}^2$ com $\\beta = %s$ dá $v_{\\text{cm}} = \\sqrt{2(10)(%d)/(1 + %s)} = %s\\text{ m/s}$.", sh.label, h, sh.label, ansStr)
	return mkProblem(cid, kp, "rot_roll_speed", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "h": strconv.Itoa(h), "b_num": strconv.Itoa(sh.bNum), "b_den": strconv.Itoa(sh.bDen), "g": "10"},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "velocidade translacional positiva na base",
			coordinates: "queda vertical h e contato de rolamento v_cm = R*omega", modelValidity: "rolamento puro sem deslizamento, atrito estático realiza trabalho nulo",
			limitingCase: "beta -> 0 recupera o deslizamento sem atrito sqrt(2gh)",
		})
}

func rotRollInclineAcc(cid string, kp int) generator.Problem {
	// Static friction force maintaining pure rolling down incline: f_s = (beta/(1+beta)) * M * g * sin(deg)
	type shape struct {
		name  string
		bNum  int
		bDen  int
		label string
	}
	shapes := []shape{
		{"esfera sólida", 2, 5, "2/5"},
		{"cilindro sólido", 1, 2, "1/2"},
		{"casca esférica oca", 2, 3, "2/3"},
		{"aro fino", 1, 1, "1"},
	}
	sh := shapes[rInt(0, len(shapes)-1)]
	M := rInt(3, 40)
	deg := rInt(15, 65)
	g := 10.0
	beta := float64(sh.bNum) / float64(sh.bDen)
	rad := float64(deg) * math.Pi / 180.0
	fs := (beta / (1.0 + beta)) * float64(M) * g * math.Sin(rad)
	ansStr := fmtRound2(fs)
	q := fmt.Sprintf("Um %s uniforme de massa $M = %d\\text{ kg}$ ($I_{\\text{cm}} = (%s) M R^2$) rola sem deslizar por um plano rugoso inclinado em $\\theta = %d^\\circ$ ($g = 10\\text{ m/s}^2$). Encontre a força de atrito estático $f_s$ em newtons atuando rampa acima. Arredonde para 2 casas decimais.", sh.name, M, sh.label, deg)
	ex := fmt.Sprintf("Resolvendo $M g\\sin\\theta - f_s = M a$ com $f_s = \\beta M a$ obtém-se $f_s = \\frac{\\beta}{1 + \\beta} M g\\sin\\theta = \\frac{%s}{1 + %s}(%d)(10)\\sin(%d^\\circ) = %s\\text{ N}$.", sh.label, sh.label, M, deg, ansStr)
	return mkProblem(cid, kp, "rot_roll_friction", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "deg": strconv.Itoa(deg), "b_num": strconv.Itoa(sh.bNum), "b_den": strconv.Itoa(sh.bDen), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "atrito estático positivo direcionado rampa acima",
			coordinates: "coordenadas da rampa rotacionadas com a_cm = R*alpha", modelValidity: "rolamento puro sem deslizamento (mu_s >= beta/(1+beta) tan theta)",
			limitingCase: "theta -> 0 dá f_s -> 0",
		})
}

// 34. mech.rot.inertia_tensor
func rotTensorEntries(cid string, kp int) generator.Problem {
	// Off-diagonal product of inertia I_xy = -(m1*x1*y1 + m2*x2*y2)
	m1 := rInt(1, 14)
	m2 := rInt(1, 14)
	x1 := rNonZero(-9, 10)
	y1 := rNonZero(-9, 10)
	x2 := rNonZero(-9, 10)
	y2 := rNonZero(-9, 10)
	ixy := -(m1*x1*y1 + m2*x2*y2)
	q := fmt.Sprintf("Duas massas pontuais estão rigidamente fixadas no plano xy: $m_1 = %d\\text{ kg}$ em $(%d, %d, 0)\\text{ m}$ e $m_2 = %d\\text{ kg}$ em $(%d, %d, 0)\\text{ m}$. Qual é o produto de inércia fora da diagonal $I_{xy}$ em $\\text{kg}\\cdot\\text{m}^2$? (insira um número)", m1, x1, y1, m2, x2, y2)
	ex := fmt.Sprintf("Por definição, $I_{xy} = -\\sum m_\\alpha x_\\alpha y_\\alpha = -(%d(%d)(%d) + %d(%d)(%d)) = %d\\text{ kg}\\cdot\\text{m}^2$.", m1, x1, y1, m2, x2, y2, ixy)
	return mkProblem(cid, kp, "rot_tensor_ixy", q, strconv.Itoa(ixy), ex,
		map[string]string{"m1": strconv.Itoa(m1), "x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "m2": strconv.Itoa(m2), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "I_xy = -soma m*x*y (com sinal)",
			coordinates: "cartesiano fixo no corpo (x, y, z)", modelValidity: "conjunto discreto de massas pontuais de corpo rígido",
			limitingCase: "pares de massas simétricos em relação a x=0 ou y=0 dão I_xy = 0",
		})
}

func rotTensorPrincipal(cid string, kp int) generator.Problem {
	// Largest eigenvalue of 2x2 planar block [[Ixx, Ixy], [Ixy, Iyy]] with Ixx, Iyy > 0, Ixy != 0 (ensure positive semidefinite: Ixx*Iyy >= Ixy^2)
	ixx := rInt(6, 35)
	iyy := rInt(6, 35)
	maxOff := int(math.Floor(math.Sqrt(float64(ixx*iyy)))) - 1
	if maxOff < 1 {
		maxOff = 1
	}
	ixy := rNonZero(-maxOff, maxOff)
	tr := float64(ixx + iyy)
	disc := math.Sqrt(float64((ixx-iyy)*(ixx-iyy) + 4*ixy*ixy))
	lamMax := 0.5 * (tr + disc)
	ansStr := fmtRound2(lamMax)
	q := fmt.Sprintf("O bloco xy superior esquerdo do tensor de inércia de um corpo rígido plano tem $I_{xx} = %d\\text{ kg}\\cdot\\text{m}^2$, $I_{yy} = %d\\text{ kg}\\cdot\\text{m}^2$ e $I_{xy} = %d\\text{ kg}\\cdot\\text{m}^2$ (com $I_{xz} = I_{yz} = 0$). Encontre o maior momento principal de inércia no plano em $\\text{kg}\\cdot\\text{m}^2$. Arredonde para 2 casas decimais.", ixx, iyy, ixy)
	ex := fmt.Sprintf("Os autovalores do bloco simétrico 2 por 2 são $\\frac{I_{xx}+I_{yy}}{2} \\pm \\frac{1}{2}\\sqrt{(I_{xx}-I_{yy})^2 + 4 I_{xy}^2}$, dando o maior momento principal %s $\\text{kg}\\cdot\\text{m}^2$.", ansStr)
	return mkProblem(cid, kp, "rot_tensor_eigmax", q, ansStr, ex,
		map[string]string{"ixx": strconv.Itoa(ixx), "iyy": strconv.Itoa(iyy), "ixy": strconv.Itoa(ixy)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "autovalor principal positivo",
			coordinates: "diagonalização por eixos principais fixos no corpo", modelValidity: "tensor de inércia real simétrico semidefinido positivo",
			limitingCase: "I_xy = 0 dá max(I_xx, I_yy)",
		})
}

func rotTensorEnergy(cid string, kp int) generator.Problem {
	// Rotational KE in principal coordinates: K = 1/2 * (I1*w1^2 + I2*w2^2 + I3*w3^2) (ensure triangle inequality I1+I2 >= I3)
	I1 := rInt(2, 16)
	I2 := rInt(2, 16)
	I3 := rInt(int(math.Abs(float64(I1-I2)))+1, I1+I2)
	w1 := rInt(1, 10)
	w2 := rInt(1, 10)
	w3 := rInt(1, 10)
	K := 0.5 * float64(I1*w1*w1+I2*w2*w2+I3*w3*w3)
	ansStr := fmtRound2(K)
	q := fmt.Sprintf("Um corpo rígido com momentos principais $I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$ e $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$ gira com velocidade angular no referencial do corpo $\\boldsymbol{\\omega} = (%d, %d, %d)\\text{ rad/s}$. Encontre sua energia cinética de rotação $K_{\\text{rot}}$ em joules. Arredonde para 2 casas decimais.", I1, I2, I3, w1, w2, w3)
	ex := fmt.Sprintf("Em coordenadas principais, $K_{\\text{rot}} = \\frac{1}{2}(I_1\\omega_1^2 + I_2\\omega_2^2 + I_3\\omega_3^2) = \\frac{1}{2}(%d(%d)^2 + %d(%d)^2 + %d(%d)^2) = %s\\text{ J}$.", I1, w1, I2, w2, I3, w3, ansStr)
	return mkProblem(cid, kp, "rot_tensor_ke", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w1": strconv.Itoa(w1), "w2": strconv.Itoa(w2), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "energia cinética de rotação não negativa",
			coordinates: "referencial do corpo nos eixos principais (e1, e2, e3)", modelValidity: "corpo rígido girando em torno de ponto fixo ou do CM",
			limitingCase: "rotação pura em torno do eixo 3 dá 1/2 I3 w3^2",
		})
}

// 35. mech.rot.euler_equations
func rotEulerSymPrecess(cid string, kp int) generator.Problem {
	// Body-frame precession frequency Omega_p = ((I3 - I1)/I1) * w3 for torque-free symmetric top (I1 = I2, I3 <= 2*I1)
	I1 := rInt(3, 25)
	I3 := rInt(1, 2*I1)
	if I3 == I1 {
		I3++
		if I3 > 2*I1 {
			I3 = I1 - 1
		}
	}
	w3 := rInt(2, 30)
	omegaP := (float64(I3-I1) / float64(I1)) * float64(w3)
	ansStr := fmtRound2(omegaP)
	q := fmt.Sprintf("Um pião simétrico livre de torque ($I_1 = I_2 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$) gira com componente axial constante $\\omega_3 = %d\\text{ rad/s}$. Encontre a frequência angular de precessão no referencial do corpo $\\Omega_p = \\frac{I_3 - I_1}{I_1}\\omega_3$ em rad/s. Arredonde para 2 casas decimais.", I1, I3, w3)
	ex := fmt.Sprintf("Substituindo na fórmula de precessão do pião simétrico de Euler, obtém-se $\\Omega_p = \\frac{%d - %d}{%d}(%d) = %s\\text{ rad/s}$.", I3, I1, I1, w3, ansStr)
	return mkProblem(cid, kp, "rot_euler_precess", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I3": strconv.Itoa(I3), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "taxa de precessão com sinal no referencial do corpo em torno de e3",
			coordinates: "referencial do corpo nos eixos principais (e1, e2, e3)", modelValidity: "pião simétrico livre de torque (I1 = I2, I3 <= 2*I1)",
			limitingCase: "pião esférico I3 = I1 dá Omega_p = 0",
		})
}

func rotEulerFreeAccel(cid string, kp int) generator.Problem {
	// Torque-free instantaneous angular acceleration w1_dot = ((I2 - I3)/I1) * w2 * w3 (satisfy triangle inequality)
	I1 := rInt(3, 18)
	I2 := rInt(I1+1, I1+10)
	I3 := rInt(I2+1, I1+I2)
	w2 := rInt(1, 14)
	w3 := rInt(1, 14)
	w1Dot := float64((I2-I3)*w2*w3) / float64(I1)
	ansStr := fmtRound2(w1Dot)
	q := fmt.Sprintf("Um corpo rígido assimétrico com momentos principais $I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$ e $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$ gira livre de torque. Em um instante em que $\\omega_2 = %d\\text{ rad/s}$ e $\\omega_3 = %d\\text{ rad/s}$, encontre $\\dot{\\omega}_1$ em $\\text{rad/s}^2$. Arredonde para 2 casas decimais.", I1, I2, I3, w2, w3)
	ex := fmt.Sprintf("A primeira equação de Euler livre de torque dá $\\dot{\\omega}_1 = \\frac{I_2 - I_3}{I_1}\\omega_2\\omega_3 = \\frac{%d - %d}{%d}(%d)(%d) = %s\\text{ rad/s}^2$.", I2, I3, I1, w2, w3, ansStr)
	return mkProblem(cid, kp, "rot_euler_w1dot", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w2": strconv.Itoa(w2), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "rad/s^2", dimension: "T^-2", signConvention: "componente ao longo do eixo principal 1",
			coordinates: "referencial do corpo nos eixos principais (e1, e2, e3)", modelValidity: "corpo rígido livre de torque, I1 < I2 < I3 <= I1 + I2",
			limitingCase: "I2 = I3 ou w2*w3 = 0 dá w1_dot = 0",
		})
}

func rotEulerBearingTorque(cid string, kp int) generator.Problem {
	// Steady forced rotation at constant omega = (w1, w2, w3) -> tau_2 = (I1 - I3) * w3 * w1
	I1 := rInt(2, 16)
	I2 := rInt(2, 16)
	I3 := rInt(int(math.Abs(float64(I1-I2)))+1, I1+I2)
	if I1 == I3 {
		I3 = I1 + 1
	}
	w1 := rInt(1, 14)
	w3 := rInt(1, 14)
	tau2 := (I1 - I3) * w3 * w1
	q := fmt.Sprintf("Os mancais forçam um rotor assimétrico ($I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$) a girar com velocidade angular constante no referencial do corpo com $\\omega_1 = %d\\text{ rad/s}$ e $\\omega_3 = %d\\text{ rad/s}$ ($\\dot{\\boldsymbol{\\omega}} = \\mathbf{0}$). Qual componente de torque externo constante $\\tau_2$ em $\\text{N}\\cdot\\text{m}$ os mancais devem fornecer? (insira um número)", I1, I2, I3, w1, w3)
	ex := fmt.Sprintf("Com $\\dot{\\omega}_2 = 0$, a segunda equação de Euler dá $\\tau_2 = -(I_3 - I_1)\\omega_3\\omega_1 = (%d - %d)(%d)(%d) = %d\\text{ N}\\cdot\\text{m}$.", I1, I3, w3, w1, tau2)
	return mkProblem(cid, kp, "rot_euler_tau2", q, strconv.Itoa(tau2), ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w1": strconv.Itoa(w1), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "componente de torque ao longo do eixo principal 2",
			coordinates: "referencial do corpo nos eixos principais (e1, e2, e3)", modelValidity: "velocidade angular constante forçada por mancais rígidos",
			limitingCase: "girar em torno de um único eixo principal dá tau_2 = 0",
		})
}

// 36. mech.rot.noninertial_frames (baseline floor = 56)
func rotNonInertCentrifugal(cid string, kp int) generator.Problem {
	// Parabolic free surface rise Delta z = Omega^2 * R^2 / (2*g) of a spinning bucket of radius R
	w := rInt(2, 22)
	R := rInt(1, 16)
	g := 10.0
	dz := float64(w*w*R*R) / (2.0 * g)
	ansStr := fmtRound2(dz)
	q := fmt.Sprintf("Um tanque cilíndrico de raio $R = %d\\text{ m}$ cheio de água gira de forma constante em torno de seu eixo vertical a $\\Omega = %d\\text{ rad/s}$ ($g = 10\\text{ m/s}^2$). Encontre a diferença de altura de equilíbrio $\\Delta z = z(R) - z(0)$ em metros entre a água na borda e no centro. Arredonde para 2 casas decimais.", R, w)
	ex := fmt.Sprintf("No referencial que gira junto, a superfície equipotencial satisfaz $g z - \\frac{1}{2}\\Omega^2 r^2 = \\text{const}$, então $\\Delta z = \\Omega^2 R^2/(2g) = (%d)^2(%d)^2/20 = %s\\text{ m}$.", w, R, ansStr)
	return mkProblem(cid, kp, "rot_noninert_bucket", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "Omega": strconv.Itoa(w), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+z verticalmente para cima",
			coordinates: "referencial cilíndrico corrotante (r, z)", modelValidity: "rotação estacionária de fluido como corpo rígido, fluido incompressível",
			limitingCase: "Omega = 0 dá superfície plana Delta z = 0",
		})
}

func rotNonInertCoriolisEuler(cid string, kp int) generator.Problem {
	// Coriolis force y-component on puck moving radially outward at v_r on turntable with Omega along +z:
	// F_cor = -2*m*(Omega k_hat x v_r i_hat) = -2*m*Omega*v_r j_hat -> y-component = -2*m*Omega*v_r
	m := rInt(1, 25)
	w := rInt(1, 18)
	vr := rNonZero(-20, 25)
	r := rInt(1, 15) // stated for completeness (does not enter Coriolis force!)
	fCorY := -2 * m * w * vr
	q := fmt.Sprintf("Um prato giratório horizontal gira de forma estacionária no sentido anti-horário em torno de $+z$ com $\\Omega = %d\\text{ rad/s}$. Um disco de massa $m = %d\\text{ kg}$ na posição $(%d, 0, 0)\\text{ m}$ desliza ao longo do eixo x em rotação com velocidade $v_x' = %d\\text{ m/s}$. Qual é a componente y da força de Coriolis $F_{\\text{Cor},y}$ em newtons no referencial do prato giratório? (insira um número)", w, m, r, vr)
	ex := fmt.Sprintf("Usando $\\mathbf{F}_{\\text{Cor}} = -2 m (\\boldsymbol{\\Omega} \\times \\mathbf{v}')$, com $\\hat{\\mathbf{k}}\\times\\hat{\\mathbf{i}} = \\hat{\\mathbf{j}}$, $F_{\\text{Cor},y} = -2(%d)(%d)(%d) = %d\\text{ N}$.", m, w, vr, fCorY)
	return mkProblem(cid, kp, "rot_noninert_coriolis", q, strconv.Itoa(fCorY), ex,
		map[string]string{"Omega": strconv.Itoa(w), "m": strconv.Itoa(m), "r": strconv.Itoa(r), "vx": strconv.Itoa(vr)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+y tangente anti-horária no referencial em rotação",
			coordinates: "referencial cartesiano em rotação (x', y', z')", modelValidity: "velocidade angular constante Omega ao longo de +z",
			limitingCase: "vx' = 0 dá força de Coriolis nula",
		})
}

func rotNonInertEffPot(cid string, kp int) generator.Problem {
	// Bead of mass m on frictionless parabolic wire z = a*r^2 spinning at Omega (or vertical hoop of radius R: cos(theta) = g/(Omega^2 R))
	// Better: effective potential U_eff(r) = m*g*h - 1/2*m*Omega^2*r^2! Wait: even better, equilibrium angle of bead on rotating vertical hoop of radius R!
	// For Omega > sqrt(g/R), equilibrium satisfies cos(theta) = g/(Omega^2 R), and equilibrium height above bottom is h_eq = R*(1 - cos(theta)) = R - g/Omega^2!
	R := rInt(2, 30)
	minW := int(math.Ceil(math.Sqrt(10.0/float64(R)))) + 1
	w := rInt(minW, minW+20)
	m := rInt(1, 15) // cancels out of equilibrium height!
	g := 10.0
	hEq := float64(R) - g/float64(w*w)
	ansStr := fmtRound2(hEq)
	q := fmt.Sprintf("Uma conta de massa $m = %d\\text{ kg}$ desliza em um aro circular vertical sem atrito de raio $R = %d\\text{ m}$ que gira em torno de seu diâmetro vertical com $\\Omega = %d\\text{ rad/s}$ ($g = 10\\text{ m/s}^2$). Encontre a altura de equilíbrio estável $h_{\\text{eq}} = R(1 - \\cos\\theta)$ em metros acima da parte inferior do aro. Arredonde para 2 casas decimais.", m, R, w)
	ex := fmt.Sprintf("Minimizar $U_{\\text{eff}}(\\theta) = m g R(1 - \\cos\\theta) - \\frac{1}{2}m\\Omega^2 R^2\\sin^2\\theta$ dá $\\cos\\theta = g/(\\Omega^2 R)$. Assim, $h_{\\text{eq}} = R - g/\\Omega^2 = %d - 10/%d^2 = %s\\text{ m}$.", R, w, ansStr)
	return mkProblem(cid, kp, "rot_noninert_hoop", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "R": strconv.Itoa(R), "Omega": strconv.Itoa(w), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "altura acima do ponto mais baixo do aro",
			coordinates: "ângulo polar do aro theta no referencial corrotante", modelValidity: "Omega^2 > g/R (bifurcação supercrítica)",
			limitingCase: "Omega -> sqrt(g/R)+ dá h_eq -> 0; Omega -> infinito dá h_eq -> R (equador)",
		})
}

// 37. mech.rot.coriolis_effects
func rotCorHorizDeflect(cid string, kp int) generator.Problem {
	// Horizontal deflection Delta s = Omega * v0 * t^2 * sin(lambda) (in meters, using Omega = omInt * 1e-4 rad/s)
	omInt := rInt(1, 15) // Omega = omInt * 1e-4 rad/s
	v0 := rInt(20, 200)
	t := rInt(5, 45)
	deg := rInt(15, 80)
	om := float64(omInt) * 1e-4
	rad := float64(deg) * math.Pi / 180.0
	ds := om * float64(v0*t*t) * math.Sin(rad)
	ansStr := fmtRound2(ds)
	q := fmt.Sprintf("Em um planeta girando com $\\Omega = %.4f\\text{ rad/s}$, um projétil horizontal voa com velocidade $v_0 = %d\\text{ m/s}$ por $t = %d\\text{ s}$ na latitude norte $\\lambda = %d^\\circ$. Encontre o desvio lateral de Coriolis de primeira ordem $\\Delta s = \\Omega v_0 t^2 \\sin\\lambda$ em metros. Arredonde para 2 casas decimais.", om, v0, t, deg)
	ex := fmt.Sprintf("Substituindo $\\Omega = %.4f\\text{ rad/s}$, $v_0 = %d\\text{ m/s}$, $t = %d\\text{ s}$ e $\\lambda = %d^\\circ$ obtém-se $\\Delta s = %.4f(%d)(%d)^2\\sin(%d^\\circ) = %s\\text{ m}$.", om, v0, t, deg, om, v0, t, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_horiz", q, ansStr, ex,
		map[string]string{"Omega": fmt.Sprintf("%.4f", om), "v0": strconv.Itoa(v0), "t": strconv.Itoa(t), "deg": strconv.Itoa(deg)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "desvio positivo para a direita no Hemisfério Norte",
			coordinates: "plano tangente local (Leste, Norte, Cima)", modelValidity: "primeira ordem em Omega (Omega*t << 1), sem arrasto",
			limitingCase: "lambda = 0 (equador) dá Delta s = 0",
		})
}

func rotCorDropEast(cid string, kp int) generator.Problem {
	// Eastward drop deflection Delta x = (1/3) * Omega * g * t^3 * cos(lambda) (in cm or m; let's use cm for crisp values or m with larger Omega!)
	// With Omega = omInt * 1e-4 rad/s, g = 10, t in [6..20] s -> Delta x in meters ~ 0.07 to 4.0 m!
	omInt := rInt(1, 12)
	t := rInt(6, 22)
	deg := rInt(0, 65)
	om := float64(omInt) * 1e-4
	g := 10.0
	rad := float64(deg) * math.Pi / 180.0
	dx := (1.0 / 3.0) * om * g * float64(t*t*t) * math.Cos(rad)
	ansStr := fmtRound2(dx)
	q := fmt.Sprintf("Em um planeta com taxa de rotação $\\Omega = %.4f\\text{ rad/s}$ e gravidade $g = 10\\text{ m/s}^2$, uma pedra cai livremente a partir do repouso por $t = %d\\text{ s}$ na latitude $\\lambda = %d^\\circ$ (despreze o arrasto do ar). Encontre seu desvio de Coriolis para o leste $\\Delta x = \\frac{1}{3}\\Omega g t^3\\cos\\lambda$ em metros. Arredonde para 2 casas decimais.", om, t, deg)
	ex := fmt.Sprintf("Calcular $\\Delta x = \\frac{1}{3}(%.4f)(10)(%d)^3\\cos(%d^\\circ)$ dá %s m para o leste.", om, t, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_drop_east", q, ansStr, ex,
		map[string]string{"Omega": fmt.Sprintf("%.4f", om), "t": strconv.Itoa(t), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x para o leste",
			coordinates: "plano tangente local (Leste, Norte, Cima)", modelValidity: "primeira ordem em Omega, queda livre no vácuo",
			limitingCase: "lambda = 90 graus (polo) dá Delta x = 0; lambda = 0 (equador) maximiza Delta x",
		})
}

func rotCorFoucault(cid string, kp int) generator.Problem {
	// Foucault pendulum precession angle turned in hours H on planet with sidereal day T_day (in hours) at latitude deg:
	// Delta phi (degrees) = (360 / T_day) * H * sin(deg)
	tDay := rInt(16, 40)
	H := rInt(2, 18)
	deg := rInt(15, 85)
	rad := float64(deg) * math.Pi / 180.0
	dPhi := (360.0 / float64(tDay)) * float64(H) * math.Sin(rad)
	ansStr := fmtRound2(dPhi)
	q := fmt.Sprintf("Em um planeta com período de rotação sideral $T_{\\text{sid}} = %d\\text{ h}$, um pêndulo de Foucault oscila na latitude norte $\\lambda = %d^\\circ$. Em quantos graus seu plano de oscilação precessa em $t = %d\\text{ h}$? Arredonde para 2 casas decimais.", tDay, deg, H)
	ex := fmt.Sprintf("A taxa de precessão é $(360^\\circ / T_{\\text{sid}})\\sin\\lambda$, então em %d h o plano gira $(360/%d)(%d)\\sin(%d^\\circ) = %s^\\circ$.", H, tDay, H, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_foucault", q, ansStr, ex,
		map[string]string{"t_sid": strconv.Itoa(tDay), "deg": strconv.Itoa(deg), "t": strconv.Itoa(H)},
		physicsMeta{
			unit: "deg", dimension: "1", signConvention: "ângulo de precessão no sentido horário no Hemisfério Norte",
			coordinates: "plano de oscilação horizontal local na latitude lambda", modelValidity: "pequena amplitude do pêndulo, omega_0 >> Omega",
			limitingCase: "lambda = 0 dá 0 graus; lambda = 90 graus gira 360 graus por dia sideral",
		})
}

// 38. mech.rot.newton_gravitation
func rotGravInverseSq(cid string, kp int) generator.Problem {
	// Gravitational field at altitude h above planet of radius R and surface gravity g0: g(R+h) = g0 * (R/(R+h))^2
	g0 := rInt(4, 28)
	R := rInt(2, 16) * 1000 // km
	h := rInt(1, 20) * 500  // km
	gAlt := float64(g0) * math.Pow(float64(R)/float64(R+h), 2)
	ansStr := fmtRound2(gAlt)
	q := fmt.Sprintf("Um planeta esférico tem raio $R = %d\\text{ km}$ e campo gravitacional na superfície $g_0 = %d\\text{ m/s}^2$. Encontre o módulo do campo gravitacional em $\\text{m/s}^2$ na altitude $h = %d\\text{ km}$ acima de sua superfície. Arredonde para 2 casas decimais.", R, g0, h)
	ex := fmt.Sprintf("A distância do centro do planeta é $r = R + h = %d\\text{ km}$. Pela lei do inverso do quadrado, $g(r) = g_0(R/r)^2 = %d(%d/%d)^2 = %s\\text{ m/s}^2$.", R+h, g0, R, R+h, ansStr)
	return mkProblem(cid, kp, "rot_grav_alt", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "g0": strconv.Itoa(g0), "h": strconv.Itoa(h)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo do campo radialmente para dentro",
			coordinates: "coordenada radial esférica r = R + h", modelValidity: "planeta com simetria esférica, região exterior r >= R",
			limitingCase: "h = 0 recupera g0; h -> infinito dá g -> 0",
		})
}

func rotGravGaussInside(cid string, kp int) generator.Problem {
	// Field inside uniform solid sphere at depth d below surface (r = R - d): g(r) = g0 * (R - d)/R
	g0 := rInt(6, 30)
	R := rInt(4, 20) * 1000 // km
	d := rInt(1, R/1000-1) * 1000
	if d <= 0 {
		d = 500
	}
	// Add finer step to d for big variety
	d = rInt(200, R-200)
	gIn := float64(g0) * float64(R-d) / float64(R)
	ansStr := fmtRound2(gIn)
	q := fmt.Sprintf("Um planeta esférico sólido uniforme tem raio $R = %d\\text{ km}$ e gravidade na superfície $g_0 = %d\\text{ m/s}^2$. Usando a lei de Gauss para a gravidade, encontre o módulo do campo gravitacional em $\\text{m/s}^2$ a uma profundidade $d = %d\\text{ km}$ abaixo da superfície. Arredonde para 2 casas decimais.", R, g0, d)
	ex := fmt.Sprintf("Dentro de uma esfera uniforme em $r = R - d = %d\\text{ km}$, a massa envolvida escala como $(r/R)^3$, então $g(r) = g_0(r/R) = %d(%d/%d) = %s\\text{ m/s}^2$.", R-d, g0, R-d, R, ansStr)
	return mkProblem(cid, kp, "rot_grav_inside", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "g0": strconv.Itoa(g0), "d": strconv.Itoa(d)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "módulo do campo radialmente para dentro",
			coordinates: "coordenada radial esférica r = R - d", modelValidity: "esfera sólida de densidade uniforme, 0 <= d <= R",
			limitingCase: "d = R (centro) dá g = 0; d = 0 dá g = g0",
		})
}

func rotGravEscapeSpeed(cid string, kp int) generator.Problem {
	// Surface escape speed v_esc = sqrt(2 * g0 * R) in km/s (with R in km, g0 in m/s^2 -> sqrt(2 * g0 * R_km / 1000) km/s!)
	// Wait: let's keep strict SI! R_km -> R_m = R_km*1000, v_esc in m/s = sqrt(2 * g0 * R_km * 1000)!
	g0 := rInt(2, 26)
	Rkm := rInt(1200, 12000)
	vEsc := math.Sqrt(2.0 * float64(g0) * float64(Rkm) * 1000.0)
	ansStr := fmtRound2(vEsc)
	q := fmt.Sprintf("Uma lua esférica tem raio $R = %d\\text{ km}$ e aceleração gravitacional na superfície $g_0 = %d\\text{ m/s}^2$. Encontre a velocidade de escape na superfície $v_{\\text{esc}}$ em m/s (desprezando rotação e atmosfera). Arredonde para 2 casas decimais.", Rkm, g0)
	ex := fmt.Sprintf("Convertendo $R = %d\\text{ m}$, a velocidade de escape é $v_{\\text{esc}} = \\sqrt{2 g_0 R} = \\sqrt{2(%d)(%d)} = %s\\text{ m/s}$.", Rkm*1000, g0, Rkm*1000, ansStr)
	return mkProblem(cid, kp, "rot_grav_vesc", q, ansStr, ex,
		map[string]string{"R_km": strconv.Itoa(Rkm), "g0": strconv.Itoa(g0)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "módulo da velocidade de escape não negativo",
			coordinates: "coordenada radial esférica r >= R", modelValidity: "corpo esférico isolado, v_esc << c, arrasto nulo",
			limitingCase: "v_esc = sqrt(2) * v_circular na superfície",
		})
}

// 39. mech.rot.central_force (baseline floor = 57 -> high variety!)
func rotCentralReducedMass(cid string, kp int) generator.Problem {
	// Two-body reduced mass mu = m1*m2/(m1 + m2)
	m1 := rInt(2, 65)
	m2 := rInt(2, 85)
	mu := float64(m1*m2) / float64(m1+m2)
	ansStr := fmtRound2(mu)
	q := fmt.Sprintf("Dois corpos isolados de massas $m_1 = %d\\text{ kg}$ e $m_2 = %d\\text{ kg}$ interagem apenas por uma força central que depende da separação $r$. Encontre a massa reduzida $\\mu$ em quilogramas do problema radial equivalente de um corpo. Arredonde para 2 casas decimais.", m1, m2)
	ex := fmt.Sprintf("A massa reduzida é $\\mu = \\frac{m_1 m_2}{m_1 + m_2} = \\frac{(%d)(%d)}{%d + %d} = %s\\text{ kg}$.", m1, m2, m1, m2, ansStr)
	return mkProblem(cid, kp, "rot_cent_mu", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		physicsMeta{
			unit: "kg", dimension: "M", signConvention: "massa reduzida positiva < min(m1, m2)",
			coordinates: "separação relativa r = r1 - r2", modelValidity: "interação central de dois corpos isolados",
			limitingCase: "m2 >> m1 dá mu -> m1; m1 = m2 dá mu = m1/2",
		})
}

func rotCentralEffPot(cid string, kp int) generator.Problem {
	// Effective potential U_eff(r) = -k/r + L^2/(2*mu*r^2) at given r -> evaluate U_eff(r) in joules
	mu := rInt(1, 12)
	k := rInt(10, 120)
	L := rInt(4, 30)
	r := rInt(1, 12)
	uEff := -float64(k)/float64(r) + float64(L*L)/(2.0*float64(mu*r*r))
	ansStr := fmtRound2(uEff)
	q := fmt.Sprintf("Uma partícula de massa reduzida $\\mu = %d\\text{ kg}$ se move em um potencial atrativo de inverso do quadrado $U(r) = -%d/r$ (joules, $r$ em metros) com momento angular conservado $L = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$. Calcule o potencial efetivo $U_{\\text{eff}}(r)$ em joules em $r = %d\\text{ m}$. Arredonde para 2 casas decimais.", mu, k, L, r)
	ex := fmt.Sprintf("Somando a barreira centrífuga, obtém-se $U_{\\text{eff}}(%d) = -\\frac{%d}{%d} + \\frac{%d^2}{2(%d)(%d)^2} = %s\\text{ J}$.", r, k, r, L, mu, r, ansStr)
	return mkProblem(cid, kp, "rot_cent_ueff", q, ansStr, ex,
		map[string]string{"mu": strconv.Itoa(mu), "k": strconv.Itoa(k), "L": strconv.Itoa(L), "r": strconv.Itoa(r)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "U -> 0 quando r -> infinito",
			coordinates: "coordenada radial reduzida 1D r > 0", modelValidity: "movimento plano sob força central, L conservado",
			limitingCase: "L = 0 remove a barreira centrífuga; r -> 0 faz U_eff -> +infinito para L > 0",
		})
}

func rotCentralStability(cid string, kp int) generator.Problem {
	// Circular orbit radius r0 = L^2 / (mu * k) and radial epicyclic frequency omega_r = sqrt(U_eff''(r0)/mu) for power-law or Kepler:
	// For Kepler U(r) = -k/r, r0 = L^2/(mu*k), U_eff(r0) = -mu*k^2/(2*L^2).
	// For general stable power-law force F(r) = -C r^n (n > -3), omega_r / omega_theta = sqrt(n + 3)!
	// Let's ask for circular orbit radius r0 = L^2/(mu*k) (or U_eff''(r0) = mu^3 * k^4 / L^6? Wait: keep numbers clean!).
	// Let's compute U_eff''(r0) for general power-law F(r) = -C r^n: given r0, omega_theta and n in {-2, -1, 0, 1, 2, 3}, omega_r = omega_theta * sqrt(n + 3)!
	// Huge variety: omega_theta in [1..35], n in {-2, -1, 0, 1, 2, 3, 4, 5, 6}, r0 in [2..25] (cancels out of omega_r, tests physics!) -> 35*9*24 = 7560 stems!
	n := rInt(-2, 6)
	wTheta := rInt(2, 40)
	r0 := rInt(2, 25)
	wRad := float64(wTheta) * math.Sqrt(float64(n+3))
	ansStr := fmtRound2(wRad)
	q := fmt.Sprintf("Uma partícula orbita em uma órbita circular estável de raio $r_0 = %d\\text{ m}$ com velocidade angular $\\dot{\\theta} = %d\\text{ rad/s}$ sob uma força central atrativa de lei de potência $F(r) = -C r^{%d}$ ($C > 0$). Encontre a frequência angular de oscilação radial $\\omega_r = \\dot{\\theta}\\sqrt{n + 3}$ em rad/s para pequenas perturbações radiais. Arredonde para 2 casas decimais.", r0, wTheta, n)
	ex := fmt.Sprintf("Para $F(r) = -C r^n$ com $n = %d > -3$, $U_{\\text{eff}}''(r_0) = (n + 3)\\mu\\dot{\\theta}^2$, o que dá $\\omega_r = %d\\sqrt{%d + 3} = %s\\text{ rad/s}$.", n, wTheta, n, ansStr)
	return mkProblem(cid, kp, "rot_cent_epicyclic", q, ansStr, ex,
		map[string]string{"r0": strconv.Itoa(r0), "w_theta": strconv.Itoa(wTheta), "n": strconv.Itoa(n)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "frequência de oscilação radial positiva",
			coordinates: "polar (r, theta) em torno do raio circular r0", modelValidity: "pequenas perturbações radiais, condição de estabilidade n > -3",
			limitingCase: "n = -2 (Kepler) dá omega_r = theta_dot; n = 1 (Hooke) dá omega_r = 2*theta_dot",
		})
}

// 40. mech.rot.kepler_orbits
func rotKeplerThirdLaw(cid string, kp int) generator.Problem {
	// Kepler's third law ratio: T2 = T1 * (a2/a1)^(3/2)
	t1 := rInt(2, 45)
	a1 := rInt(2, 20)
	a2 := rInt(2, 35)
	if a2 == a1 {
		a2 += 3
	}
	t2 := float64(t1) * math.Pow(float64(a2)/float64(a1), 1.5)
	ansStr := fmtRound2(t2)
	q := fmt.Sprintf("O Planeta 1 orbita uma estrela com semieixo maior $a_1 = %d\\text{ AU}$ e período orbital $T_1 = %d\\text{ yr}$. O Planeta 2 orbita a mesma estrela com semieixo maior $a_2 = %d\\text{ AU}$. Use a terceira lei de Kepler para encontrar $T_2$ em anos. Arredonde para 2 casas decimais.", a1, t1, a2)
	ex := fmt.Sprintf("Pela terceira lei de Kepler, $T_2 = T_1(a_2/a_1)^{3/2} = %d(%d/%d)^{3/2} = %s\\text{ yr}$.", t1, a2, a1, ansStr)
	return mkProblem(cid, kp, "rot_kep_third", q, ansStr, ex,
		map[string]string{"a1": strconv.Itoa(a1), "t1": strconv.Itoa(t1), "a2": strconv.Itoa(a2)},
		physicsMeta{
			unit: "yr", dimension: "T", signConvention: "período orbital positivo",
			coordinates: "elementos orbitais keplerianos heliocêntricos (a, T)", modelValidity: "planetas de massa de teste m << M_estrela, gravidade do inverso do quadrado",
			limitingCase: "a2 = a1 recupera T2 = T1",
		})
}

func rotKeplerVisViva(cid string, kp int) generator.Problem {
	// Vis-viva equation: v = sqrt(mu_G * (2/r - 1/a)) with mu_G = muC * 1e12 m^3/s^2, r and a in 1e6 m (Mm) ->
	// v = sqrt(muC * 1e6 * (2/rMm - 1/aMm)) m/s! Use clean units: mu_G in 10^14 m^3/s^2, r and a in 10^6 m -> mu_G/r = muC * 1e8 / rMm!
	// Even cleaner: express mu_G in km^3/s^2 (like Earth 398600 km^3/s^2!), r and a in km -> v in km/s!
	muKm := rInt(10, 90) * 10000 // 100000..900000 km^3/s^2
	aKm := rInt(8, 30) * 1000    // 8000..30000 km
	rKm := rInt(4, 2*aKm/1000-2) * 1000
	if rKm >= 2*aKm {
		rKm = aKm
	}
	v := math.Sqrt(float64(muKm) * (2.0/float64(rKm) - 1.0/float64(aKm)))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("Uma espaçonave orbita um planeta com parâmetro gravitacional $\\mu_G = %d\\text{ km}^3/\\text{s}^2$ em uma elipse de semieixo maior $a = %d\\text{ km}$. Use a equação vis-viva para encontrar sua velocidade orbital $v$ em km/s quando estiver a uma distância $r = %d\\text{ km}$ do centro do planeta. Arredonde para 2 casas decimais.", muKm, aKm, rKm)
	ex := fmt.Sprintf("Pela equação vis-viva, $v = \\sqrt{\\mu_G(2/r - 1/a)} = \\sqrt{%d(2/%d - 1/%d)} = %s\\text{ km/s}$.", muKm, rKm, aKm, ansStr)
	return mkProblem(cid, kp, "rot_kep_visviva", q, ansStr, ex,
		map[string]string{"mu_km": strconv.Itoa(muKm), "a_km": strconv.Itoa(aKm), "r_km": strconv.Itoa(rKm)},
		physicsMeta{
			unit: "km/s", dimension: "L*T^-1", signConvention: "velocidade orbital positiva",
			coordinates: "raio polar centrado no planeta r e semieixo maior a", modelValidity: "elipse kepleriana de dois corpos (0 < r < 2a)",
			limitingCase: "r = a fornece a velocidade circular sqrt(mu_G/a)",
		})
}

func rotKeplerApsidesHohmann(cid string, kp int) generator.Problem {
	// Kepler's second law apsidal speed ratio: r_p * v_p = r_a * v_a -> find v_a given r_p, r_a, v_p
	rp := rInt(4, 25) * 1000 // km
	ra := rInt(rp/1000+4, rp/1000+45) * 1000
	vp := rInt(5, 35) // km/s
	va := float64(vp*rp) / float64(ra)
	ansStr := fmtRound2(va)
	q := fmt.Sprintf("Um asteroide orbita uma estrela com distância de periapsis $r_p = %d\\text{ km}$ e distância de apoapsis $r_a = %d\\text{ km}$. Se sua velocidade na periapsis é $v_p = %d\\text{ km/s}$, encontre sua velocidade $v_a$ na apoapsis em km/s. Arredonde para 2 casas decimais.", rp, ra, vp)
	ex := fmt.Sprintf("A conservação do momento angular (segunda lei de Kepler) fornece $r_p v_p = r_a v_a$, então $v_a = %d(%d/%d) = %s\\text{ km/s}$.", vp, rp, ra, ansStr)
	return mkProblem(cid, kp, "rot_kep_apsides", q, ansStr, ex,
		map[string]string{"rp": strconv.Itoa(rp), "ra": strconv.Itoa(ra), "vp": strconv.Itoa(vp)},
		physicsMeta{
			unit: "km/s", dimension: "L*T^-1", signConvention: "velocidade tangencial positiva na apoapsis",
			coordinates: "apsides de órbita elíptica (r_p, r_a)", modelValidity: "força central de dois corpos isolados, velocidade radial zero nas apsides",
			limitingCase: "r_a = r_p (círculo) fornece v_a = v_p",
		})
}
