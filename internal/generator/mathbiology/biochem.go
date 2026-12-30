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
		q := fmt.Sprintf("For an elementary bimolecular reaction with rate constant k = %d and reactant concentrations A = %d and B = %d, what is the mass-action reaction rate k A B? Round to two decimal places.", k, A, B)
		ex := fmt.Sprintf("The law of mass action gives $v=k[A][B]=%d\\cdot %d\\cdot %d = %s$.", k, A, B, ans)
		return emit(kind, kp, q, ans, ex, "concentration per time", "rate", "elementary irreversible bimolecular reaction in a well-mixed solution", "if either reactant is absent the rate is zero", map[string]int{"k": k, "A": A, "B": B})

	case "mass_action_equil_B":
		k1 := limit(1, 20)
		k2 := limit(1, 20)
		A0 := limit(10, 500)
		val := float64(k1*A0) / float64(k1+k2)
		ans := fmt2(val)
		q := fmt.Sprintf("A closed first-order interconversion A <-> B has forward rate constant %d, reverse rate constant %d and total concentration %d. At equilibrium, what is [B] = k1 A0/(k1+k2)? Round to two decimal places.", k1, k2, A0)
		ex := fmt.Sprintf("At equilibrium $k_1[A]=k_2[B]$ and $[A]+[B]=%d$, so $[B]=%d\\cdot %d/(%d+%d)=%s$.", A0, k1, A0, k1, k2, ans)
		return emit(kind, kp, q, ans, ex, "concentration", "concentration", "reversible first-order mass-action kinetics with conserved total species", "k1 = k2 gives equal halves at equilibrium", map[string]int{"k1": k1, "k2": k2, "A0": A0})

	case "mass_action_second_order":
		kpct := limit(1, 100)
		A0 := limit(1, 50)
		t := limit(1, 30)
		k := float64(kpct) / 100.0
		val := float64(A0) / (1.0 + k*float64(A0)*float64(t))
		ans := fmt4(val)
		q := fmt.Sprintf("A second-order decay obeys dA/dt = -k A squared with rate constant %d percent per concentration per time unit, initial concentration %d and elapsed time %d. What is A(t) = A0/(1 + k A0 t)? Give four decimal places.", kpct, A0, t)
		ex := fmt.Sprintf("Integrating $dA/dt=-kA^2$ gives $A(t)=%d/[1+(%d/100)(%d)(%d)]=%s$.", A0, kpct, A0, t, ans)
		return emit(kind, kp, q, ans, ex, "concentration", "concentration", "second-order self-reaction with equal stoichiometry", "concentration decays to zero only as time goes to infinity", map[string]int{"k": kpct, "A0": A0, "t": t})

	case "mm_velocity":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 200)
		val := float64(Vmax) * float64(S) / float64(Km+S)
		ans := fmt2(val)
		q := fmt.Sprintf("An enzyme has maximum velocity %d, Michaelis constant %d and substrate concentration %d. What is its Michaelis-Menten velocity Vmax S/(Km + S)? Round to two decimal places.", Vmax, Km, S)
		ex := fmt.Sprintf("Substituting gives $v=%d\\cdot %d/(%d+%d)=%s$.", Vmax, S, Km, S, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentration per time", "Michaelis-Menten rate under the quasi-steady-state approximation", "S = Km gives half of Vmax", map[string]int{"Vmax": Vmax, "Km": Km, "S": S})

	case "mm_substrate_fraction":
		Km := limit(1, 50)
		f := limit(10, 90)
		val := float64(Km) * float64(f) / float64(100-f)
		ans := fmt2(val)
		q := fmt.Sprintf("An enzyme has Michaelis constant %d and must operate at %d percent of its maximum velocity. What substrate concentration S = Km f/(1-f) is required? Round to two decimal places.", Km, f)
		ex := fmt.Sprintf("Solving $f=S/(K_m+S)$ gives $S=K_m f/(1-f)=%d\\cdot(%d/100)/(1-%d/100)=%s$.", Km, f, f, ans)
		return emit(kind, kp, q, ans, ex, "substrate concentration", "concentration", "Michaelis-Menten saturation with fixed Km", "f approaching 100 percent sends the required substrate to infinity", map[string]int{"Km": Km, "f": f})

	case "mm_km_from_velocity":
		Vmax := limit(50, 500)
		v := limit(Vmax/5, Vmax-1)
		S := limit(1, 100)
		val := float64(S) * float64(Vmax-v) / float64(v)
		ans := fmt2(val)
		q := fmt.Sprintf("An enzyme has Vmax = %d and reaches velocity %d at substrate concentration %d. What Michaelis constant Km = S(Vmax/v - 1) reproduces those measurements? Round to two decimal places.", Vmax, v, S)
		ex := fmt.Sprintf("Rearranging $v=V_{max}S/(K_m+S)$ gives $K_m=%d(%d/%d-1)=%s$.", S, Vmax, v, ans)
		return emit(kind, kp, q, ans, ex, "substrate concentration", "concentration", "Michaelis-Menten inversion from one steady-state velocity measurement", "v approaching Vmax sends the inferred Km to zero", map[string]int{"Vmax": Vmax, "v": v, "S": S})

	case "inhib_competitive":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 100)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Vmax*S) / (float64(Km)*(1.0+float64(I)/float64(Ki)) + float64(S))
		ans := fmt2(val)
		q := fmt.Sprintf("A competitive inhibitor has Vmax = %d, Km = %d, substrate %d, inhibitor %d and inhibition constant %d. What is the inhibited velocity Vmax S/[Km(1+I/Ki)+S]? Round to two decimal places.", Vmax, Km, S, I, Ki)
		ex := fmt.Sprintf("The apparent Km becomes $K_m(1+I/K_i)=%d(1+%d/%d)$, so $v=%s$.", Km, I, Ki, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentration per time", "competitive inhibition raising apparent Km at fixed Vmax", "at saturating substrate the velocity approaches Vmax", map[string]int{"Vmax": Vmax, "Km": Km, "S": S, "I": I, "Ki": Ki})

	case "inhib_apparent_km":
		Km := limit(1, 50)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Km) * (1.0 + float64(I)/float64(Ki))
		ans := fmt2(val)
		q := fmt.Sprintf("In competitive inhibition with Km = %d, inhibitor concentration %d and inhibition constant %d, what is the apparent Michaelis constant Km(1 + I/Ki)? Round to two decimal places.", Km, I, Ki)
		ex := fmt.Sprintf("The modifier multiplies Km by $1+%d/%d$, giving $K_m^{app}=%d\\cdot(1+%d/%d)=%s$.", I, Ki, Km, I, Ki, ans)
		return emit(kind, kp, q, ans, ex, "substrate concentration", "concentration", "competitive inhibition shifts Km without changing Vmax", "zero inhibitor recovers the uninhibited Km", map[string]int{"Km": Km, "I": I, "Ki": Ki})

	case "inhib_noncompetitive":
		Vmax := limit(50, 500)
		Km := limit(1, 50)
		S := limit(1, 100)
		I := limit(1, 100)
		Ki := limit(1, 50)
		val := float64(Vmax*S) / ((1.0 + float64(I)/float64(Ki)) * float64(Km+S))
		ans := fmt2(val)
		q := fmt.Sprintf("A pure noncompetitive inhibitor has Vmax = %d, Km = %d, substrate %d, inhibitor %d and inhibition constant %d. What is the inhibited velocity Vmax S/[(1+I/Ki)(Km+S)]? Round to two decimal places.", Vmax, Km, S, I, Ki)
		ex := fmt.Sprintf("The inhibitor divides Vmax by $1+%d/%d$, giving $v=(%d/%s)\\cdot %d/(%d+%d)=%s$.", I, Ki, Vmax, fmt4(1.0+float64(I)/float64(Ki)), S, Km, S, ans)
		return emit(kind, kp, q, ans, ex, "velocity", "concentration per time", "pure noncompetitive inhibition reducing Vmax without changing Km", "uninhibited velocity is recovered when I = 0", map[string]int{"Vmax": Vmax, "Km": Km, "S": S, "I": I, "Ki": Ki})

	case "hill_occupancy":
		S := limit(1, 100)
		Kd := limit(1, 50)
		n := limit(1, 4)
		sn := math.Pow(float64(S), float64(n))
		kn := math.Pow(float64(Kd), float64(n))
		val := 100.0 * sn / (kn + sn)
		ans := fmt2(val)
		q := fmt.Sprintf("A cooperative binding site obeys theta = S to the n/(Kd to the n + S to the n) with substrate %d, half-saturation constant %d and Hill coefficient %d. What percentage occupancy results? Round to two decimal places.", S, Kd, n)
		ex := fmt.Sprintf("Here $S^n=%s$ and $K_d^n=%s$, so $\\theta=%s/(%s+%s)$, which is %s percent.", fmtClean(sn), fmtClean(kn), fmtClean(sn), fmtClean(kn), fmtClean(sn), ans)
		return emit(kind, kp, q, ans, ex, "percent occupancy", "dimensionless", "Hill binding isotherm with coefficient n", "S = Kd gives 50 percent occupancy regardless of n", map[string]int{"S": S, "Kd": Kd, "n": n})

	case "hill_half_fraction_S":
		Kd := limit(1, 50)
		f := limit(10, 90)
		n := limit(1, 4)
		ratio := float64(f) / float64(100-f)
		val := float64(Kd) * math.Pow(ratio, 1.0/float64(n))
		ans := fmt2(val)
		q := fmt.Sprintf("A Hill binding curve has half-saturation constant %d and Hill coefficient %d. What substrate concentration produces %d percent occupancy? Round to two decimal places.", Kd, n, f)
		ex := fmt.Sprintf("Solving $f=S^n/(K_d^n+S^n)$ gives $S=K_d[f/(1-f)]^{1/n}=%d\\cdot(%d/%d)^{1/%d}=%s$.", Kd, f, 100-f, n, ans)
		return emit(kind, kp, q, ans, ex, "substrate concentration", "concentration", "inversion of the Hill occupancy function", "f = 50 percent always returns Kd", map[string]int{"Kd": Kd, "f": f, "n": n})

	case "hill_sensitivity":
		S := limit(1, 100)
		Kd := limit(1, 50)
		n := limit(1, 4)
		sn := math.Pow(float64(S), float64(n))
		kn := math.Pow(float64(Kd), float64(n))
		theta := sn / (kn + sn)
		val := float64(n) * (1.0 - theta)
		ans := fmt2(val)
		q := fmt.Sprintf("For a Hill occupancy curve with substrate %d, half-saturation constant %d and Hill coefficient %d, what is the log-log sensitivity d ln(theta)/d ln S = n(1 - theta)? Round to two decimal places.", S, Kd, n)
		ex := fmt.Sprintf("First $\\theta=%s$, so $n(1-\\theta)=%d(1-%s)=%s$. The response is steepest at half saturation.", fmt4(theta), n, fmt4(theta), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "local sensitivity of the Hill function", "at S = Kd the sensitivity equals n/2", map[string]int{"S": S, "Kd": Kd, "n": n})

	case "toggle_production":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		m := limit(1, 100)
		val := float64(alpha) / (1.0 + math.Pow(float64(m)/float64(K), float64(n)))
		ans := fmt2(val)
		q := fmt.Sprintf("In a genetic toggle switch one gene produces protein at rate alpha/(1 + (m/K) to the n) with alpha = %d, repression scale K = %d, Hill coefficient n = %d and repressor level m = %d. What is the production rate? Round to two decimal places.", alpha, K, n, m)
		ex := fmt.Sprintf("The repression factor is $(%d/%d)^%d=%s$, so production is $%d/[1+%s^%d]=%s$.", m, K, n, fmt4(math.Pow(float64(m)/float64(K), float64(n))), alpha, fmt4(float64(m)/float64(K)), n, ans)
		return emit(kind, kp, q, ans, ex, "protein per time", "rate", "mutual repression with Hill transcription and linear degradation", "m = 0 gives the unrepressed production alpha", map[string]int{"alpha": alpha, "K": K, "n": n, "m": m})

	case "toggle_stability_slope":
		m := limit(1, 100)
		K := limit(1, 100)
		n := limit(2, 4)
		x := float64(m) / float64(K)
		xn := math.Pow(x, float64(n))
		val := float64(n) * xn / (1.0 + xn)
		ans := fmt4(val)
		q := fmt.Sprintf("At the symmetric steady state of a genetic toggle, the protein level is m = %d, repression scale K = %d and Hill coefficient n = %d. What is the magnitude of the nullcline slope |df/dm| = n(m/K) to the n/[1 + (m/K) to the n]? Give four decimal places.", m, K, n)
		ex := fmt.Sprintf("With $x=m/K=%s$, the slope magnitude is $n x^n/(1+x^n)=%d\\cdot %s/(1+%s)=%s$.", fmt4(x), n, fmt4(xn), fmt4(xn), ans)
		return emit(kind, kp, q, ans, ex, "protein per time per protein", "inverse time", "linear stability of the symmetric toggle steady state", "bistability requires this slope magnitude to exceed the degradation rate", map[string]int{"m": m, "K": K, "n": n})

	case "toggle_critical_alpha":
		delta := limit(1, 20)
		K := limit(1, 100)
		n := limit(2, 4)
		ac := (float64(n) / float64(n-1)) * math.Pow(1.0/float64(n-1), 1.0/float64(n))
		val := ac * float64(delta) * float64(K)
		ans := fmt2(val)
		q := fmt.Sprintf("A symmetric genetic toggle has degradation rate delta = %d, repression scale K = %d and Hill coefficient n = %d. What critical production strength alpha critical = A critical times delta times K marks the onset of bistability, where A critical = [n/(n-1)](1/(n-1)) to the 1/n? Round to two decimal places.", delta, K, n)
		ex := fmt.Sprintf("For $n=%d$, the dimensionless threshold is $A_c=%s$, so $\\alpha_c=%s\\cdot %d\\cdot %d=%s$.", n, fmt4(ac), fmt4(ac), delta, K, ans)
		return emit(kind, kp, q, ans, ex, "protein per time", "rate", "symmetric two-gene toggle with equal degradation and Hill repression", "stronger production beyond alpha_c sustains two stable states", map[string]int{"delta": delta, "K": K, "n": n})

	case "repress_production":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		m := limit(1, 100)
		val := float64(alpha) / (1.0 + math.Pow(float64(m)/float64(K), float64(n)))
		ans := fmt2(val)
		q := fmt.Sprintf("In a three-gene repressilator ring, one promoter produces protein at rate alpha/(1 + (m/K) to the n) with alpha = %d, K = %d, n = %d and upstream repressor concentration m = %d. What is the production rate? Round to two decimal places.", alpha, K, n, m)
		ex := fmt.Sprintf("Substituting gives $%d/[1+(%d/%d)^%d]=%s$. Stronger upstream repression lowers transcription toward zero.", alpha, m, K, n, ans)
		return emit(kind, kp, q, ans, ex, "protein per time", "rate", "cyclic repression in a repressilator with Hill kinetics", "m much larger than K shuts production down", map[string]int{"alpha": alpha, "K": K, "n": n, "m": m})

	case "repress_delay_threshold":
		g := limit(5, 60)
		delta := limit(1, g-1)
		val := math.Acos(-float64(delta)/float64(g)) / math.Sqrt(float64(g*g-delta*delta))
		ans := fmt4(val)
		q := fmt.Sprintf("A delayed negative-feedback loop modeling repressilator delay has linear loop gain g = %d per hour and degradation rate delta = %d per hour, with g > delta. What delay threshold tau critical = arccos(-delta/g)/sqrt(g squared - delta squared) induces Hopf oscillations? Give four decimal places.", g, delta)
		ex := fmt.Sprintf("Setting $\\lambda=i\\omega$ in $\\lambda+\\delta+g e^{-\\lambda\\tau}=0$ gives $\\omega=\\sqrt{g^2-\\delta^2}$ and $\\cos(\\omega\\tau)=-\\delta/g$, so $\\tau_c=%s$ hours.", ans)
		return emit(kind, kp, q, ans, ex, "hours", "time", "linearized delayed negative feedback with constant degradation", "without sufficient gain g > delta no delayed Hopf oscillation occurs", map[string]int{"g": g, "delta": delta})

	case "repress_hill_slope":
		alpha := limit(10, 500)
		K := limit(1, 100)
		n := limit(2, 4)
		val := float64(alpha*n) / (4.0 * float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("A repressilator promoter has maximal production %d, repression scale %d and Hill coefficient %d. What is the magnitude of the production slope alpha n/(4K) at the half-repression point m = K? Round to two decimal places.", alpha, K, n)
		ex := fmt.Sprintf("Differentiating $\\alpha/[1+(m/K)^n]$ and evaluating at $m=K$ gives $\\alpha n/(4K)=%d\\cdot %d/(4\\cdot %d)=%s$.", alpha, n, K, ans)
		return emit(kind, kp, q, ans, ex, "protein per time per concentration", "inverse time", "slope of Hill repression at half-saturation", "steeper Hill cooperativity sharpens the switch", map[string]int{"alpha": alpha, "K": K, "n": n})

	case "nernst_monovalent":
		out := limit(5, 200)
		in := limit(5, 200)
		if out == in {
			out = out + 5
		}
		val := rtfMillivolt * math.Log(float64(out)/float64(in))
		ans := fmt2(val)
		q := fmt.Sprintf("At 310 K a monovalent ion has extracellular concentration %d mM and intracellular concentration %d mM. Using RT/F = 26.7 mV, what is its Nernst equilibrium potential E = 26.7 ln(out/in) in mV? Round to two decimal places.", out, in)
		ex := fmt.Sprintf("Substituting gives $E=26.7\\ln(%d/%d)=%s$ mV.", out, in, ans)
		return emit(kind, kp, q, ans, ex, "mV", "electric potential", "Nernst equilibrium for a monovalent ion at 310 K", "equal concentrations give zero potential", map[string]int{"out": out, "in": in})

	case "nernst_divalent":
		out := limit(5, 200)
		in := limit(5, 200)
		if out == in {
			out = out + 7
		}
		val := (rtfMillivolt / 2.0) * math.Log(float64(out)/float64(in))
		ans := fmt2(val)
		q := fmt.Sprintf("A divalent ion (z = 2) has extracellular concentration %d mM and intracellular concentration %d mM at 310 K. With RT/F = 26.7 mV, what is its Nernst potential E = (26.7/2) ln(out/in) in mV? Round to two decimal places.", out, in)
		ex := fmt.Sprintf("Dividing by valence gives $E=(26.7/2)\\ln(%d/%d)=%s$ mV.", out, in, ans)
		return emit(kind, kp, q, ans, ex, "mV", "electric potential", "Nernst equilibrium for a divalent ion with z = 2", "the divalent potential is half the monovalent potential for the same gradient", map[string]int{"out": out, "in": in})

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
		q := fmt.Sprintf("For a two-ion Goldman-Hodgkin-Katz membrane with sodium permeability %d, potassium permeability %d, extracellular Na %d, intracellular Na %d, extracellular K %d and intracellular K %d, what is V = 26.7 ln[(PNa Nao + PK Ko)/(PNa Nai + PK Ki)] in mV? Round to two decimal places.", PNa, PK, Nao, Nai, Ko, Ki)
		ex := fmt.Sprintf("The permeability-weighted numerator is $%d\\cdot %d + %d\\cdot %d=%s$ and the denominator is $%d\\cdot %d + %d\\cdot %d=%s$, so $V=26.7\\ln(%s/%s)=%s$ mV.", PNa, Nao, PK, Ko, fmtClean(num), PNa, Nai, PK, Ki, fmtClean(den), fmtClean(num), fmtClean(den), ans)
		return emit(kind, kp, q, ans, ex, "mV", "electric potential", "Goldman-Hodgkin-Katz voltage for two monovalent permeant ions", "if only potassium is permeable the expression reduces to the Nernst potential", map[string]int{"PNa": PNa, "PK": PK, "Nao": Nao, "Nai": Nai, "Ko": Ko, "Ki": Ki})

	case "hh_na_current":
		gmax := limit(10, 200)
		m := limit(10, 90)
		V := limit(-100, 100)
		E := limit(-100, 100)
		mv := float64(m) / 100.0
		val := float64(gmax) * mv * mv * mv * float64(V-E)
		ans := fmt2(val)
		q := fmt.Sprintf("In a Hodgkin-Huxley membrane the sodium maximum conductance is %d mS/cm squared, activation gate is %d percent and membrane potential and sodium reversal potential are %d mV and %d mV. What is the sodium current density g max times m cubed times (V - E Na) in uA/cm squared? Round to two decimal places.", gmax, m, V, E)
		ex := fmt.Sprintf("With $m=%d/100$, $I_{Na}=%d\\cdot m^3\\cdot(%d-%d)=%s$ uA/cm squared.", m, gmax, V, E, ans)
		return emit(kind, kp, q, ans, ex, "uA/cm squared", "current density", "Hodgkin-Huxley sodium conductance with activation gate cubed and fixed reversal potential", "at V = E_Na the net sodium current vanishes", map[string]int{"gmax": gmax, "m": m, "V": V, "E": E})

	case "hh_steady_state":
		alpha := limit(1, 100)
		beta := limit(1, 100)
		val := 100.0 * float64(alpha) / float64(alpha+beta)
		ans := fmt2(val)
		q := fmt.Sprintf("A Hodgkin-Huxley gating variable has opening rate alpha = %d per ms and closing rate beta = %d per ms at a fixed voltage. What percentage is its steady-state activation m infinity = alpha/(alpha+beta)? Round to two decimal places.", alpha, beta)
		ex := fmt.Sprintf("Setting $dm/dt=0$ gives $m_\\infty=%d/(%d+%d)$, which is %s percent.", alpha, alpha, beta, ans)
		return emit(kind, kp, q, ans, ex, "percent open", "dimensionless", "voltage-clamped first-order gate kinetics with constant rates", "equal opening and closing rates give 50 percent activation", map[string]int{"alpha": alpha, "beta": beta})

	case "hh_time_constant":
		alpha := limit(1, 100)
		beta := limit(1, 100)
		val := 1000.0 / float64(alpha+beta)
		ans := fmt2(val)
		q := fmt.Sprintf("A gating variable with opening rate %d per second and closing rate %d per second relaxes as dm/dt = alpha(1-m) - beta m. What is its time constant tau = 1/(alpha + beta) in milliseconds? Round to two decimal places.", alpha, beta)
		ex := fmt.Sprintf("The relaxation rate is $\\alpha+\\beta=%d$ per second, so $\\tau=1/%d$ seconds $=1000/%d=%s$ ms.", alpha+beta, alpha+beta, alpha+beta, ans)
		return emit(kind, kp, q, ans, ex, "milliseconds", "time", "first-order gating time constant at fixed voltage", "faster rates shorten the time constant", map[string]int{"alpha": alpha, "beta": beta})

	case "fhn_vnull_w":
		v10 := limit(-30, 30)
		i10 := limit(-20, 20)
		v := float64(v10) / 10.0
		I := float64(i10) / 10.0
		val := v - v*v*v/3.0 + I
		ans := fmt4(val)
		q := fmt.Sprintf("In the FitzHugh-Nagumo model the fast nullcline is w = v - v cubed/3 + I. At membrane coordinate v = %d/10 and applied current I = %d/10, what is w? Give four decimal places.", v10, i10)
		ex := fmt.Sprintf("Substituting gives $w=%s-(%s)^3/3+%s=%s$.", fmt4(v), fmt4(v), fmt4(I), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "FitzHugh-Nagumo fast cubic nullcline", "the cubic nullcline is N-shaped and drives excitability", map[string]int{"v10": v10, "i10": i10})

	case "fhn_wnull_w":
		v10 := limit(0, 50)
		a10 := limit(1, 20)
		b10 := limit(1, 20)
		val := float64(v10+a10) / float64(b10)
		ans := fmt4(val)
		q := fmt.Sprintf("In the FitzHugh-Nagumo model the slow nullcline is w = (v + a)/b. With v = %d/10, a = %d/10 and b = %d/10, what is w? Give four decimal places.", v10, a10, b10)
		ex := fmt.Sprintf("The ratio gives $w=(%s+%s)/%s=%s$.", fmt4(float64(v10)/10.0), fmt4(float64(a10)/10.0), fmt4(float64(b10)/10.0), ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "FitzHugh-Nagumo slow recovery nullcline", "larger b flattens the recovery nullcline", map[string]int{"v10": v10, "a10": a10, "b10": b10})

	case "fhn_trace":
		v10 := limit(-20, 20)
		eps := limit(1, 20)
		b := limit(1, 10)
		v := float64(v10) / 10.0
		ev := float64(eps) / 100.0
		val := 1.0 - v*v - ev*float64(b)
		ans := fmt4(val)
		q := fmt.Sprintf("The FitzHugh-Nagumo Jacobian at an equilibrium with v = %d/10 is [[1 - v squared, -1], [epsilon, -epsilon b]] with epsilon = %d percent and b = %d. What is its trace 1 - v squared - epsilon b? Give four decimal places.", v10, eps, b)
		ex := fmt.Sprintf("Evaluating gives $1-(%s)^2-(%d/100)(%d)=%s$. Negative trace contributes to stability of the resting state.", fmt4(v), eps, b, ans)
		return emit(kind, kp, q, ans, ex, "per time", "inverse time", "linearization of FitzHugh-Nagumo at an equilibrium", "larger |v| makes the resting equilibrium more stable", map[string]int{"v10": v10, "eps": eps, "b": b})

	case "if_firing_rate":
		tau := limit(5, 50)
		Vin := limit(20, 100)
		Vth := limit(1, 19)
		if Vin <= Vth {
			Vin = Vth + 5
		}
		val := 1000.0 / (float64(tau) * math.Log(float64(Vin)/float64(Vin-Vth)))
		ans := fmt2(val)
		q := fmt.Sprintf("A leaky integrate-and-fire neuron has membrane time constant %d ms, steady suprathreshold drive R I = %d mV and threshold %d mV. What is its firing rate 1000/[tau ln(Vin/(Vin - Vth))] in Hz? Round to two decimal places.", tau, Vin, Vth)
		ex := fmt.Sprintf("The interspike interval is $T=%d\\ln(%d/(%d-%d))=%s$ ms, so the rate is $1000/T=%s$ Hz.", tau, Vin, Vin, Vth, fmt4(float64(tau)*math.Log(float64(Vin)/float64(Vin-Vth))), ans)
		return emit(kind, kp, q, ans, ex, "Hz", "inverse time", "deterministic integrate-and-fire with constant drive and instantaneous reset", "drive approaching threshold makes the interspike interval diverge", map[string]int{"tau": tau, "Vin": Vin, "Vth": Vth})

	case "if_charging":
		Vinf := limit(10, 100)
		tau := limit(5, 50)
		t := limit(1, 100)
		val := float64(Vinf) * (1.0 - math.Exp(-float64(t)/float64(tau)))
		ans := fmt2(val)
		q := fmt.Sprintf("A subthreshold integrate-and-fire membrane has asymptotic drive %d mV and time constant %d ms, starting from rest. What membrane potential V(t) = Vinf(1 - exp(-t/tau)) is reached after %d ms? Round to two decimal places.", Vinf, tau, t)
		ex := fmt.Sprintf("Substituting gives $V=%d(1-e^{-%d/%d})=%s$ mV.", Vinf, t, tau, ans)
		return emit(kind, kp, q, ans, ex, "mV", "electric potential", "passive membrane charging toward a constant subthreshold drive", "t going to infinity approaches Vinf", map[string]int{"Vinf": Vinf, "tau": tau, "t": t})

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
		q := fmt.Sprintf("An integrate-and-fire neuron has time constant %d ms, constant drive %d mV, threshold %d mV and absolute refractory period %d ms. What is its firing rate 1000/(tau ln(Vin/(Vin - Vth)) + t ref) in Hz? Round to two decimal places.", tau, Vin, Vth, tref)
		ex := fmt.Sprintf("The charging time is $%s$ ms, so adding the %d ms refractory period gives period $%s$ ms and rate $%s$ Hz.", fmt4(is), tref, fmt4(is+float64(tref)), ans)
		return emit(kind, kp, q, ans, ex, "Hz", "inverse time", "integrate-and-fire neuron with a fixed absolute refractory period", "long refractory periods cap the maximum firing rate at 1000/t ref Hz", map[string]int{"tau": tau, "Vin": Vin, "Vth": Vth, "tref": tref})
	}
	return emit(kind, kp, "Unhandled biochemical or neural family.", "0", "No model is attached to this family.", "none", "none", "unknown", "unknown", nil)
}
