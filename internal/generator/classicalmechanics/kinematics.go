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
	q := fmt.Sprintf("A cart travels along the x-axis with position $x(t) = %d t^2 + (%d) t + (%d)$ (in meters, with $t$ in seconds). What is its net displacement $\\Delta x$ in meters from $t_1 = %d\\text{ s}$ to $t_2 = %d\\text{ s}$? (enter a number)", a, b, c, t1, t2)
	ex := fmt.Sprintf("Evaluate $x(%d) = %d\\text{ m}$ and $x(%d) = %d\\text{ m}$. Subtracting gives $\\Delta x = %d - (%d) = %d\\text{ m}$.", t1, x1, t2, x2, x2, x1, ans)
	return mkProblem(cid, kp, "kin_pos_disp", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t1": strconv.Itoa(t1), "t2": strconv.Itoa(t2)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x rightward",
			coordinates: "1D Cartesian (x)", modelValidity: "point particle, smooth trajectory, v << c",
			limitingCase: "t2 -> t1 gives Delta x -> 0; constant c cancels from displacement",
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
	q := fmt.Sprintf("A particle moves along the x-axis with position $x(t) = %d t^3 + (%d) t^2 + (%d) t + (%d)$ (in meters, $t$ in seconds). What is its instantaneous velocity $v_x$ in m/s at $t = %d\\text{ s}$? (enter a number)", a, b, c, d, t)
	ex := fmt.Sprintf("Differentiating $x(t)$ gives $v_x(t) = 3(%d)t^2 + 2(%d)t + (%d)$. At $t = %d\\text{ s}$, $v_x = %d\\text{ m/s}$.", a, b, c, t, ans)
	return mkProblem(cid, kp, "kin_pos_inst_vel", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x rightward",
			coordinates: "1D Cartesian (x)", modelValidity: "point particle, differentiable trajectory, v << c",
			limitingCase: "a = b = 0 recovers constant velocity v_x = c",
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
	q := fmt.Sprintf("A probe starts at $x_0 = %d\\text{ m}$ at $t = 0$ and moves along the x-axis with velocity $v_x(t) = %d t^2 + (%d) t + (%d)$ (in m/s, $t$ in seconds). What is its position $x(%d)$ in meters? (enter a number)", x0, 3*a, 2*b, c, t)
	ex := fmt.Sprintf("Integrating $v_x(t)$ from 0 to %d gives $\\Delta x = %d(%d)^3 + (%d)(%d)^2 + (%d)(%d) = %d\\text{ m}$. Adding $x_0 = %d\\text{ m}$ gives $x(%d) = %d\\text{ m}$.", t, a, t, b, t, c, t, ans-x0, x0, t, ans)
	return mkProblem(cid, kp, "kin_pos_int_vel", q, strconv.Itoa(ans), ex,
		map[string]string{"x0": strconv.Itoa(x0), "c2": strconv.Itoa(3 * a), "c1": strconv.Itoa(2 * b), "c0": strconv.Itoa(c), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x rightward",
			coordinates: "1D Cartesian (x)", modelValidity: "point particle, integrable velocity history, v << c",
			limitingCase: "t = 0 recovers x(0) = x0",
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
	q := fmt.Sprintf("A test sled moves along a straight rail with $x(t) = %d t^3 + (%d) t^2 + (%d) t$ (meters, $t$ in seconds). What is its instantaneous acceleration $a_x$ in $\\text{m/s}^2$ at $t = %d\\text{ s}$? (enter a number)", a, b, c, t)
	ex := fmt.Sprintf("Differentiating twice yields $a_x(t) = 6(%d)t + 2(%d)$. Evaluating at $t = %d\\text{ s}$ gives %d $\\text{m/s}^2$.", a, b, t, ans)
	return mkProblem(cid, kp, "kin_acc_inst", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x forward",
			coordinates: "1D Cartesian (x)", modelValidity: "point particle, smooth motion, v << c",
			limitingCase: "a = 0 gives constant acceleration 2b",
		})
}

func kinAccConstKin(cid string, kp int) generator.Problem {
	// Displacement x - x0 = v0*t + 1/2 * a * t^2 with even a
	v0 := rInt(-15, 30)
	halfA := rNonZero(-8, 12)
	a := 2 * halfA
	t := rInt(2, 16)
	ans := v0*t + halfA*t*t
	q := fmt.Sprintf("A rail vehicle starts with velocity $v_0 = %d\\text{ m/s}$ and maintains constant acceleration $a = %d\\text{ m/s}^2$ along a straight track. What is its net displacement $\\Delta x$ in meters after $t = %d\\text{ s}$? (enter a number)", v0, a, t)
	ex := fmt.Sprintf("Apply $\\Delta x = v_0 t + \\frac{1}{2} a t^2 = (%d)(%d) + \\frac{1}{2}(%d)(%d)^2 = %d\\text{ m}$.", v0, t, a, t, ans)
	return mkProblem(cid, kp, "kin_acc_const_disp", q, strconv.Itoa(ans), ex,
		map[string]string{"v0": strconv.Itoa(v0), "a": strconv.Itoa(a), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x along track",
			coordinates: "1D Cartesian (x)", modelValidity: "constant acceleration, zero drag",
			limitingCase: "a = 0 reduces to Delta x = v0*t",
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
	q := fmt.Sprintf("A magnetic launcher accelerates a glider from $v_0 = %d\\text{ m/s}$ to $v = %d\\text{ m/s}$ at constant acceleration $a = %d\\text{ m/s}^2$. What distance $\\Delta x$ in meters does the glider travel during this interval? (enter a number)", v0, v, a)
	ex := fmt.Sprintf("From $v^2 = v_0^2 + 2 a \\Delta x$, $\\Delta x = (%d^2 - %d^2)/(2 \\cdot %d) = %d\\text{ m}$.", v, v0, a, dx)
	return mkProblem(cid, kp, "kin_acc_timeless", q, strconv.Itoa(dx), ex,
		map[string]string{"v0": strconv.Itoa(v0), "v": strconv.Itoa(v), "a": strconv.Itoa(a)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x along motion",
			coordinates: "1D Cartesian (x)", modelValidity: "constant acceleration, 1D rectilinear path",
			limitingCase: "v = v0 gives Delta x = 0",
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
	q := fmt.Sprintf("A stone is launched from height $y_0 = %d\\text{ m}$ with initial vertical velocity $v_{0y} = %d\\text{ m/s}$ in uniform gravity $g = 10\\text{ m/s}^2$ (neglect air drag). What is its height $y$ in meters at $t = %d\\text{ s}$? (enter a number)", y0, v0y, t)
	ex := fmt.Sprintf("Using $y(t) = y_0 + v_{0y} t - \\frac{1}{2} g t^2$, $y(%d) = %d + %d(%d) - 5(%d)^2 = %d\\text{ m}$.", t, y0, v0y, t, t, y)
	return mkProblem(cid, kp, "kin_proj_height_t", q, strconv.Itoa(y), ex,
		map[string]string{"y0": strconv.Itoa(y0), "v0y": strconv.Itoa(v0y), "g": "10", "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+y upward",
			coordinates: "2D Cartesian (x, y)", modelValidity: "uniform gravity, flat Earth, zero air drag",
			limitingCase: "t = 0 recovers y = y0; g -> 0 recovers straight-line ascent",
		})
}

func kinProjRangeHeight(cid string, kp int) generator.Problem {
	// Level-ground range R = 2 * v0x * v0y / g with g = 10 m/s^2
	g := 10
	v0x := rInt(6, 45)
	v0y := 5 * rInt(2, 16) // multiple of 5 so 2*v0x*v0y/10 is exact integer
	R := (2 * v0x * v0y) / g
	q := fmt.Sprintf("A projectile launches from level ground with velocity components $v_{0x} = %d\\text{ m/s}$ and $v_{0y} = %d\\text{ m/s}$ under uniform gravity $g = 10\\text{ m/s}^2$ (no drag). What is its horizontal range $R$ in meters? (enter a number)", v0x, v0y)
	ex := fmt.Sprintf("Flight time is $T = 2 v_{0y}/g = %d\\text{ s}$, giving horizontal range $R = v_{0x} T = %d \\cdot %d = %d\\text{ m}$.", 2*v0y/g, v0x, 2*v0y/g, R)
	return mkProblem(cid, kp, "kin_proj_range", q, strconv.Itoa(R), ex,
		map[string]string{"v0x": strconv.Itoa(v0x), "v0y": strconv.Itoa(v0y), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x forward, +y upward",
			coordinates: "2D Cartesian (x, y)", modelValidity: "level ground (y_f = y_0), uniform g, zero drag",
			limitingCase: "v0x = 0 or v0y = 0 yields R = 0",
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
	q := fmt.Sprintf("A launch ramp fires a projectile from the origin with $v_{0x} = %d\\text{ m/s}$ and $v_{0y} = %d\\text{ m/s}$ in uniform gravity $g = 10\\text{ m/s}^2$. What is its vertical height $y$ in meters when it reaches horizontal distance $x = %d\\text{ m}$? (enter a number)", v0x, v0y, x)
	ex := fmt.Sprintf("At $x = %d\\text{ m}$, flight time is $t = x/v_{0x} = %d\\text{ s}$, so $y = %d(%d) - 5(%d)^2 = %d\\text{ m}$.", x, k, v0y, k, k, y)
	return mkProblem(cid, kp, "kin_proj_traj_y", q, strconv.Itoa(y), ex,
		map[string]string{"v0x": strconv.Itoa(v0x), "v0y": strconv.Itoa(v0y), "x": strconv.Itoa(x), "g": "10"},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x forward, +y upward",
			coordinates: "2D Cartesian (x, y)", modelValidity: "uniform gravity, flat Earth, zero air drag",
			limitingCase: "x = 0 recovers y = 0; x = R recovers y = 0",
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
	q := fmt.Sprintf("A flywheel starts spinning at $\\omega_0 = %d\\text{ rad/s}$ and accelerates uniformly at $\\alpha = %d\\text{ rad/s}^2$. Through what total angle $\\Delta\\theta$ in radians does it turn in $t = %d\\text{ s}$? (enter a number)", w0, alpha, t)
	ex := fmt.Sprintf("Using $\\Delta\\theta = \\omega_0 t + \\frac{1}{2}\\alpha t^2 = %d(%d) + \\frac{1}{2}(%d)(%d)^2 = %d\\text{ rad}$.", w0, t, alpha, t, dtheta)
	return mkProblem(cid, kp, "kin_circ_angle", q, strconv.Itoa(dtheta), ex,
		map[string]string{"omega0": strconv.Itoa(w0), "alpha": strconv.Itoa(alpha), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "rad", dimension: "1", signConvention: "counterclockwise positive",
			coordinates: "planar circular (R, theta)", modelValidity: "rigid fixed-radius rotation, constant alpha",
			limitingCase: "alpha = 0 reduces to Delta theta = omega0*t",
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
		q := fmt.Sprintf("A sensor rides on the rim of a centrifuge of radius $R = %d\\text{ m}$ spinning uniformly at $\\omega = %d\\text{ rad/s}$. What is the magnitude of its centripetal acceleration $a_c$ in $\\text{m/s}^2$? (enter a number)", R2, w)
		ex := fmt.Sprintf("Centripetal acceleration is $a_c = \\omega^2 R = (%d)^2(%d) = %d\\text{ m/s}^2$.", w, R2, ac)
		return mkProblem(cid, kp, "kin_circ_ac_omega", q, strconv.Itoa(ac), ex,
			map[string]string{"R": strconv.Itoa(R2), "omega": strconv.Itoa(w)},
			physicsMeta{
				unit: "m/s^2", dimension: "L*T^-2", signConvention: "inward radial magnitude",
				coordinates: "planar circular (R, theta)", modelValidity: "constant radius R > 0, uniform circular speed",
				limitingCase: "omega = 0 gives a_c = 0",
			})
	}
	ac := (v * v) / R
	q := fmt.Sprintf("A car rounds a flat circular test track of radius $R = %d\\text{ m}$ at constant speed $v = %d\\text{ m/s}$. What is the magnitude of its centripetal acceleration $a_c$ in $\\text{m/s}^2$? (enter a number)", R, v)
	ex := fmt.Sprintf("Using $a_c = v^2/R = %d^2/%d = %d\\text{ m/s}^2$.", v, R, ac)
	return mkProblem(cid, kp, "kin_circ_ac_v", q, strconv.Itoa(ac), ex,
		map[string]string{"R": strconv.Itoa(R), "v": strconv.Itoa(v)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "inward radial magnitude",
			coordinates: "planar circular (R, theta)", modelValidity: "constant radius R > 0, constant speed",
			limitingCase: "R -> infinity at fixed v gives a_c -> 0 (straight line)",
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
	q := fmt.Sprintf("A point on a disk of radius $R = %d\\text{ m}$ has instantaneous angular speed $\\omega = %d\\text{ rad/s}$ and angular acceleration $\\alpha = %d\\text{ rad/s}^2$. Find the magnitude of its total acceleration in $\\text{m/s}^2$. Round to 2 decimal places.", R, w, alpha)
	ex := fmt.Sprintf("Tangential acceleration is $a_t = R\\alpha = %d\\text{ m/s}^2$ and centripetal acceleration is $a_c = R\\omega^2 = %d\\text{ m/s}^2$. Thus $a = \\sqrt{%d^2 + %d^2} = %s\\text{ m/s}^2$.", R*alpha, R*w*w, R*alpha, R*w*w, ansStr)
	return mkProblem(cid, kp, "kin_circ_total_a", q, ansStr, ex,
		map[string]string{"R": strconv.Itoa(R), "omega": strconv.Itoa(w), "alpha": strconv.Itoa(alpha)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "magnitude of orthogonal (a_t, a_c)",
			coordinates: "planar circular (R, theta)", modelValidity: "fixed radius R > 0, rigid circular path",
			limitingCase: "alpha = 0 gives a = R*omega^2",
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
	q := fmt.Sprintf("A bead moves along a rotating planar rod with $r(t) = %d + %d t$ (in meters) and angular velocity $\\dot{\\theta}(t) = %d + %d t$ (in rad/s). What is its transverse velocity component $v_\\theta$ in m/s at $t = %d\\text{ s}$? (enter a number)", r0, vr, w0, al, t)
	ex := fmt.Sprintf("At $t = %d\\text{ s}$, $r = %d\\text{ m}$ and $\\dot{\\theta} = %d\\text{ rad/s}$, so $v_\\theta = r\\dot{\\theta} = %d \\cdot %d = %d\\text{ m/s}$.", t, r, w, r, w, ans)
	return mkProblem(cid, kp, "kin_pol_vtheta", q, strconv.Itoa(ans), ex,
		map[string]string{"r0": strconv.Itoa(r0), "vr": strconv.Itoa(vr), "w0": strconv.Itoa(w0), "al": strconv.Itoa(al), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "counterclockwise +theta_hat",
			coordinates: "polar (r, theta)", modelValidity: "planar motion with r > 0",
			limitingCase: "theta_dot = 0 gives purely radial motion with v_theta = 0",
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
	q := fmt.Sprintf("In cylindrical coordinates, a particle sits at $r = %d\\text{ m}$ with $\\dot{r} = %d\\text{ m/s}$, $\\dot{\\theta} = %d\\text{ rad/s}$ and $\\dot{z} = %d\\text{ m/s}$. Find its total speed $v$ in m/s. Round to 2 decimal places.", r, rdot, w, zdot)
	ex := fmt.Sprintf("Compute $v_\\theta = r\\dot{\\theta} = %d\\text{ m/s}$. By orthogonality, $v = \\sqrt{(%d)^2 + (%d)^2 + (%d)^2} = %s\\text{ m/s}$.", r*w, rdot, r*w, zdot, ansStr)
	return mkProblem(cid, kp, "kin_pol_speed", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w), "zdot": strconv.Itoa(zdot)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "nonnegative scalar speed",
			coordinates: "cylindrical (r, theta, z)", modelValidity: "smooth trajectory away from r = 0",
			limitingCase: "rdot = zdot = 0 reduces to circular speed r*theta_dot",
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
	q := fmt.Sprintf("A particle in polar coordinates is at $r = %d\\text{ m}$ and $\\theta = %d^\\circ$ with $\\dot{r} = %d\\text{ m/s}$ and $\\dot{\\theta} = %d\\text{ rad/s}$. Find its Cartesian x-velocity component $v_x$ in m/s. Round to 2 decimal places.", r, deg, rdot, w)
	ex := fmt.Sprintf("Using $v_x = \\dot{r}\\cos\\theta - r\\dot{\\theta}\\sin\\theta = %d\\cos(%d^\\circ) - (%d)(%d)\\sin(%d^\\circ) = %s\\text{ m/s}$.", rdot, deg, r, w, deg, ansStr)
	return mkProblem(cid, kp, "kin_pol_vx", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "deg": strconv.Itoa(deg), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x along theta = 0 ray",
			coordinates: "polar (r, theta) to Cartesian (x, y)", modelValidity: "planar motion, r > 0",
			limitingCase: "theta = 0 gives v_x = rdot; theta = 90 deg gives v_x = -r*theta_dot",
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
	q := fmt.Sprintf("At a given instant in polar coordinates, a bead has $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\ddot{r} = %d\\text{ m/s}^2$ and $\\dot{\\theta} = %d\\text{ rad/s}$. What is its radial acceleration component $a_r$ in $\\text{m/s}^2$? (enter a number)", r, rdot, rddot, w)
	ex := fmt.Sprintf("Radial acceleration is $a_r = \\ddot{r} - r\\dot{\\theta}^2 = %d - (%d)(%d)^2 = %d\\text{ m/s}^2$ (independent of $\\dot{r}$).", rddot, r, w, ans)
	return mkProblem(cid, kp, "kin_pol_ar", q, strconv.Itoa(ans), ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "rddot": strconv.Itoa(rddot), "w": strconv.Itoa(w)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+r_hat radially outward",
			coordinates: "polar (r, theta)", modelValidity: "planar trajectory away from r = 0",
			limitingCase: "rddot = 0 gives purely inward centripetal acceleration -r*theta_dot^2",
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
	q := fmt.Sprintf("A robotic arm in polar coordinates has $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\dot{\\theta} = %d\\text{ rad/s}$ and $\\ddot{\\theta} = %d\\text{ rad/s}^2$. What is its transverse acceleration component $a_\\theta$ in $\\text{m/s}^2$? (enter a number)", r, rdot, w, alpha)
	ex := fmt.Sprintf("Transverse acceleration is $a_\\theta = r\\ddot{\\theta} + 2\\dot{r}\\dot{\\theta} = (%d)(%d) + 2(%d)(%d) = %d\\text{ m/s}^2$.", r, alpha, rdot, w, ans)
	return mkProblem(cid, kp, "kin_pol_atheta", q, strconv.Itoa(ans), ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "w": strconv.Itoa(w), "alpha": strconv.Itoa(alpha)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+theta_hat counterclockwise",
			coordinates: "polar (r, theta)", modelValidity: "planar motion with r > 0",
			limitingCase: "rdot = 0 reduces to circular tangential acceleration r*alpha",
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
	q := fmt.Sprintf("A particle in cylindrical coordinates has $r = %d\\text{ m}$, $\\dot{r} = %d\\text{ m/s}$, $\\ddot{r} = %d\\text{ m/s}^2$, $\\dot{\\theta} = %d\\text{ rad/s}$, $\\ddot{\\theta} = %d\\text{ rad/s}^2$ and $\\ddot{z} = %d\\text{ m/s}^2$. Find its acceleration magnitude in $\\text{m/s}^2$. Round to 2 decimal places.", r, rdot, rddot, w, al, zddot)
	ex := fmt.Sprintf("Compute $a_r = %d\\text{ m/s}^2$, $a_\\theta = %d\\text{ m/s}^2$ and $a_z = %d\\text{ m/s}^2$. The magnitude is $\\sqrt{a_r^2 + a_\\theta^2 + a_z^2} = %s\\text{ m/s}^2$.", int(ar), int(at), zddot, ansStr)
	return mkProblem(cid, kp, "kin_pol_amag", q, ansStr, ex,
		map[string]string{"r": strconv.Itoa(r), "rdot": strconv.Itoa(rdot), "rddot": strconv.Itoa(rddot), "w": strconv.Itoa(w), "al": strconv.Itoa(al), "zddot": strconv.Itoa(zddot)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "nonnegative magnitude",
			coordinates: "cylindrical (r, theta, z)", modelValidity: "smooth 3D path away from r = 0",
			limitingCase: "w = al = zddot = 0 reduces to |rddot|",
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
	q := fmt.Sprintf("In inertial frame S, a drone starts at $x_0 = %d\\text{ m}$ at $t = 0$ and moves at constant velocity $v = %d\\text{ m/s}$. Frame S' shares the origin at $t = 0$ and moves at $V = %d\\text{ m/s}$ relative to S. What is the drone's coordinate $x'$ in meters at $t = %d\\text{ s}$? (enter a number)", x0, v, V, t)
	ex := fmt.Sprintf("In frame S, $x(%d) = %d + (%d)(%d) = %d\\text{ m}$. By Galilean transformation, $x' = x - V t = %d - (%d)(%d) = %d\\text{ m}$.", t, x0, v, t, x0+v*t, x0+v*t, V, t, ans)
	return mkProblem(cid, kp, "kin_rel_galilean_x", q, strconv.Itoa(ans), ex,
		map[string]string{"x0": strconv.Itoa(x0), "v": strconv.Itoa(v), "V": strconv.Itoa(V), "t": strconv.Itoa(t)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "+x rightward",
			coordinates: "1D inertial frames S and S'", modelValidity: "Galilean relativity (|v|, |V| << c)",
			limitingCase: "V = 0 recovers x' = x; v = V keeps x' = x0 constant",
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
	q := fmt.Sprintf("A ferry with still-water speed $v_b = %d\\text{ m/s}$ crosses a river of width $W = %d\\text{ m}$ flowing east at $u = %d\\text{ m/s}$ along a path straight north to the opposite bank. How many seconds does the crossing take? Round to 2 decimal places.", vb, W, u)
	ex := fmt.Sprintf("To cancel the eastward current, the northward speed is $\\sqrt{%d^2 - %d^2} = %.4f\\text{ m/s}$. Crossing time is $t = %d / %.4f = %s\\text{ s}$.", vb, u, vNorth, W, vNorth, ansStr)
	return mkProblem(cid, kp, "kin_rel_river", q, ansStr, ex,
		map[string]string{"vb": strconv.Itoa(vb), "W": strconv.Itoa(W), "u": strconv.Itoa(u)},
		physicsMeta{
			unit: "s", dimension: "T", signConvention: "+x east, +y north",
			coordinates: "2D Cartesian (x, y)", modelValidity: "steady uniform current u < vb, Galilean speeds",
			limitingCase: "u -> 0 gives t = W/vb; u -> vb causes t -> infinity",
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
	q := fmt.Sprintf("In an inertial lab frame, a puck accelerates at $a = %d\\text{ m/s}^2$ along $+x$. A train carriage moves along $+x$ with instantaneous velocity $V = %d\\text{ m/s}$ and constant acceleration $A = %d\\text{ m/s}^2$. What is the puck's acceleration $a'$ in $\\text{m/s}^2$ measured by an observer inside the train? (enter a number)", aLab, vFrame, aFrame)
	ex := fmt.Sprintf("Differentiating $v' = v - V(t)$ gives $a' = a - A = %d - (%d) = %d\\text{ m/s}^2$ (independent of $V$).", aLab, aFrame, ans)
	return mkProblem(cid, kp, "kin_rel_acc", q, strconv.Itoa(ans), ex,
		map[string]string{"a": strconv.Itoa(aLab), "V": strconv.Itoa(vFrame), "A": strconv.Itoa(aFrame)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+x rightward",
			coordinates: "1D lab and accelerating train frames", modelValidity: "non-rotating translating frame, v << c",
			limitingCase: "A = 0 recovers Galilean acceleration invariance a' = a",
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
	q := fmt.Sprintf("A drone moves in the xy-plane with velocity $\\mathbf{v} = (%d, %d)\\text{ m/s}$ and acceleration $\\mathbf{a} = (%d, %d)\\text{ m/s}^2$. Find its tangential acceleration component $a_T$ in $\\text{m/s}^2$. Round to 2 decimal places.", vx, vy, ax, ay)
	ex := fmt.Sprintf("Speed is $v = \\sqrt{%d^2 + %d^2} = %.4f\\text{ m/s}$ and $\\mathbf{a}\\cdot\\mathbf{v} = %d$. Thus $a_T = %d / %.4f = %s\\text{ m/s}^2$.", vx, vy, v, ax*vx+ay*vy, ax*vx+ay*vy, v, ansStr)
	return mkProblem(cid, kp, "kin_intr_at", q, ansStr, ex,
		map[string]string{"vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy), "ax": strconv.Itoa(ax), "ay": strconv.Itoa(ay)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+T_hat along velocity",
			coordinates: "intrinsic Frenet (T, N)", modelValidity: "smooth path with nonzero speed v > 0",
			limitingCase: "a perpendicular to v gives a_T = 0 (constant instantaneous speed)",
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
	q := fmt.Sprintf("At a given instant, a particle in the xy-plane has velocity $\\mathbf{v} = (%d, %d)\\text{ m/s}$ and acceleration $\\mathbf{a} = (%d, %d)\\text{ m/s}^2$. Find the instantaneous radius of curvature $\\rho$ of its path in meters. Round to 2 decimal places.", vx, vy, ax, ay)
	ex := fmt.Sprintf("Here $v^2 = %d\\text{ m}^2/\\text{s}^2$ and $|\\mathbf{v}\\times\\mathbf{a}| = |(%d)(%d) - (%d)(%d)| = %d$. Thus $a_N = |\\mathbf{v}\\times\\mathbf{a}|/v$ and $\\rho = v^3/|\\mathbf{v}\\times\\mathbf{a}| = %s\\text{ m}$.", vx*vx+vy*vy, vx, ay, vy, ax, int(math.Abs(float64(cross))), ansStr)
	return mkProblem(cid, kp, "kin_intr_rho", q, ansStr, ex,
		map[string]string{"vx": strconv.Itoa(vx), "vy": strconv.Itoa(vy), "ax": strconv.Itoa(ax), "ay": strconv.Itoa(ay)},
		physicsMeta{
			unit: "m", dimension: "L", signConvention: "positive radius of curvature",
			coordinates: "intrinsic Frenet (T, N)", modelValidity: "smooth curved path with nonzero curvature",
			limitingCase: "collinear v and a gives curvature 0 and rho -> infinity",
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
	q := fmt.Sprintf("A roller-coaster car crests the hilltop of a parabolic track $y(x) = 20 - %.2f x^2$ (in meters) at $x = 0$ with speed $v = %d\\text{ m/s}$. What is the magnitude of its normal acceleration $a_N$ in $\\text{m/s}^2$ at the crest? Round to 2 decimal places.", cVal, v)
	ex := fmt.Sprintf("At $x = 0$, $y'(0) = 0$ and $|y''(0)| = 2(%.2f) = %.2f\\text{ m}^{-1}$, so $\\kappa = %.2f\\text{ m}^{-1}$ and $a_N = \\kappa v^2 = %.2f(%d)^2 = %s\\text{ m/s}^2$.", cVal, 2*cVal, 2*cVal, 2*cVal, v, ansStr)
	return mkProblem(cid, kp, "kin_intr_hill_an", q, ansStr, ex,
		map[string]string{"c": fmt.Sprintf("%.2f", cVal), "v": strconv.Itoa(v)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "downward toward center of curvature",
			coordinates: "planar track y(x) and Frenet (T, N)", modelValidity: "smooth curve at stationary point y' = 0",
			limitingCase: "c -> 0 flattens the track and gives a_N -> 0",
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
	q := fmt.Sprintf("A mechanical quantity $Q$ has base dimensions $M^{%d} L^{%d} T^{%d}$ and scales as $Q = C F^p \\ell^q m^r$, where $F$ is force ($M L T^{-2}$), $\\ell$ is length ($L$), $m$ is mass ($M$) and $C$ is dimensionless. What is the exponent $q$ of length $\\ell$? (enter a number)", a, b, c)
	ex := fmt.Sprintf("Matching time gives $-2p = %d \\implies p = %d$. Matching length gives $p + q = %d \\implies q = %d - %d = %d$.", c, p, b, b, p, qExp)
	return mkProblem(cid, kp, "kin_dim_exp_q", q, strconv.Itoa(qExp), ex,
		map[string]string{"dim_m": strconv.Itoa(a), "dim_l": strconv.Itoa(b), "dim_t": strconv.Itoa(c)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "signed power-law exponent",
			coordinates: "base dimension space (M, L, T)", modelValidity: "dimensional homogeneity of monomial scaling",
			limitingCase: "if [Q] = [F] (a=1, b=1, c=-2) then p=1, q=0, r=0",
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
	q := fmt.Sprintf("By dimensional analysis, high-speed aerodynamic drag scales as $F_d = C \\rho A v^2$, where $\\rho$ is fluid density, $A$ is area and $v$ is speed. If a test model experiences $F_1 = %d\\text{ N}$ of drag, what drag force in newtons acts when $\\rho$ is multiplied by %d, $A$ is multiplied by %d and $v$ is multiplied by %d? (enter a number)", f1, sRho, sA, sV)
	ex := fmt.Sprintf("Scaling gives $F_2 = F_1 \\cdot (%d)(%d)(%d)^2 = %d \\cdot %d = %d\\text{ N}$.", sRho, sA, sV, f1, sRho*sA*sV*sV, f2)
	return mkProblem(cid, kp, "kin_dim_drag_scale", q, strconv.Itoa(f2), ex,
		map[string]string{"f1": strconv.Itoa(f1), "s_rho": strconv.Itoa(sRho), "s_a": strconv.Itoa(sA), "s_v": strconv.Itoa(sV)},
		physicsMeta{
			unit: "N", dimension: "M*L*T^-2", signConvention: "positive drag force magnitude",
			coordinates: "dimensionless scaling ratios", modelValidity: "high-Reynolds-number quadratic drag regime",
			limitingCase: "all scale factors = 1 returns F2 = F1",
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
	q := fmt.Sprintf("The dimensionless Reynolds number is $\\text{Re} = \\rho v L / \\eta$. For a fluid of density $\\rho = %d\\text{ kg/m}^3$, flow speed $v = %d\\text{ m/s}$, obstacle length $L = %d\\text{ m}$ and dynamic viscosity $\\eta = %d\\text{ Pa}\\cdot\\text{s}$, what is $\\text{Re}$? (enter a number)", rho, v, L, eta)
	ex := fmt.Sprintf("Substituting SI values gives $\\text{Re} = (%d)(%d)(%d) / %d = %s$ (dimensionless).", rho, v, L, eta, ansStr)
	return mkProblem(cid, kp, "kin_dim_reynolds", q, ansStr, ex,
		map[string]string{"rho": strconv.Itoa(rho), "v": strconv.Itoa(v), "L": strconv.Itoa(L), "eta": strconv.Itoa(eta)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "positive dimensionless ratio",
			coordinates: "Buckingham Pi dimensionless group", modelValidity: "incompressible Newtonian fluid",
			limitingCase: "eta -> infinity gives Re -> 0 (creeping Stokes flow)",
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
	q := fmt.Sprintf("A mechanical assembly consists of $N = %d$ point masses moving in %d-dimensional space subject to $m = %d$ independent holonomic constraints. How many configuration degrees of freedom does the assembly have? (enter a number)", N, d, m)
	ex := fmt.Sprintf("Each independent holonomic constraint removes one coordinate: $n = d N - m = %d(%d) - %d = %d$.", d, N, m, dof)
	return mkProblem(cid, kp, "kin_const_dof", q, strconv.Itoa(dof), ex,
		map[string]string{"N": strconv.Itoa(N), "d": strconv.Itoa(d), "m": strconv.Itoa(m)},
		physicsMeta{
			unit: "dimensionless", dimension: "1", signConvention: "positive integer count",
			coordinates: "configuration space R^(dN)", modelValidity: "independent holonomic constraints (full-rank Jacobian)",
			limitingCase: "m = 0 recovers d*N unconstrained coordinates",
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
	q := fmt.Sprintf("Three blocks hang from an inextensible pulley rigging obeying the length constraint $%d y_1 + %d y_2 + %d y_3 = L_{\\text{eff}}$ (with $y_i$ measured downward). If $a_1 = %d\\text{ m/s}^2$ and $a_2 = %d\\text{ m/s}^2$, what is the acceleration $a_3$ in $\\text{m/s}^2$? (enter a number)", c1, c2, c3, a1, a2)
	ex := fmt.Sprintf("Differentiating twice gives $%d a_1 + %d a_2 + %d a_3 = 0$, so $a_3 = -(%d(%d) + %d(%d))/%d = %d\\text{ m/s}^2$.", c1, c2, c3, c1, a1, c2, a2, c3, a3)
	return mkProblem(cid, kp, "kin_const_pulley_acc", q, strconv.Itoa(a3), ex,
		map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "c3": strconv.Itoa(c3), "a1": strconv.Itoa(a1), "a2": strconv.Itoa(a2)},
		physicsMeta{
			unit: "m/s^2", dimension: "L*T^-2", signConvention: "+y downward from ceiling",
			coordinates: "1D vertical block depths (y1, y2, y3)", modelValidity: "taut inextensible massless rope",
			limitingCase: "a1 = a2 = 0 forces a3 = 0",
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
	q := fmt.Sprintf("A rigid ladder slides with its foot on a horizontal floor ($+x$) and its top against a vertical wall ($+y$). At the instant when $x = %d\\text{ m}$ and $y = %d\\text{ m}$, the foot moves away from the wall at $v_x = %d\\text{ m/s}$. Find the vertical velocity $v_y$ of the top end in m/s. Round to 2 decimal places.", x, y, vx)
	ex := fmt.Sprintf("Differentiating $x^2 + y^2 = L^2$ gives $x v_x + y v_y = 0$, so $v_y = -(%d)(%d)/%d = %s\\text{ m/s}$.", x, vx, y, ansStr)
	return mkProblem(cid, kp, "kin_const_ladder_vy", q, ansStr, ex,
		map[string]string{"x": strconv.Itoa(x), "y": strconv.Itoa(y), "vx": strconv.Itoa(vx)},
		physicsMeta{
			unit: "m/s", dimension: "L*T^-1", signConvention: "+x away from wall, +y upward",
			coordinates: "2D Cartesian wall-floor corner (x, y)", modelValidity: "rigid rod maintaining contact with both wall and floor",
			limitingCase: "vx = 0 gives vy = 0; as y -> 0, |vy| diverges until wall contact breaks",
		})
}
