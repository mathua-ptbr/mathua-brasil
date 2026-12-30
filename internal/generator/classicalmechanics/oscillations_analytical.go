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
	q := fmt.Sprintf("A mass $m = %d\\text{ kg}$ on a frictionless table is attached to a spring of stiffness $k = %d\\text{ N/m}$. At $t = 0$ it is at $x_0 = %d\\text{ m}$ with velocity $v_0 = %d\\text{ m/s}$. Find its oscillation amplitude $A$ in meters. Round to 2 decimal places.", m, k, x0, v0)
	ex := fmt.Sprintf("With $\\omega^2 = k/m = %d/%d$, energy conservation gives $A = \\sqrt{x_0^2 + (m/k)v_0^2} = \\sqrt{%d^2 + (%d/%d)(%d)^2} = %s\\text{ m}$.", k, m, x0, m, k, v0, ansStr)
	return mkProblem(cid, kp, "osc_shm_amp", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "x0": strconv.Itoa(x0), "v0": strconv.Itoa(v0)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "positive oscillation amplitude",
			coordinates: "1D displacement x from spring equilibrium", modelValidity: "undamped linear Hookean spring",
			limitingCase: "v0 = 0 gives A = |x0|",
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
	q := fmt.Sprintf("A simple harmonic oscillator of mass $m = %d\\text{ kg}$ and stiffness $k = %d\\text{ N/m}$ oscillates with amplitude $A = %d\\text{ m}$. Find its speed in m/s when its displacement from equilibrium is $x = %d\\text{ m}$. Round to 2 decimal places.", m, k, A, x)
	ex := fmt.Sprintf("From $\\frac{1}{2}m v^2 + \\frac{1}{2}k x^2 = \\frac{1}{2}k A^2$, $v = \\sqrt{(%d/%d)(%d^2 - %d^2)} = %s\\text{ m/s}$.", k, m, A, x, ansStr)
	return mkProblem(cid, kp, "osc_shm_speed_x", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "A": strconv.Itoa(A), "x": strconv.Itoa(x)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "nonnegative speed magnitude",
			coordinates: "1D displacement x in [-A, A]", modelValidity: "undamped linear SHM, |x| <= A",
			limitingCase: "x = A gives v = 0; x = 0 gives v_max = A*sqrt(k/m)",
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
	q := fmt.Sprintf("A rigid physical pendulum of mass $m = %d\\text{ kg}$ has moment of inertia $I = %d\\text{ kg}\\cdot\\text{m}^2$ about a frictionless horizontal pivot located $d = %d\\text{ m}$ from its center of mass ($g = 10\\text{ m/s}^2$). Find its small-angle angular frequency $\\omega$ in rad/s. Round to 2 decimal places.", m, I, d)
	ex := fmt.Sprintf("For small angles ($\\sin\\theta \\approx \\theta$), $\\omega = \\sqrt{m g d / I} = \\sqrt{(%d)(10)(%d)/%d} = %s\\text{ rad/s}$.", m, d, I, ansStr)
	return mkProblem(cid, kp, "osc_shm_phys_pend", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "I": strconv.Itoa(I), "d": strconv.Itoa(d), "g": "10"},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive small-angle angular frequency",
			coordinates: "pendulum angle theta about pivot", modelValidity: "small angles |theta| << 1 rad, frictionless pivot",
			limitingCase: "point bob I = m*d^2 recovers simple pendulum sqrt(g/d)",
		})
}

// 42. mech.osc.damped_oscillator
func oscDampCritical(cid string, kp int) generator.Problem {
	// Critical damping coefficient b_c = 2 * sqrt(k * m)
	m := rInt(1, 35)
	k := rInt(4, 240)
	bc := 2.0 * math.Sqrt(float64(k*m))
	ansStr := fmtRound2(bc)
	q := fmt.Sprintf("A shock absorber holds a mass $m = %d\\text{ kg}$ on a spring of stiffness $k = %d\\text{ N/m}$ with viscous damping force $F_d = -b\\dot{x}$. Find the critical damping coefficient $b_c$ in kg/s that produces fastest non-oscillatory return to equilibrium. Round to 2 decimal places.", m, k)
	ex := fmt.Sprintf("Critical damping occurs when $\\gamma = \\omega_0$, i.e. $b_c = 2\\sqrt{k m} = 2\\sqrt{(%d)(%d)} = %s\\text{ kg/s}$.", k, m, ansStr)
	return mkProblem(cid, kp, "osc_damp_bc", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k)},
		physicsMeta{
			unit: "kg/s", dimension: "M*T^-1", signConvention: "positive viscous damping coefficient",
			coordinates: "1D displacement x", modelValidity: "linear viscous damping, harmonic spring",
			limitingCase: "b < b_c underdamped; b > b_c overdamped",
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
	q := fmt.Sprintf("An underdamped oscillator has mass $m = %d\\text{ kg}$, spring stiffness $k = %d\\text{ N/m}$ and linear damping coefficient $b = %d\\text{ kg/s}$. Find its damped oscillation angular frequency $\\omega_d$ in rad/s. Round to 2 decimal places.", m, k, b)
	ex := fmt.Sprintf("With $\\omega_0^2 = k/m = %.4f$ and $\\gamma = b/(2m) = %.4f\\text{ s}^{-1}$, $\\omega_d = \\sqrt{\\omega_0^2 - \\gamma^2} = %s\\text{ rad/s}$.", w0Sq, gam, ansStr)
	return mkProblem(cid, kp, "osc_damp_wd", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive damped angular frequency",
			coordinates: "1D displacement x", modelValidity: "underdamped linear oscillator (b < 2*sqrt(k*m))",
			limitingCase: "b -> 0 recovers undamped omega_0 = sqrt(k/m)",
		})
}

func oscDampQuality(cid string, kp int) generator.Problem {
	// Quality factor Q = sqrt(k * m) / b
	m := rInt(1, 30)
	k := rInt(15, 250)
	b := rInt(1, 20)
	Q := math.Sqrt(float64(k*m)) / float64(b)
	ansStr := fmtRound2(Q)
	q := fmt.Sprintf("A mechanical resonator has mass $m = %d\\text{ kg}$, stiffness $k = %d\\text{ N/m}$ and linear damping $b = %d\\text{ kg/s}$. Find its dimensionless quality factor $Q = \\omega_0/(2\\gamma) = \\sqrt{k m}/b$. Round to 2 decimal places.", m, k, b)
	ex := fmt.Sprintf("Substituting into $Q = \\sqrt{k m}/b$ gives $Q = \\sqrt{(%d)(%d)}/%d = %s$.", k, m, b, ansStr)
	return mkProblem(cid, kp, "osc_damp_q", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "positive quality factor",
			coordinates: "1D damped harmonic oscillator", modelValidity: "linear spring and viscous damper",
			limitingCase: "b -> 0 gives Q -> infinity (undamped)",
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
	q := fmt.Sprintf("A damped oscillator ($m = %d\\text{ kg}$, $k = %d\\text{ N/m}$, $b = %d\\text{ kg/s}$) is driven by $F(t) = %d\\cos(%d t)$ (force in newtons, $t$ in seconds). Find its steady-state oscillation amplitude $A$ in meters. Round to 2 decimal places.", m, k, b, F0, w)
	ex := fmt.Sprintf("Steady-state amplitude is $A = F_0 / \\sqrt{(k - m\\omega^2)^2 + (b\\omega)^2} = %d / \\sqrt{(%d - %d(%d)^2)^2 + (%d(%d))^2} = %s\\text{ m}$.", F0, k, m, w, b, w, ansStr)
	return mkProblem(cid, kp, "osc_driv_amp", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b), "F0": strconv.Itoa(F0), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "positive steady-state amplitude",
			coordinates: "1D forced oscillation x(t)", modelValidity: "steady state after transients decay (t >> 2m/b)",
			limitingCase: "w -> 0 recovers static stretch F0/k",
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
	q := fmt.Sprintf("A harmonically driven oscillator has mass $m = %d\\text{ kg}$, stiffness $k = %d\\text{ N/m}$ and linear damping $b = %d\\text{ kg/s}$. Find the driving angular frequency $\\omega_{\\text{res}}$ in rad/s that maximizes its steady-state displacement amplitude. Round to 2 decimal places.", m, k, b)
	ex := fmt.Sprintf("With $\\omega_0^2 = k/m = %.4f$ and $\\gamma = b/(2m) = %.4f\\text{ s}^{-1}$, amplitude peaks at $\\omega_{\\text{res}} = \\sqrt{\\omega_0^2 - 2\\gamma^2} = %s\\text{ rad/s}$.", w0Sq, gam, ansStr)
	return mkProblem(cid, kp, "osc_driv_wres", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive resonance frequency",
			coordinates: "frequency response A(omega)", modelValidity: "lightly damped regime (omega_0 > sqrt(2)*gamma)",
			limitingCase: "b -> 0 pushes omega_res -> omega_0",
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
	q := fmt.Sprintf("A driven damped oscillator ($m = %d\\text{ kg}$, $k = %d\\text{ N/m}$, $b = %d\\text{ kg/s}$) is driven at its natural frequency $\\omega = \\omega_0$ with force amplitude $F_0 = %d\\text{ N}$. Find the time-averaged absorbed power $\\langle P \\rangle_{\\max}$ in watts. Round to 2 decimal places.", m, k, b, F0)
	ex := fmt.Sprintf("At $\\omega = \\omega_0$, reactive terms cancel and peak average power is $\\langle P \\rangle_{\\max} = F_0^2/(2b) = %d^2/(2(%d)) = %s\\text{ W}$ (independent of $m$ and $k$).", F0, b, ansStr)
	return mkProblem(cid, kp, "osc_driv_pmax", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "b": strconv.Itoa(b), "F0": strconv.Itoa(F0)},
		physicsMeta{
			unit: "W", dimension: "M*L^2*T^-3", signConvention: "positive average power absorbed and dissipated",
			coordinates: "steady-state power resonance at omega = omega_0", modelValidity: "linear viscous damping b > 0, steady state",
			limitingCase: "F0 = 0 gives <P> = 0; smaller b sharpens and raises peak power",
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
	q := fmt.Sprintf("Two identical masses $m = %d\\text{ kg}$ are connected to fixed walls by outer springs $k = %d\\text{ N/m}$ and joined to each other by a central spring $k_c = %d\\text{ N/m}$. Find the higher (antisymmetric) normal-mode angular frequency $\\omega_2$ in rad/s. Round to 2 decimal places.", m, k, kc)
	ex := fmt.Sprintf("In the antisymmetric mode ($x_1 = -x_2$), the central spring stretches by $2 x_1$, giving $\\omega_2 = \\sqrt{(k + 2 k_c)/m} = \\sqrt{(%d + 2(%d))/%d} = %s\\text{ rad/s}$.", k, kc, m, ansStr)
	return mkProblem(cid, kp, "osc_coup_w2", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "kc": strconv.Itoa(kc)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive normal-mode angular frequency",
			coordinates: "normal mode x1 = -x2", modelValidity: "identical masses, linear massless springs, small oscillations",
			limitingCase: "kc -> 0 merges omega_2 -> omega_1 = sqrt(k/m)",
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
	q := fmt.Sprintf("Two identical carts ($m = %d\\text{ kg}$) tied to walls by springs $k = %d\\text{ N/m}$ and coupled by a middle spring $k_c = %d\\text{ N/m}$ start with cart 1 displaced and cart 2 at rest. Find the time $t_{\\text{transfer}} = \\pi/(\\omega_2 - \\omega_1)$ in seconds for energy to transfer completely to cart 2. Round to 2 decimal places.", m, k, kc)
	ex := fmt.Sprintf("Normal frequencies are $\\omega_1 = \\sqrt{%d/%d} = %.4f\\text{ rad/s}$ and $\\omega_2 = \\sqrt{(%d + 2(%d))/%d} = %.4f\\text{ rad/s}$. Thus $t_{\\text{transfer}} = \\pi/(\\omega_2 - \\omega_1) = %s\\text{ s}$.", k, m, w1, k, kc, m, w2, ansStr)
	return mkProblem(cid, kp, "osc_coup_beat_t", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "kc": strconv.Itoa(kc)},
		physicsMeta{
			unit: "s", dimension: "T", signConvention: "positive first transfer duration",
			coordinates: "normal coordinates q1 = (x1+x2)/sqrt(2), q2 = (x1-x2)/sqrt(2)", modelValidity: "undamped linear symmetric coupled oscillators",
			limitingCase: "kc -> 0 makes t_transfer -> infinity (no coupling)",
		})
}

func oscCoupDiatomic(cid string, kp int) generator.Problem {
	// Free two-mass diatomic stretch frequency omega = sqrt(k * (1/m1 + 1/m2))
	m1 := rInt(2, 30)
	m2 := rInt(2, 30)
	k := rInt(15, 220)
	w := math.Sqrt(float64(k) * (1.0/float64(m1) + 1.0/float64(m2)))
	ansStr := fmtRound2(w)
	q := fmt.Sprintf("Two free blocks of masses $m_1 = %d\\text{ kg}$ and $m_2 = %d\\text{ kg}$ glide on a frictionless line joined only by a spring of stiffness $k = %d\\text{ N/m}$ (no walls). Find the nonzero internal vibrational angular frequency $\\omega$ in rad/s. Round to 2 decimal places.", m1, m2, k)
	ex := fmt.Sprintf("Using reduced mass $\\mu = m_1 m_2/(m_1 + m_2)$, the internal stretch mode has $\\omega = \\sqrt{k/\\mu} = \\sqrt{%d(1/%d + 1/%d)} = %s\\text{ rad/s}$.", k, m1, m2, ansStr)
	return mkProblem(cid, kp, "osc_coup_diatomic", q, ansStr, ex,
		map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "k": strconv.Itoa(k)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "positive internal stretch frequency",
			coordinates: "relative stretch s = x2 - x1 - L0", modelValidity: "isolated 1D two-mass harmonic system",
			limitingCase: "m2 -> infinity recovers fixed-wall sqrt(k/m1)",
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
	q := fmt.Sprintf("A pendulum bob ($m = %d\\text{ kg}$, rod length $\\ell = %d\\text{ m}$) hangs from a cart of mass $M = %d\\text{ kg}$ moving horizontally. In generalized coordinates $(x, \\theta)$, at an instant when $\\dot{x} = %d\\text{ m/s}$, $\\theta = %d^\\circ$ and $\\dot{\\theta} = %d\\text{ rad/s}$, find the total kinetic energy $T$ in joules. Round to 2 decimal places.", m, L, M, xdot, deg, tdot)
	ex := fmt.Sprintf("Using $T = \\frac{1}{2}(M + m)\\dot{x}^2 + m\\ell\\dot{x}\\dot{\\theta}\\cos\\theta + \\frac{1}{2}m\\ell^2\\dot{\\theta}^2$, substituting gives $T = %s\\text{ J}$.", ansStr)
	return mkProblem(cid, kp, "osc_gen_cart_ke", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "L": strconv.Itoa(L), "M": strconv.Itoa(M), "xdot": strconv.Itoa(xdot), "deg": strconv.Itoa(deg), "tdot": strconv.Itoa(tdot)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "theta measured counterclockwise from downward vertical",
			coordinates: "generalized coordinates (x, theta)", modelValidity: "rigid massless pendulum rod, horizontal cart track",
			limitingCase: "xdot = 0 recovers simple pendulum KE 1/2 m L^2 theta_dot^2",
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
	q := fmt.Sprintf("A planar force $\\mathbf{F} = (%d, %d)\\text{ N}$ acts on a particle located in polar coordinates at $r = %d\\text{ m}$ and $\\theta = %d^\\circ$. Compute the generalized force $Q_\\theta = \\mathbf{F}\\cdot\\frac{\\partial\\mathbf{r}}{\\partial\\theta}$ in $\\text{N}\\cdot\\text{m}$. Round to 2 decimal places.", fx, fy, r, deg)
	ex := fmt.Sprintf("Since $\\frac{\\partial\\mathbf{r}}{\\partial\\theta} = (-r\\sin\\theta, r\\cos\\theta)$, $Q_\\theta = %d(-(%d)\\sin(%d^\\circ) + (%d)\\cos(%d^\\circ)) = %s\\text{ N}\\cdot\\text{m}$.", r, fx, deg, fy, deg, ansStr)
	return mkProblem(cid, kp, "osc_gen_qtheta", q, ansStr, ex,
		map[string]string{"fx": strconv.Itoa(fx), "fy": strconv.Itoa(fy), "r": strconv.Itoa(r), "deg": strconv.Itoa(deg)},
		physicsMeta{
			unit: "N*m", dimension: "M*L^2*T^-2", signConvention: "+Q_theta counterclockwise",
			coordinates: "polar generalized coordinates (r, theta)", modelValidity: "holonomic polar coordinate transformation",
			limitingCase: "theta = 0 gives Q_theta = r*F_y (lever arm times transverse force)",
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
	q := fmt.Sprintf("Two blocks linked by an ideal cord over a frictionless apex pulley rest on opposite smooth faces of a double ramp tilted at $\\theta_1 = %d^\\circ$ and $\\theta_2 = %d^\\circ$ above horizontal. If $m_1 = %d\\text{ kg}$ sits on the first face, use the principle of virtual work to find the equilibrium mass $m_2$ in kilograms on the second face. Round to 2 decimal places.", deg1, deg2, m1)
	ex := fmt.Sprintf("For a virtual displacement $\\delta s$, $\\delta W = (-m_1 g\\sin\\theta_1 + m_2 g\\sin\\theta_2)\\delta s = 0$, giving $m_2 = %d\\sin(%d^\\circ)/\\sin(%d^\\circ) = %s\\text{ kg}$.", m1, deg1, deg2, ansStr)
	return mkProblem(cid, kp, "osc_gen_vwork", q, ansStr, ex,
		map[string]string{"deg1": strconv.Itoa(deg1), "deg2": strconv.Itoa(deg2), "m1": strconv.Itoa(m1)},
		physicsMeta{
			unit: "kg", dimension: "M", signConvention: "virtual displacement delta s along cord",
			coordinates: "single generalized coordinate s", modelValidity: "frictionless ramps, ideal massless inextensible cord",
			limitingCase: "theta1 = theta2 gives m2 = m1",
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
	q := fmt.Sprintf("A particle of mass $m = %d\\text{ kg}$ moves in a plane under central spring potential $U(r) = \\frac{1}{2} k r^2$ with $k = %d\\text{ N/m}$. Evaluate its Lagrangian $L = T - U$ in joules at the state $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$ and $\\dot{\\theta} = %d\\text{ rad/s}$. Round to 2 decimal places.", m, k, r, rdot, w)
	ex := fmt.Sprintf("Compute $T = \\frac{1}{2}(%d)((%d)^2 + (%d)^2(%d)^2)$ and $U = \\frac{1}{2}(%d)(%d)^2$. Subtracting gives $L = T - U = %s\\text{ J}$.", m, rdot, r, w, k, r, ansStr)
	return mkProblem(cid, kp, "osc_lag_eval", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "L = T - U (kinetic minus potential)",
			coordinates: "polar generalized coordinates (r, theta)", modelValidity: "conservative 2D isotropic harmonic oscillator",
			limitingCase: "at rest (rdot = w = 0), L = -U",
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
	q := fmt.Sprintf("A particle of mass $m = %d\\text{ kg}$ has polar Lagrangian $L = \\frac{1}{2} m (\\dot{r}^2 + r^2\\dot{\\theta}^2) - \\frac{1}{2} k r^2$ with $k = %d\\text{ N/m}$. Using the radial Euler-Lagrange equation, find $\\ddot{r}$ in $\\text{m/s}^2$ when $r = %d\\text{ m}$ and $\\dot{\\theta} = %d\\text{ rad/s}$. Round to 2 decimal places.", m, k, r, w)
	ex := fmt.Sprintf("From $\\frac{d}{dt}(m\\dot{r}) = \\frac{\\partial L}{\\partial r} = m r\\dot{\\theta}^2 - k r$, dividing by $m$ gives $\\ddot{r} = %d((%d)^2 - %d/%d) = %s\\text{ m/s}^2$.", r, w, k, m, ansStr)
	return mkProblem(cid, kp, "osc_lag_rddot", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+r radially outward",
			coordinates: "polar (r, theta)", modelValidity: "conservative planar isotropic spring",
			limitingCase: "w = sqrt(k/m) gives circular orbit rddot = 0",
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
	q := fmt.Sprintf("A block of mass $m = %d\\text{ kg}$ slides from rest down a frictionless wedge of mass $M = %d\\text{ kg}$ and angle $\\theta = %d^\\circ$ resting on a frictionless horizontal floor ($g = 10\\text{ m/s}^2$). From the Lagrangian in $(X, s)$, find the magnitude of the wedge's horizontal acceleration $A = \\frac{m g\\sin\\theta\\cos\\theta}{M + m\\sin^2\\theta}$ in $\\text{m/s}^2$. Round to 2 decimal places.", m, M, deg)
	ex := fmt.Sprintf("Evaluating the Euler-Lagrange solution gives $A = (%d)(10)\\sin(%d^\\circ)\\cos(%d^\\circ) / (%d + %d\\sin^2(%d^\\circ)) = %s\\text{ m/s}^2$.", m, deg, deg, M, m, deg, ansStr)
	return mkProblem(cid, kp, "osc_lag_wedge", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "M": strconv.Itoa(M), "deg": strconv.Itoa(deg), "g": "10"},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "magnitude of horizontal wedge recoil",
			coordinates: "generalized coordinates (X wedge, s along incline)", modelValidity: "frictionless wedge and floor, rigid contact",
			limitingCase: "M -> infinity gives fixed wedge A -> 0; theta = 0 or 90 deg gives A = 0",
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
	q := fmt.Sprintf("A bead of mass $m = %d\\text{ kg}$ slides on a frictionless cone whose Lagrangian has cyclic azimuth $\\theta$, conserving $p_\\theta = m r^2\\dot{\\theta}$. If $\\dot{\\theta}_1 = %d\\text{ rad/s}$ at radial distance $r_1 = %d\\text{ m}$, find $\\dot{\\theta}_2$ in rad/s when it moves to $r_2 = %d\\text{ m}$. Round to 2 decimal places.", m, w1, r1, r2)
	ex := fmt.Sprintf("Because $\\partial L/\\partial\\theta = 0$, $m r_1^2\\dot{\\theta}_1 = m r_2^2\\dot{\\theta}_2$, so $\\dot{\\theta}_2 = %d(%d/%d)^2 = %s\\text{ rad/s}$.", w1, r1, r2, ansStr)
	return mkProblem(cid, kp, "osc_sym_cyclic_w", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "w1": strconv.Itoa(w1), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "+theta_dot counterclockwise",
			coordinates: "cylindrical (r, theta) on cone surface", modelValidity: "axisymmetric frictionless constraint, theta cyclic",
			limitingCase: "r2 = r1 leaves w2 = w1",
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
	q := fmt.Sprintf("A bead of mass $m = %d\\text{ kg}$ slides without friction on a horizontal wire forced to spin at constant angular speed $\\Omega = %d\\text{ rad/s}$ ($\\partial L/\\partial t = 0$). Released with zero radial speed at $r_1 = %d\\text{ m}$, use the conserved Jacobi energy $h = \\frac{1}{2}m(\\dot{r}^2 - \\Omega^2 r^2)$ to find its radial speed $\\dot{r}$ in m/s when it reaches $r_2 = %d\\text{ m}$. Round to 2 decimal places.", m, w, r1, r2)
	ex := fmt.Sprintf("Equating $h(r_2) = h(r_1)$ gives $\\dot{r}^2 - \\Omega^2 r_2^2 = -\\Omega^2 r_1^2$, so $\\dot{r} = %d\\sqrt{%d^2 - %d^2} = %s\\text{ m/s}$.", w, r2, r1, ansStr)
	return mkProblem(cid, kp, "osc_sym_jacobi", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "Omega": strconv.Itoa(w), "r1": strconv.Itoa(r1), "r2": strconv.Itoa(r2)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "positive outward radial speed",
			coordinates: "radial coordinate r along steadily rotating rod", modelValidity: "constant Omega (dL/dt = 0), frictionless wire",
			limitingCase: "r2 = r1 gives rdot = 0",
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
	q := fmt.Sprintf("A particle of mass $m = %d\\text{ kg}$ moves on a smooth vertical cylinder of radius $R = %d\\text{ m}$ in a helical potential $U(\\phi, z) = c(z - %d\\phi)$, conserving the Noether charge $Q = m R^2\\dot{\\phi} + %d m\\dot{z}$. Initially $\\dot{\\phi}_0 = %d\\text{ rad/s}$ and $\\dot{z}_0 = %d\\text{ m/s}$. Find $\\dot{\\phi}$ in rad/s when $\\dot{z} = %d\\text{ m/s}$. Round to 2 decimal places.", m, R, al, al, p0, z0, z1)
	ex := fmt.Sprintf("Mass cancels from $R^2\\dot{\\phi} + %d\\dot{z} = \\text{const}$, giving $\\dot{\\phi} = %d + (%d/%d^2)(%d - (%d)) = %s\\text{ rad/s}$.", al, p0, al, R, z0, z1, ansStr)
	return mkProblem(cid, kp, "osc_sym_noether", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "R": strconv.Itoa(R), "alpha": strconv.Itoa(al), "phi0": strconv.Itoa(p0), "z0": strconv.Itoa(z0), "z1": strconv.Itoa(z1)},
		physicsMeta{
			unit: "rad/s", dimension: "T^-1", signConvention: "+phi_dot counterclockwise, +z upward",
			coordinates: "cylindrical surface coordinates (phi, z)", modelValidity: "continuous helical symmetry delta z = alpha delta phi",
			limitingCase: "alpha = 0 makes phi cyclic and keeps phi_dot = phi0_dot",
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
	q := fmt.Sprintf("A planar isotropic oscillator of mass $m = %d\\text{ kg}$ and stiffness $k = %d\\text{ N/m}$ has polar Hamiltonian $H = \\frac{p_r^2}{2m} + \\frac{p_\\theta^2}{2 m r^2} + \\frac{1}{2} k r^2$. Evaluate $H$ in joules when $r = %d\\text{ m}$, $p_r = %d\\text{ kg}\\cdot\\text{m/s}$ and $p_\\theta = %d\\text{ kg}\\cdot\\text{m}^2/\\text{s}$. Round to 2 decimal places.", m, k, r, pr, pt)
	ex := fmt.Sprintf("Substituting gives $H = (%d)^2/(2(%d)) + (%d)^2/(2(%d)(%d)^2) + \\frac{1}{2}(%d)(%d)^2 = %s\\text{ J}$.", pr, m, pt, m, r, k, r, ansStr)
	return mkProblem(cid, kp, "osc_ham_eval", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "r": strconv.Itoa(r), "pr": strconv.Itoa(pr), "pt": strconv.Itoa(pt)},
		physicsMeta{
			unit: "J", dimension: "M*L^2*T^-2", signConvention: "nonnegative total Hamiltonian energy",
			coordinates: "polar phase space (r, theta, p_r, p_theta)", modelValidity: "scleronomic conservative system (H = E)",
			limitingCase: "pr = pt = 0 reduces H to potential energy 1/2 k r^2",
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
	q := fmt.Sprintf("A 1D harmonic oscillator of mass $m = %d\\text{ kg}$ and stiffness $k = %d\\text{ N/m}$ moves on the constant-energy contour $H(q, p) = E = %d\\text{ J}$ in phase space. Find the phase-space area $\\mathcal{A} = 2\\pi E/\\omega$ enclosed by its elliptical orbit in $\\text{J}\\cdot\\text{s}$. Round to 2 decimal places.", m, k, E)
	ex := fmt.Sprintf("With $\\omega = \\sqrt{k/m} = \\sqrt{%d/%d} = %.4f\\text{ rad/s}$, the enclosed ellipse area is $\\mathcal{A} = 2\\pi(%d)/%.4f = %s\\text{ J}\\cdot\\text{s}$.", k, m, omega, E, omega, ansStr)
	return mkProblem(cid, kp, "osc_ham_area", q, ansStr, ex,
		map[string]string{"m": strconv.Itoa(m), "k": strconv.Itoa(k), "E": strconv.Itoa(E)},
		physicsMeta{
			unit: "J*s", dimension: "M*L^2*T^-1", signConvention: "positive phase-space action area",
			coordinates: "2D canonical phase space (q, p)", modelValidity: "conservative 1D harmonic oscillator",
			limitingCase: "E -> 0 collapses ellipse area to 0",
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
	q := fmt.Sprintf("For 1D canonical coordinates $(q, p)$, consider observables $f(q, p) = %d q^2 + (%d) p$ and $g(q, p) = %d p^2 + (%d) q$. Evaluate the canonical Poisson bracket $\\{f, g\\} = \\frac{\\partial f}{\\partial q}\\frac{\\partial g}{\\partial p} - \\frac{\\partial f}{\\partial p}\\frac{\\partial g}{\\partial q}$ at $q = %d$ and $p = %d$. (enter a number)", a, b, c, d, qVal, pVal)
	ex := fmt.Sprintf("Here $\\partial_q f = %d q$, $\\partial_p f = %d$, $\\partial_q g = %d$ and $\\partial_p g = %d p$. Thus $\\{f, g\\} = (%d)(%d)(%d)(%d) - (%d)(%d) = %d$.", 2*a, b, d, 2*c, 2*a, qVal, 2*c, pVal, b, d, pb)
	return mkProblem(cid, kp, "osc_ham_poisson", q, strconv.Itoa(pb), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "q": strconv.Itoa(qVal), "p": strconv.Itoa(pVal)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "canonical {q, p} = +1",
			coordinates: "canonical phase space (q, p)", modelValidity: "smooth phase-space observables",
			limitingCase: "a = 0 and c = 0 reduces {b*p, d*q} = -b*d",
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
	q := fmt.Sprintf("An unstable particle with proper rest lifetime $\\Delta\\tau = %d\\,\\mu\\text{s}$ travels through a laboratory at speed $v = %.2f c$. Find its dilated laboratory lifetime $\\Delta t = \\gamma\\Delta\\tau$ in microseconds ($\\mu\\text{s}$). Round to 2 decimal places.", tau, beta)
	ex := fmt.Sprintf("The Lorentz factor is $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, giving $\\Delta t = %.4f(%d) = %s\\,\\mu\\text{s}$.", beta, gamma, gamma, tau, ansStr)
	return mkProblem(cid, kp, "osc_lor_dilation", q, ansStr, ex,
		map[string]string{"tau": strconv.Itoa(tau), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "us", dimension: "T", signConvention: "positive dilated lab time > proper time",
			coordinates: "Minkowski inertial frames S and particle rest frame S'", modelValidity: "special relativity, flat spacetime, 0 <= beta < 1",
			limitingCase: "beta -> 0 gives gamma -> 1 and Delta t -> Delta tau",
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
	q := fmt.Sprintf("In inertial frame S, an event occurs at $x = %d\\text{ m}$ and $c t = %d\\text{ m}$. Frame S' moves along $+x$ at speed $v = %.2f c$ relative to S (origins coincide at $t = t' = 0$). Find the boosted coordinate $x' = \\gamma(x - \\beta c t)$ in meters. Round to 2 decimal places.", x, ct, beta)
	ex := fmt.Sprintf("With $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, the Lorentz boost gives $x' = %.4f(%d - %.2f(%d)) = %s\\text{ m}$.", beta, gamma, gamma, x, beta, ct, ansStr)
	return mkProblem(cid, kp, "osc_lor_boost_x", q, ansStr, ex,
		map[string]string{"x": strconv.Itoa(x), "ct": strconv.Itoa(ct), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x along boost direction",
			coordinates: "1+1D Minkowski coordinates (ct, x)", modelValidity: "inertial frames, |beta| < 1, flat spacetime",
			limitingCase: "beta -> 0 recovers Galilean x' = x - v*t",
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
	q := fmt.Sprintf("A spacecraft moves away from a station at $v = %.2f c$ along $+x$ and fires a probe forward along $+x$ at speed $u' = %.2f c$ relative to the spacecraft. Find the probe's speed $u/c$ (as a fraction of $c$) measured by the station. Round to 2 decimal places.", v, up)
	ex := fmt.Sprintf("By relativistic velocity addition, $u/c = (%.2f + %.2f)/(1 + (%.2f)(%.2f)) = %s$ (strictly below 1).", up, v, up, v, ansStr)
	return mkProblem(cid, kp, "osc_lor_veladd", q, ansStr, ex,
		map[string]string{"v": fmt.Sprintf("%.2f", v), "up": fmt.Sprintf("%.2f", up)},
		physicsMeta{
			unit: "c", dimension: "1", signConvention: "+x along collinear motion",
			coordinates: "1D collinear relativistic velocities in units of c", modelValidity: "special relativity, |u'| < c and |v| < c",
			limitingCase: "u' = c returns u = c identically; small v, u' recovers u' + v",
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
	q := fmt.Sprintf("A particle of rest energy $m c^2 = %d\\text{ MeV}$ moves at speed $v = %.2f c$. Find its relativistic kinetic energy $K = (\\gamma - 1) m c^2$ in MeV. Round to 2 decimal places.", e0, beta)
	ex := fmt.Sprintf("With $\\gamma = 1/\\sqrt{1 - (%.2f)^2} = %.4f$, kinetic energy is $K = (%.4f - 1)(%d) = %s\\text{ MeV}$.", beta, gamma, gamma, e0, ansStr)
	return mkProblem(cid, kp, "osc_four_ke", q, ansStr, ex,
		map[string]string{"e0": strconv.Itoa(e0), "beta": fmt.Sprintf("%.2f", beta)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "nonnegative relativistic kinetic energy",
			coordinates: "four-momentum p^mu = (E/c, p) in natural MeV units", modelValidity: "special relativity, massive particle 0 <= beta < 1",
			limitingCase: "beta << 1 reduces to Newtonian 1/2 m v^2",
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
	q := fmt.Sprintf("Two particles move collinearly along the x-axis: particle 1 has $E_1 = %d\\text{ MeV}$ and $p_{1x} c = %d\\text{ MeV}$, while particle 2 has $E_2 = %d\\text{ MeV}$ and $p_{2x} c = %d\\text{ MeV}$. Find the invariant mass energy $M_{\\text{inv}} c^2$ of the two-particle system in MeV. Round to 2 decimal places.", e1, p1, e2, p2)
	ex := fmt.Sprintf("Total energy is $E_{\\text{tot}} = %d\\text{ MeV}$ and total momentum is $P_{\\text{tot}} c = %d\\text{ MeV}$. Thus $M_{\\text{inv}} c^2 = \\sqrt{%d^2 - (%d)^2} = %s\\text{ MeV}$.", eTot, pTot, eTot, pTot, ansStr)
	return mkProblem(cid, kp, "osc_four_invmass", q, ansStr, ex,
		map[string]string{"e1": strconv.Itoa(e1), "p1": strconv.Itoa(p1), "e2": strconv.Itoa(e2), "p2": strconv.Itoa(p2)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "positive invariant mass energy",
			coordinates: "1+1D four-momentum space (E, px c)", modelValidity: "timelike total four-momentum (E_tot > |P_tot c|)",
			limitingCase: "P_tot = 0 (CM frame) gives M_inv c^2 = E_tot",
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
	q := fmt.Sprintf("A stationary parent particle of rest energy $M c^2 = %d\\text{ MeV}$ decays into two daughters with rest energies $m_1 c^2 = %d\\text{ MeV}$ and $m_2 c^2 = %d\\text{ MeV}$. Using four-momentum conservation, find the total energy $E_1$ of daughter 1 in MeV. Round to 2 decimal places.", M, m1, m2)
	ex := fmt.Sprintf("Squaring $p_2^\\mu = P^\\mu - p_1^\\mu$ in the parent rest frame gives $E_1 = (M^2 + m_1^2 - m_2^2)c^2/(2M) = (%d^2 + %d^2 - %d^2)/(2(%d)) = %s\\text{ MeV}$.", M, m1, m2, M, ansStr)
	return mkProblem(cid, kp, "osc_four_decay", q, ansStr, ex,
		map[string]string{"M": strconv.Itoa(M), "m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		physicsMeta{
			unit: "MeV", dimension: "M*L^2*T^-2", signConvention: "positive total daughter energy >= m1 c^2",
			coordinates: "parent rest frame four-momentum", modelValidity: "kinematically allowed two-body decay (M > m1 + m2)",
			limitingCase: "m1 = m2 gives E1 = E2 = M c^2 / 2",
		})
}
