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
	q := fmt.Sprintf("A force $\\mathbf{F} = (%d, %d, 0)\\text{ N}$ acts on a particle located at $\\mathbf{r} = (%d, %d, 0)\\text{ m}$ relative to the origin. What is the z-component of torque $\\tau_z$ in $\\text{N}\\cdot\\text{m}$ about the origin? (enter a number)", fx, fy, x, y)
	ex := fmt.Sprintf("Computing the cross product gives $\\tau_z = x F_y - y F_x = (%d)(%d) - (%d)(%d) = %d\\text{ N}\\cdot\\text{m}$.", x, fy, y, fx, tz)
	return mkProblem(cid, kp, "rot_torque_z", q, strconv.Itoa(tz), ex,
		map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "fx": strconv.Itoa(fx), "fy": strconv.Itoa(fy)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "+z counterclockwise by right-hand rule",
			coordinates: "3D Cartesian (x, y, z) with motion in xy-plane", modelValidity: "fixed inertial origin",
			limitingCase: "F parallel to r gives tau_z = 0",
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
	q := fmt.Sprintf("A particle of mass $m = %d\\text{ kg}$ passes through $\\mathbf{r} = (%d, %d, 0)\\text{ m}$ with velocity $\\mathbf{v} = (%d, %d, 0)\\text{ m/s}$. What is the z-component of its angular momentum $L_z$ in $\\text{kg}\\cdot\\text{m}^2/\\text{s}$ about the origin? (enter a number)", m, x, y, vx, vy)
	ex := fmt.Sprintf("Using $\\mathbf{L} = \\mathbf{r} \\times m\\mathbf{v}$, $L_z = %d((%d)(%d) - (%d)(%d)) = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$.", m, x, vy, y, vx, lz)
	return mkProblem(cid, kp, "rot_angmom_z", q, strconv.Itoa(lz), ex,
		map[string]string{"m": strconv.Itoa(m), "x": strconv.Itoa(x), "y": strconv.Itoa(y), "vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy)},
		physicsMeta{
			unit: "kg*m^2/s", dimension: "M*L^2*T^-1", signConvention: "+z counterclockwise by right-hand rule",
			coordinates: "3D Cartesian (x, y, z) in xy-plane", modelValidity: "point particle, non-relativistic momentum p = m*v",
			limitingCase: "v parallel to r gives L_z = 0",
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
	q := fmt.Sprintf("A puck of mass $m = %d\\text{ kg}$ orbits on a frictionless table at radius $r_1 = %d\\text{ m}$ and speed $v_1 = %d\\text{ m/s}$, tethered by a string passing through a center hole. The string is pulled slowly inward until the orbit radius is $r_2 = %d\\text{ m}$. Find the puck's new orbital speed $v_2$ in m/s. Round to 2 decimal places.", m, r1, v1, r2)
	ex := fmt.Sprintf("The purely radial tension exerts zero torque about the hole, conserving $L = m r v$. Thus $v_2 = v_1 (r_1/r_2) = %d(%d/%d) = %s\\text{ m/s}$.", v1, r1, r2, ansStr)
	return mkProblem(cid, kp, "rot_angmom_pull", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "r1": strconv.Itoa(r1), "v1": strconv.Itoa(v1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "positive tangential orbital speed",
			coordinates: "polar (r, theta)", modelValidity: "frictionless table, purely radial central tension",
			limitingCase: "r2 = r1 leaves v2 = v1",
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
	q := fmt.Sprintf("Three point masses are mounted on a massless rigid frame at perpendicular distances from a fixed spin axis: $m_1 = %d\\text{ kg}$ at $r_1 = %d\\text{ m}$, $m_2 = %d\\text{ kg}$ at $r_2 = %d\\text{ m}$ and $m_3 = %d\\text{ kg}$ at $r_3 = %d\\text{ m}$. What is the total moment of inertia $I$ in $\\text{kg}\\cdot\\text{m}^2$ about this axis? (enter a number)", m1, r1, m2, r2, m3, r3)
	ex := fmt.Sprintf("Summing $m_i r_i^2$ gives $I = %d(%d)^2 + %d(%d)^2 + %d(%d)^2 = %d\\text{ kg}\\cdot\\text{m}^2$.", m1, r1, m2, r2, m3, r3, I)
	return mkProblem(cid, kp, "rot_inertia_discrete", q, strconv.Itoa(I), ex,
		map[string]string{"m1": strconv.Itoa(m1), "r1": strconv.Itoa(r1), "m2": strconv.Itoa(m2), "r2": strconv.Itoa(r2), "m3": strconv.Itoa(m3), "r3": strconv.Itoa(r3)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "nonnegative moment of inertia",
			coordinates: "perpendicular radial distances from spin axis", modelValidity: "rigid massless frame, point masses",
			limitingCase: "all r_i = 0 gives I = 0",
		})
}

func rotInertiaParallelAxis(cid string, kp int) generator.Problem {
	// Solid disk (I_cm = 1/2 M R^2) shifted by parallel distance d: I = 0.5*M*R^2 + M*d^2
	M := rInt(2, 30)
	R := rInt(1, 12)
	d := rInt(1, 12)
	I := 0.5*float64(M*R*R) + float64(M*d*d)
	ansStr := fmtRound2(I)
	q := fmt.Sprintf("A uniform solid disk of mass $M = %d\\text{ kg}$ and radius $R = %d\\text{ m}$ ($I_{\\text{cm}} = \\frac{1}{2} M R^2$) rotates about a parallel axis displaced by distance $d = %d\\text{ m}$ from its center. Find its moment of inertia $I$ in $\\text{kg}\\cdot\\text{m}^2$ about this offset axis. Round to 2 decimal places.", M, R, d)
	ex := fmt.Sprintf("By the parallel-axis theorem, $I = \\frac{1}{2} M R^2 + M d^2 = \\frac{1}{2}(%d)(%d)^2 + (%d)(%d)^2 = %s\\text{ kg}\\cdot\\text{m}^2$.", M, R, M, d, ansStr)
	return mkProblem(cid, kp, "rot_inertia_steiner", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "R": strconv.Itoa(R), "d": strconv.Itoa(d)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "nonnegative rotational inertia",
			coordinates: "parallel axis offset d from CM", modelValidity: "rigid uniform solid disk, parallel axis",
			limitingCase: "d = 0 recovers I_cm = 0.5*M*R^2",
		})
}

func rotInertiaPerpAxis(cid string, kp int) generator.Problem {
	// Rectangular lamina of mass M, sides a and b -> I_x = M*b^2/12, I_y = M*a^2/12, perpendicular I_z = M*(a^2 + b^2)/12
	M := rInt(3, 36)
	a := rInt(2, 16)
	b := rInt(2, 16)
	Iz := float64(M*(a*a+b*b)) / 12.0
	ansStr := fmtRound2(Iz)
	q := fmt.Sprintf("A thin uniform rectangular plate of mass $M = %d\\text{ kg}$ has edge lengths $a = %d\\text{ m}$ along x and $b = %d\\text{ m}$ along y. Using the perpendicular-axis theorem ($I_z = I_x + I_y$ with $I_x = M b^2/12$ and $I_y = M a^2/12$), find $I_z$ in $\\text{kg}\\cdot\\text{m}^2$ through its center perpendicular to the plate. Round to 2 decimal places.", M, a, b)
	ex := fmt.Sprintf("Summing in-plane moments gives $I_z = \\frac{1}{12} M (a^2 + b^2) = \\frac{1}{12}(%d)(%d^2 + %d^2) = %s\\text{ kg}\\cdot\\text{m}^2$.", M, a, b, ansStr)
	return mkProblem(cid, kp, "rot_inertia_perp", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "nonnegative moment of inertia",
			coordinates: "Cartesian axes centered on thin xy-lamina", modelValidity: "zero-thickness planar lamina",
			limitingCase: "b -> 0 recovers thin rod moment M*a^2/12",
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
	q := fmt.Sprintf("A hanging block of mass $m = %d\\text{ kg}$ unwinds a massless cord wrapped around a uniform solid-cylinder flywheel of mass $M = %d\\text{ kg}$ and radius $R = %d\\text{ m}$ ($I = \\frac{1}{2} M R^2$, frictionless axle, $g = 10\\text{ m/s}^2$). Find the downward acceleration $a$ of the block in $\\text{m/s}^2$. Round to 2 decimal places.", m, M, R)
	ex := fmt.Sprintf("Combining $mg - T = ma$, $TR = I(a/R) = \\frac{1}{2} M R a$ yields $a = m g / (m + M/2) = %d(10)/(%d + %.1f) = %s\\text{ m/s}^2$.", m, m, 0.5*float64(M), ansStr)
	return mkProblem(cid, kp, "rot_roll_flywheel", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "M": strconv.Itoa(M), "R": strconv.Itoa(R), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+a downward for hanging mass",
			coordinates: "1D drop coupled to cylinder angle via a = R*alpha", modelValidity: "no cord slip on cylinder, frictionless axle",
			limitingCase: "M -> 0 recovers free fall a = g",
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
		{"solid sphere", 2, 5, "2/5"},
		{"solid cylinder", 1, 2, "1/2"},
		{"hollow spherical shell", 2, 3, "2/3"},
		{"thin hoop", 1, 1, "1"},
	}
	sh := shapes[rInt(0, len(shapes)-1)]
	M := rInt(2, 30)
	h := rInt(2, 60)
	g := 10.0
	beta := float64(sh.bNum) / float64(sh.bDen)
	v := math.Sqrt(2.0 * g * float64(h) / (1.0 + beta))
	ansStr := fmtRound2(v)
	q := fmt.Sprintf("A uniform %s of mass $M = %d\\text{ kg}$ ($I_{\\text{cm}} = (%s) M R^2$) starts from rest and rolls without slipping down a ramp through vertical height $h = %d\\text{ m}$ ($g = 10\\text{ m/s}^2$). Find its center-of-mass speed $v_{\\text{cm}}$ at the bottom in m/s. Round to 2 decimal places.", sh.name, M, sh.label, h)
	ex := fmt.Sprintf("Energy conservation $M g h = \\frac{1}{2} M (1 + \\beta) v_{\\text{cm}}^2$ with $\\beta = %s$ gives $v_{\\text{cm}} = \\sqrt{2(10)(%d)/(1 + %s)} = %s\\text{ m/s}$.", sh.label, h, sh.label, ansStr)
	return mkProblem(cid, kp, "rot_roll_speed", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "h": strconv.Itoa(h), "b_num": strconv.Itoa(sh.bNum), "b_den": strconv.Itoa(sh.bDen), "g": "10"},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "positive bottom translational speed",
			coordinates: "vertical drop h and rolling contact v_cm = R*omega", modelValidity: "pure rolling without slipping, static friction does zero work",
			limitingCase: "beta -> 0 recovers frictionless sliding sqrt(2gh)",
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
		{"solid sphere", 2, 5, "2/5"},
		{"solid cylinder", 1, 2, "1/2"},
		{"hollow spherical shell", 2, 3, "2/3"},
		{"thin hoop", 1, 1, "1"},
	}
	sh := shapes[rInt(0, len(shapes)-1)]
	M := rInt(3, 40)
	deg := rInt(15, 65)
	g := 10.0
	beta := float64(sh.bNum) / float64(sh.bDen)
	rad := float64(deg) * math.Pi / 180.0
	fs := (beta / (1.0 + beta)) * float64(M) * g * math.Sin(rad)
	ansStr := fmtRound2(fs)
	q := fmt.Sprintf("A uniform %s of mass $M = %d\\text{ kg}$ ($I_{\\text{cm}} = (%s) M R^2$) rolls without slipping down a rough plane inclined at $\\theta = %d^\\circ$ ($g = 10\\text{ m/s}^2$). Find the static friction force $f_s$ in newtons acting up the ramp. Round to 2 decimal places.", sh.name, M, sh.label, deg)
	ex := fmt.Sprintf("Solving $M g\\sin\\theta - f_s = M a$ with $f_s = \\beta M a$ yields $f_s = \\frac{\\beta}{1 + \\beta} M g\\sin\\theta = \\frac{%s}{1 + %s}(%d)(10)\\sin(%d^\\circ) = %s\\text{ N}$.", sh.label, sh.label, M, deg, ansStr)
	return mkProblem(cid, kp, "rot_roll_friction", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "deg": strconv.Itoa(deg), "b_num": strconv.Itoa(sh.bNum), "b_den": strconv.Itoa(sh.bDen), "g": "10"},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "positive static friction directed up the ramp",
			coordinates: "rotated ramp coordinates with a_cm = R*alpha", modelValidity: "pure rolling without slipping (mu_s >= beta/(1+beta) tan theta)",
			limitingCase: "theta -> 0 gives f_s -> 0",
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
	q := fmt.Sprintf("Two point masses are rigidly mounted in the xy-plane: $m_1 = %d\\text{ kg}$ at $(%d, %d, 0)\\text{ m}$ and $m_2 = %d\\text{ kg}$ at $(%d, %d, 0)\\text{ m}$. What is the off-diagonal product of inertia $I_{xy}$ in $\\text{kg}\\cdot\\text{m}^2$? (enter a number)", m1, x1, y1, m2, x2, y2)
	ex := fmt.Sprintf("By definition, $I_{xy} = -\\sum m_\\alpha x_\\alpha y_\\alpha = -(%d(%d)(%d) + %d(%d)(%d)) = %d\\text{ kg}\\cdot\\text{m}^2$.", m1, x1, y1, m2, x2, y2, ixy)
	return mkProblem(cid, kp, "rot_tensor_ixy", q, strconv.Itoa(ixy), ex,
		map[string]string{"m1": strconv.Itoa(m1), "x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "m2": strconv.Itoa(m2), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "I_xy = -sum m*x*y (signed)",
			coordinates: "body-fixed Cartesian (x, y, z)", modelValidity: "discrete rigid point-mass assembly",
			limitingCase: "symmetric mass pairs across x=0 or y=0 give I_xy = 0",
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
	q := fmt.Sprintf("The upper-left xy-block of a planar rigid body's inertia tensor has $I_{xx} = %d\\text{ kg}\\cdot\\text{m}^2$, $I_{yy} = %d\\text{ kg}\\cdot\\text{m}^2$ and $I_{xy} = %d\\text{ kg}\\cdot\\text{m}^2$ (with $I_{xz} = I_{yz} = 0$). Find the larger in-plane principal moment of inertia in $\\text{kg}\\cdot\\text{m}^2$. Round to 2 decimal places.", ixx, iyy, ixy)
	ex := fmt.Sprintf("Eigenvalues of the symmetric 2 by 2 block are $\\frac{I_{xx}+I_{yy}}{2} \\pm \\frac{1}{2}\\sqrt{(I_{xx}-I_{yy})^2 + 4 I_{xy}^2}$, giving larger principal moment %s $\\text{kg}\\cdot\\text{m}^2$.", ansStr)
	return mkProblem(cid, kp, "rot_tensor_eigmax", q, ansStr, ex,
		map[string]string{"ixx": strconv.Itoa(ixx), "iyy": strconv.Itoa(iyy), "ixy": strconv.Itoa(ixy)},
		physicsMeta{
			unit: "kg*m^2", dimension: "M*L^2", signConvention: "positive principal eigenvalue",
			coordinates: "body-fixed principal-axis diagonalization", modelValidity: "real symmetric positive-semidefinite inertia tensor",
			limitingCase: "I_xy = 0 gives max(I_xx, I_yy)",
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
	q := fmt.Sprintf("A rigid body with principal moments $I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$ and $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$ rotates with body-frame angular velocity $\\boldsymbol{\\omega} = (%d, %d, %d)\\text{ rad/s}$. Find its rotational kinetic energy $K_{\\text{rot}}$ in joules. Round to 2 decimal places.", I1, I2, I3, w1, w2, w3)
	ex := fmt.Sprintf("In principal coordinates, $K_{\\text{rot}} = \\frac{1}{2}(I_1\\omega_1^2 + I_2\\omega_2^2 + I_3\\omega_3^2) = \\frac{1}{2}(%d(%d)^2 + %d(%d)^2 + %d(%d)^2) = %s\\text{ J}$.", I1, w1, I2, w2, I3, w3, ansStr)
	return mkProblem(cid, kp, "rot_tensor_ke", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w1": strconv.Itoa(w1), "w2": strconv.Itoa(w2), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "nonnegative rotational kinetic energy",
			coordinates: "principal-axis body frame (e1, e2, e3)", modelValidity: "rigid body rotating about fixed point or CM",
			limitingCase: "pure spin about axis 3 gives 1/2 I3 w3^2",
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
	q := fmt.Sprintf("A torque-free symmetric top ($I_1 = I_2 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$) spins with constant axial component $\\omega_3 = %d\\text{ rad/s}$. Find the body-frame precession angular frequency $\\Omega_p = \\frac{I_3 - I_1}{I_1}\\omega_3$ in rad/s. Round to 2 decimal places.", I1, I3, w3)
	ex := fmt.Sprintf("Substituting into Euler's symmetric-top precession formula gives $\\Omega_p = \\frac{%d - %d}{%d}(%d) = %s\\text{ rad/s}$.", I3, I1, I1, w3, ansStr)
	return mkProblem(cid, kp, "rot_euler_precess", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I3": strconv.Itoa(I3), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "signed body-frame precession rate around e3",
			coordinates: "principal-axis body frame (e1, e2, e3)", modelValidity: "torque-free symmetric top (I1 = I2, I3 <= 2*I1)",
			limitingCase: "spherical top I3 = I1 gives Omega_p = 0",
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
	q := fmt.Sprintf("An asymmetric rigid body with principal moments $I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$ and $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$ tumbles torque-free. At an instant when $\\omega_2 = %d\\text{ rad/s}$ and $\\omega_3 = %d\\text{ rad/s}$, find $\\dot{\\omega}_1$ in $\\text{rad/s}^2$. Round to 2 decimal places.", I1, I2, I3, w2, w3)
	ex := fmt.Sprintf("Euler's first torque-free equation gives $\\dot{\\omega}_1 = \\frac{I_2 - I_3}{I_1}\\omega_2\\omega_3 = \\frac{%d - %d}{%d}(%d)(%d) = %s\\text{ rad/s}^2$.", I2, I3, I1, w2, w3, ansStr)
	return mkProblem(cid, kp, "rot_euler_w1dot", q, ansStr, ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w2": strconv.Itoa(w2), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "rad/s^2", dimension: "T^-2", signConvention: "component along principal axis 1",
			coordinates: "principal-axis body frame (e1, e2, e3)", modelValidity: "torque-free rigid body, I1 < I2 < I3 <= I1 + I2",
			limitingCase: "I2 = I3 or w2*w3 = 0 gives w1_dot = 0",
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
	q := fmt.Sprintf("Bearings force an asymmetric rotor ($I_1 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_2 = %d\\text{ kg}\\cdot\\text{m}^2$, $I_3 = %d\\text{ kg}\\cdot\\text{m}^2$) to spin at constant body-frame angular velocity with $\\omega_1 = %d\\text{ rad/s}$ and $\\omega_3 = %d\\text{ rad/s}$ ($\\dot{\\boldsymbol{\\omega}} = \\mathbf{0}$). What steady external torque component $\\tau_2$ in $\\text{N}\\cdot\\text{m}$ must the bearings supply? (enter a number)", I1, I2, I3, w1, w3)
	ex := fmt.Sprintf("With $\\dot{\\omega}_2 = 0$, Euler's second equation gives $\\tau_2 = -(I_3 - I_1)\\omega_3\\omega_1 = (%d - %d)(%d)(%d) = %d\\text{ N}\\cdot\\text{m}$.", I1, I3, w3, w1, tau2)
	return mkProblem(cid, kp, "rot_euler_tau2", q, strconv.Itoa(tau2), ex,
		map[string]string{"I1": strconv.Itoa(I1), "I2": strconv.Itoa(I2), "I3": strconv.Itoa(I3), "w1": strconv.Itoa(w1), "w3": strconv.Itoa(w3)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "torque component along principal axis 2",
			coordinates: "principal-axis body frame (e1, e2, e3)", modelValidity: "constant angular velocity forced by rigid bearings",
			limitingCase: "spinning along a single principal axis gives tau_2 = 0",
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
	q := fmt.Sprintf("A cylindrical tank of radius $R = %d\\text{ m}$ filled with water spins steadily about its vertical axis at $\\Omega = %d\\text{ rad/s}$ ($g = 10\\text{ m/s}^2$). Find the equilibrium height difference $\\Delta z = z(R) - z(0)$ in meters between the water at the rim and at the center. Round to 2 decimal places.", R, w)
	ex := fmt.Sprintf("In the co-rotating frame, the equipotential surface satisfies $g z - \\frac{1}{2}\\Omega^2 r^2 = \\text{const}$, so $\\Delta z = \\Omega^2 R^2/(2g) = (%d)^2(%d)^2/20 = %s\\text{ m}$.", w, R, ansStr)
	return mkProblem(cid, kp, "rot_noninert_bucket", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "Omega": strconv.Itoa(w), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+z vertically upward",
			coordinates: "cylindrical co-rotating frame (r, z)", modelValidity: "steady rigid-body fluid rotation, incompressible fluid",
			limitingCase: "Omega = 0 gives flat surface Delta z = 0",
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
	q := fmt.Sprintf("A horizontal turntable rotates steadily counterclockwise about $+z$ at $\\Omega = %d\\text{ rad/s}$. A puck of mass $m = %d\\text{ kg}$ at position $(%d, 0, 0)\\text{ m}$ slides along the rotating x-axis with velocity $v_x' = %d\\text{ m/s}$. What is the y-component of the Coriolis force $F_{\\text{Cor},y}$ in newtons in the turntable frame? (enter a number)", w, m, r, vr)
	ex := fmt.Sprintf("Using $\\mathbf{F}_{\\text{Cor}} = -2 m (\\boldsymbol{\\Omega} \\times \\mathbf{v}')$, with $\\hat{\\mathbf{k}}\\times\\hat{\\mathbf{i}} = \\hat{\\mathbf{j}}$, $F_{\\text{Cor},y} = -2(%d)(%d)(%d) = %d\\text{ N}$.", m, w, vr, fCorY)
	return mkProblem(cid, kp, "rot_noninert_coriolis", q, strconv.Itoa(fCorY), ex,
		map[string]string{"Omega": strconv.Itoa(w), "m": strconv.Itoa(m), "r": strconv.Itoa(r), "vx": strconv.Itoa(vr)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "+y counterclockwise tangent in rotating frame",
			coordinates: "rotating Cartesian frame (x', y', z')", modelValidity: "constant angular velocity Omega along +z",
			limitingCase: "vx' = 0 gives zero Coriolis force",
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
	q := fmt.Sprintf("A bead of mass $m = %d\\text{ kg}$ slides on a frictionless vertical circular hoop of radius $R = %d\\text{ m}$ spinning about its vertical diameter at $\\Omega = %d\\text{ rad/s}$ ($g = 10\\text{ m/s}^2$). Find the stable equilibrium height $h_{\\text{eq}} = R(1 - \\cos\\theta)$ in meters above the bottom of the hoop. Round to 2 decimal places.", m, R, w)
	ex := fmt.Sprintf("Minimizing $U_{\\text{eff}}(\\theta) = m g R(1 - \\cos\\theta) - \\frac{1}{2}m\\Omega^2 R^2\\sin^2\\theta$ gives $\\cos\\theta = g/(\\Omega^2 R)$. Thus $h_{\\text{eq}} = R - g/\\Omega^2 = %d - 10/%d^2 = %s\\text{ m}$.", R, w, ansStr)
	return mkProblem(cid, kp, "rot_noninert_hoop", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "R": strconv.Itoa(R), "Omega": strconv.Itoa(w), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "height above lowest point of hoop",
			coordinates: "polar hoop angle theta in co-rotating frame", modelValidity: "Omega^2 > g/R (supercritical bifurcation)",
			limitingCase: "Omega -> sqrt(g/R)+ gives h_eq -> 0; Omega -> infinity gives h_eq -> R (equator)",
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
	q := fmt.Sprintf("On a planet rotating at $\\Omega = %.4f\\text{ rad/s}$, a horizontal projectile flies at speed $v_0 = %d\\text{ m/s}$ for $t = %d\\text{ s}$ at northern latitude $\\lambda = %d^\\circ$. Find the first-order lateral Coriolis deflection $\\Delta s = \\Omega v_0 t^2 \\sin\\lambda$ in meters. Round to 2 decimal places.", om, v0, t, deg)
	ex := fmt.Sprintf("Substituting $\\Omega = %.4f\\text{ rad/s}$, $v_0 = %d\\text{ m/s}$, $t = %d\\text{ s}$ and $\\lambda = %d^\\circ$ yields $\\Delta s = %.4f(%d)(%d)^2\\sin(%d^\\circ) = %s\\text{ m}$.", om, v0, t, deg, om, v0, t, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_horiz", q, ansStr, ex,
		map[string]string{"Omega": fmt.Sprintf("%.4f", om), "v0": strconv.Itoa(v0), "t": strconv.Itoa(t), "deg": strconv.Itoa(deg)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "positive rightward deflection in Northern Hemisphere",
			coordinates: "local tangent plane (East, North, Up)", modelValidity: "first-order in Omega (Omega*t << 1), zero drag",
			limitingCase: "lambda = 0 (equator) gives Delta s = 0",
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
	q := fmt.Sprintf("On a planet with rotation rate $\\Omega = %.4f\\text{ rad/s}$ and gravity $g = 10\\text{ m/s}^2$, a stone falls freely from rest for $t = %d\\text{ s}$ at latitude $\\lambda = %d^\\circ$ (neglect air drag). Find its eastward Coriolis deflection $\\Delta x = \\frac{1}{3}\\Omega g t^3\\cos\\lambda$ in meters. Round to 2 decimal places.", om, t, deg)
	ex := fmt.Sprintf("Evaluating $\\Delta x = \\frac{1}{3}(%.4f)(10)(%d)^3\\cos(%d^\\circ)$ gives %s m eastward.", om, t, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_drop_east", q, ansStr, ex,
		map[string]string{"Omega": fmt.Sprintf("%.4f", om), "t": strconv.Itoa(t), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x eastward",
			coordinates: "local tangent plane (East, North, Up)", modelValidity: "first-order in Omega, vacuum free fall",
			limitingCase: "lambda = 90 deg (pole) gives Delta x = 0; lambda = 0 (equator) maximizes Delta x",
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
	q := fmt.Sprintf("On a planet with sidereal rotation period $T_{\\text{sid}} = %d\\text{ h}$, a Foucault pendulum swings at northern latitude $\\lambda = %d^\\circ$. Through how many degrees does its plane of oscillation precess in $t = %d\\text{ h}$? Round to 2 decimal places.", tDay, deg, H)
	ex := fmt.Sprintf("The precession rate is $(360^\\circ / T_{\\text{sid}})\\sin\\lambda$, so over %d h the plane turns by $(360/%d)(%d)\\sin(%d^\\circ) = %s^\\circ$.", H, tDay, H, deg, ansStr)
	return mkProblem(cid, kp, "rot_cor_foucault", q, ansStr, ex,
		map[string]string{"t_sid": strconv.Itoa(tDay), "deg": strconv.Itoa(deg), "t": strconv.Itoa(H)},
		physicsMeta{
			unit: "deg", dimension: "1", signConvention: "clockwise precession angle in Northern Hemisphere",
			coordinates: "local horizontal swing plane at latitude lambda", modelValidity: "small pendulum amplitude, omega_0 >> Omega",
			limitingCase: "lambda = 0 gives 0 deg; lambda = 90 deg turns 360 deg per sidereal day",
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
	q := fmt.Sprintf("A spherical planet has radius $R = %d\\text{ km}$ and surface gravitational field $g_0 = %d\\text{ m/s}^2$. Find the gravitational field magnitude in $\\text{m/s}^2$ at altitude $h = %d\\text{ km}$ above its surface. Round to 2 decimal places.", R, g0, h)
	ex := fmt.Sprintf("Distance from the planet center is $r = R + h = %d\\text{ km}$. By the inverse-square law, $g(r) = g_0(R/r)^2 = %d(%d/%d)^2 = %s\\text{ m/s}^2$.", R+h, g0, R, R+h, ansStr)
	return mkProblem(cid, kp, "rot_grav_alt", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "g0": strconv.Itoa(g0), "h": strconv.Itoa(h)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "radially inward field magnitude",
			coordinates: "spherical radial coordinate r = R + h", modelValidity: "spherically symmetric planet, exterior region r >= R",
			limitingCase: "h = 0 recovers g0; h -> infinity gives g -> 0",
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
	q := fmt.Sprintf("A uniform solid spherical planet has radius $R = %d\\text{ km}$ and surface gravity $g_0 = %d\\text{ m/s}^2$. Using Gauss's law for gravity, find the gravitational field magnitude in $\\text{m/s}^2$ at depth $d = %d\\text{ km}$ below the surface. Round to 2 decimal places.", R, g0, d)
	ex := fmt.Sprintf("Inside a uniform sphere at $r = R - d = %d\\text{ km}$, enclosed mass scales as $(r/R)^3$, so $g(r) = g_0(r/R) = %d(%d/%d) = %s\\text{ m/s}^2$.", R-d, g0, R-d, R, ansStr)
	return mkProblem(cid, kp, "rot_grav_inside", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "g0": strconv.Itoa(g0), "d": strconv.Itoa(d)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "radially inward field magnitude",
			coordinates: "spherical radial coordinate r = R - d", modelValidity: "uniform-density solid sphere, 0 <= d <= R",
			limitingCase: "d = R (center) gives g = 0; d = 0 gives g = g0",
		})
}

func rotGravEscapeSpeed(cid string, kp int) generator.Problem {
	// Surface escape speed v_esc = sqrt(2 * g0 * R) in km/s (with R in km, g0 in m/s^2 -> sqrt(2 * g0 * R_km / 1000) km/s!)
	// Wait: let's keep strict SI! R_km -> R_m = R_km*1000, v_esc in m/s = sqrt(2 * g0 * R_km * 1000)!
	g0 := rInt(2, 26)
	Rkm := rInt(1200, 12000)
	vEsc := math.Sqrt(2.0 * float64(g0) * float64(Rkm) * 1000.0)
	ansStr := fmtRound2(vEsc)
	q := fmt.Sprintf("A spherical moon has radius $R = %d\\text{ km}$ and surface gravitational acceleration $g_0 = %d\\text{ m/s}^2$. Find the surface escape speed $v_{\\text{esc}}$ in m/s (neglecting rotation and atmosphere). Round to 2 decimal places.", Rkm, g0)
	ex := fmt.Sprintf("Converting $R = %d\\text{ m}$, escape speed is $v_{\\text{esc}} = \\sqrt{2 g_0 R} = \\sqrt{2(%d)(%d)} = %s\\text{ m/s}$.", Rkm*1000, g0, Rkm*1000, ansStr)
	return mkProblem(cid, kp, "rot_grav_vesc", q, ansStr, ex,
		map[string]string{"R_km": strconv.Itoa(Rkm), "g0": strconv.Itoa(g0)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "nonnegative escape speed magnitude",
			coordinates: "spherical radial coordinate r >= R", modelValidity: "isolated spherical body, v_esc << c, zero drag",
			limitingCase: "v_esc = sqrt(2) * v_circular at surface",
		})
}

// 39. mech.rot.central_force (baseline floor = 57 -> high variety!)
func rotCentralReducedMass(cid string, kp int) generator.Problem {
	// Two-body reduced mass mu = m1*m2/(m1 + m2)
	m1 := rInt(2, 65)
	m2 := rInt(2, 85)
	mu := float64(m1*m2) / float64(m1+m2)
	ansStr := fmtRound2(mu)
	q := fmt.Sprintf("Two isolated bodies of masses $m_1 = %d\\text{ kg}$ and $m_2 = %d\\text{ kg}$ interact solely via a central force depending on their separation $r$. Find the reduced mass $\\mu$ in kilograms of the equivalent one-body radial problem. Round to 2 decimal places.", m1, m2)
	ex := fmt.Sprintf("Reduced mass is $\\mu = \\frac{m_1 m_2}{m_1 + m_2} = \\frac{(%d)(%d)}{%d + %d} = %s\\text{ kg}$.", m1, m2, m1, m2, ansStr)
	return mkProblem(cid, kp, "rot_cent_mu", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		physicsMeta{
			unit: "kg", dimension: "M", signConvention: "positive reduced mass < min(m1, m2)",
			coordinates: "relative separation r = r1 - r2", modelValidity: "isolated two-body central interaction",
			limitingCase: "m2 >> m1 gives mu -> m1; m1 = m2 gives mu = m1/2",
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
	q := fmt.Sprintf("A particle of reduced mass $\\mu = %d\\text{ kg}$ moves in an attractive inverse-square potential $U(r) = -%d/r$ (joules, $r$ in meters) with conserved angular momentum $L = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$. Evaluate the effective potential $U_{\\text{eff}}(r)$ in joules at $r = %d\\text{ m}$. Round to 2 decimal places.", mu, k, L, r)
	ex := fmt.Sprintf("Adding the centrifugal barrier gives $U_{\\text{eff}}(%d) = -\\frac{%d}{%d} + \\frac{%d^2}{2(%d)(%d)^2} = %s\\text{ J}$.", r, k, r, L, mu, r, ansStr)
	return mkProblem(cid, kp, "rot_cent_ueff", q, ansStr, ex,
		map[string]string{"mu": strconv.Itoa(mu), "k": strconv.Itoa(k), "L": strconv.Itoa(L), "r": strconv.Itoa(r)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "U -> 0 as r -> infinity",
			coordinates: "1D reduced radial coordinate r > 0", modelValidity: "planar central-force motion, conserved L",
			limitingCase: "L = 0 removes centrifugal barrier; r -> 0 makes U_eff -> +infinity for L > 0",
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
	q := fmt.Sprintf("A particle orbits in a stable circular orbit of radius $r_0 = %d\\text{ m}$ at angular speed $\\dot{\\theta} = %d\\text{ rad/s}$ under an attractive power-law central force $F(r) = -C r^{%d}$ ($C > 0$). Find the radial oscillation angular frequency $\\omega_r = \\dot{\\theta}\\sqrt{n + 3}$ in rad/s for small radial perturbations. Round to 2 decimal places.", r0, wTheta, n)
	ex := fmt.Sprintf("For $F(r) = -C r^n$ with $n = %d > -3$, $U_{\\text{eff}}''(r_0) = (n + 3)\\mu\\dot{\\theta}^2$, giving $\\omega_r = %d\\sqrt{%d + 3} = %s\\text{ rad/s}$.", n, wTheta, n, ansStr)
	return mkProblem(cid, kp, "rot_cent_epicyclic", q, ansStr, ex,
		map[string]string{"r0": strconv.Itoa(r0), "w_theta": strconv.Itoa(wTheta), "n": strconv.Itoa(n)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive radial oscillation frequency",
			coordinates: "polar (r, theta) around circular radius r0", modelValidity: "small radial perturbations, stability condition n > -3",
			limitingCase: "n = -2 (Kepler) gives omega_r = theta_dot; n = 1 (Hooke) gives omega_r = 2*theta_dot",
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
	q := fmt.Sprintf("Planet 1 orbits a star with semi-major axis $a_1 = %d\\text{ AU}$ and orbital period $T_1 = %d\\text{ yr}$. Planet 2 orbits the same star with semi-major axis $a_2 = %d\\text{ AU}$. Use Kepler's third law to find $T_2$ in years. Round to 2 decimal places.", a1, t1, a2)
	ex := fmt.Sprintf("By Kepler's third law, $T_2 = T_1(a_2/a_1)^{3/2} = %d(%d/%d)^{3/2} = %s\\text{ yr}$.", t1, a2, a1, ansStr)
	return mkProblem(cid, kp, "rot_kep_third", q, ansStr, ex,
		map[string]string{"a1": strconv.Itoa(a1), "t1": strconv.Itoa(t1), "a2": strconv.Itoa(a2)},
		physicsMeta{
			unit: "yr", dimension: "T", signConvention: "positive orbital period",
			coordinates: "heliocentric Keplerian orbital elements (a, T)", modelValidity: "test-mass planets m << M_star, inverse-square gravity",
			limitingCase: "a2 = a1 recovers T2 = T1",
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
	q := fmt.Sprintf("A spacecraft orbits a planet with gravitational parameter $\\mu_G = %d\\text{ km}^3/\\text{s}^2$ on an ellipse of semi-major axis $a = %d\\text{ km}$. Use the vis-viva equation to find its orbital speed $v$ in km/s when at distance $r = %d\\text{ km}$ from the planet center. Round to 2 decimal places.", muKm, aKm, rKm)
	ex := fmt.Sprintf("By the vis-viva equation, $v = \\sqrt{\\mu_G(2/r - 1/a)} = \\sqrt{%d(2/%d - 1/%d)} = %s\\text{ km/s}$.", muKm, rKm, aKm, ansStr)
	return mkProblem(cid, kp, "rot_kep_visviva", q, ansStr, ex,
		map[string]string{"mu_km": strconv.Itoa(muKm), "a_km": strconv.Itoa(aKm), "r_km": strconv.Itoa(rKm)},
		physicsMeta{
			unit: "km/s", dimension: "L*T^-1", signConvention: "positive orbital speed",
			coordinates: "planet-centered polar radius r and semi-major axis a", modelValidity: "two-body Keplerian ellipse (0 < r < 2a)",
			limitingCase: "r = a gives circular speed sqrt(mu_G/a)",
		})
}

func rotKeplerApsidesHohmann(cid string, kp int) generator.Problem {
	// Kepler's second law apsidal speed ratio: r_p * v_p = r_a * v_a -> find v_a given r_p, r_a, v_p
	rp := rInt(4, 25) * 1000 // km
	ra := rInt(rp/1000+4, rp/1000+45) * 1000
	vp := rInt(5, 35) // km/s
	va := float64(vp*rp) / float64(ra)
	ansStr := fmtRound2(va)
	q := fmt.Sprintf("An asteroid orbits a star with periapsis distance $r_p = %d\\text{ km}$ and apoapsis distance $r_a = %d\\text{ km}$. If its speed at periapsis is $v_p = %d\\text{ km/s}$, find its speed $v_a$ at apoapsis in km/s. Round to 2 decimal places.", rp, ra, vp)
	ex := fmt.Sprintf("Angular momentum conservation (Kepler's second law) gives $r_p v_p = r_a v_a$, so $v_a = %d(%d/%d) = %s\\text{ km/s}$.", vp, rp, ra, ansStr)
	return mkProblem(cid, kp, "rot_kep_apsides", q, ansStr, ex,
		map[string]string{"rp": strconv.Itoa(rp), "ra": strconv.Itoa(ra), "vp": strconv.Itoa(vp)},
		physicsMeta{
			unit: "km/s", dimension: "L*T^-1", signConvention: "positive tangential speed at apoapsis",
			coordinates: "elliptical orbit apsides (r_p, r_a)", modelValidity: "isolated two-body central force, radial velocity zero at apsides",
			limitingCase: "r_a = r_p (circle) gives v_a = v_p",
		})
}
