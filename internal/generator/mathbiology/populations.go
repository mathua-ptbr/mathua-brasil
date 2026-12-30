package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genPopulations(kind string, kp int) generator.Problem {
	switch kind {
	case "pop_malthus_exp":
		N0 := limit(50, 900)
		r := limit(1, 30)
		t := limit(1, 20)
		rate := float64(r) / 100.0
		val := float64(N0) * math.Exp(rate*float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("A bacterial culture starts with %d cells and grows exponentially with constant per-capita growth rate %d percent per day. What is the population size after %d days? Round to two decimal places.", N0, r, t)
		ex := fmt.Sprintf("Exponential growth gives $N(t)=N_0 e^{rt}=%d\\,e^{(%d/100)(%d)} = %s$.", N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "cells", "count", "closed population with constant per-capita birth minus death rate", "r -> 0 gives the constant population N0", map[string]int{"N0": N0, "r": r, "t": t})

	case "pop_malthus_doubling":
		N0 := limit(50, 900)
		r := limit(1, 40)
		rate := float64(r) / 100.0
		val := math.Ln2 / rate
		ans := fmt2(val)
		q := fmt.Sprintf("A laboratory population of %d cells grows exponentially with per-capita growth rate %d percent per day. What is its doubling time in days? Round to two decimal places.", N0, r)
		ex := fmt.Sprintf("Doubling requires $e^{rt}=2$, so $t_d=\\ln 2/r = 0.693147/(%d/100) = %s$ days. The starting count %d cancels.", r, ans, N0)
		return emit(kind, kp, q, ans, ex, "days", "time", "constant exponential per-capita rate with no density dependence", "r -> 0 gives infinite doubling time", map[string]int{"N0": N0, "r": r})

	case "pop_malthus_discrete":
		N0 := limit(50, 900)
		r := limit(1, 30)
		t := limit(1, 15)
		factor := 1.0 + float64(r)/100.0
		val := float64(N0) * math.Pow(factor, float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("A population of %d individuals increases by %d percent per generation in a discrete geometric model. What is the population after %d generations? Round to two decimal places.", N0, r, t)
		ex := fmt.Sprintf("Each generation multiplies the count by $1+%d/100$, giving $N_t=%d(1+%d/100)^{%d}=%s$.", r, N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "discrete generations with a constant proportional increment", "r = 0 leaves the population unchanged", map[string]int{"N0": N0, "r": r, "t": t})

	case "pop_logistic_population":
		K := limit(10, 50) * 100
		N0 := limit(5, K/10)
		r := limit(1, 10)
		t := limit(1, 6)
		val := float64(K) / (1.0 + (float64(K-N0)/float64(N0))*math.Exp(-float64(r)*float64(t)))
		ans := fmt2(val)
		q := fmt.Sprintf("A logistic population has carrying capacity %d, initial size %d and intrinsic growth rate %d per unit time. What is its size after %d time units? Round to two decimal places.", K, N0, r, t)
		ex := fmt.Sprintf("The logistic solution is $N(t)=K/[1+((K-N_0)/N_0)e^{-rt}] = %d/[1+((%d-%d)/%d)e^{-%d\\cdot %d}] = %s$.", K, K, N0, N0, r, t, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "logistic growth with linear density dependence and constant K", "t -> infinity gives N -> K", map[string]int{"K": K, "N0": N0, "r": r, "t": t})

	case "pop_logistic_time_fraction":
		K := limit(10, 60) * 100
		f := limit(20, 90)
		upper := K*f/100 - 5
		if upper < 10 {
			upper = 10
		}
		N0 := limit(5, upper)
		r := limit(1, 10)
		A := float64(K-N0) / float64(N0)
		ratio := float64(f) / float64(100-f)
		val := math.Log(A*ratio) / float64(r)
		ans := fmt2(val)
		q := fmt.Sprintf("A logistic population with carrying capacity %d starts at size %d and grows at intrinsic rate %d per unit time. How long does it take to reach %d percent of carrying capacity? Round to two decimal places.", K, N0, r, f)
		ex := fmt.Sprintf("Solving $f=1/[1+((K-N_0)/N_0)e^{-rt}]$ gives $t=\\frac{1}{r}\\ln\\!\\left(\\frac{K-N_0}{N_0}\\frac{f}{1-f}\\right) = %s$ time units.", ans)
		return emit(kind, kp, q, ans, ex, "time units", "time", "logistic trajectory below carrying capacity", "initial size equal to the target fraction gives zero time", map[string]int{"K": K, "N0": N0, "r": r, "f": f})

	case "pop_logistic_growth_rate":
		K := limit(200, 2000)
		r := limit(1, 10)
		p := limit(10, K-10)
		val := float64(r) * float64(p) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("In a logistic model with carrying capacity %d and intrinsic rate %d per unit time, what is the instantaneous growth rate dN/dt at population size %d? Round to two decimal places.", K, r, p)
		ex := fmt.Sprintf("Substituting into $dN/dt=rN(1-N/K)$ gives $%d\\cdot %d\\,(1-%d/%d) = %s$ individuals per unit time.", r, p, p, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals per unit time", "count per time", "instantaneous logistic growth with constant K", "N = K gives zero growth rate", map[string]int{"K": K, "r": r, "p": p})

	case "allee_total_growth":
		K := limit(200, 1000)
		A := limit(5, K/3)
		p := limit(2, K-2)
		r := limit(5, 50)
		val := (float64(r) / 100.0) * float64(p) * (float64(p)/float64(A) - 1.0) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("A strong Allee model has growth rate %d percent per unit time, Allee threshold %d, carrying capacity %d and population %d. What is dN/dt in the model dN/dt = rN(N/A - 1)(1 - N/K)? Round to two decimal places.", r, A, K, p)
		ex := fmt.Sprintf("With $r=%d/100$, $N=%d$, $A=%d$ and $K=%d$, $dN/dt=%s$. Below the threshold A the product is negative, so the population declines.", r, p, A, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals per unit time", "count per time", "strong Allee growth with an unstable threshold A between 0 and K", "N = A and N = K are equilibria", map[string]int{"r": r, "A": A, "K": K, "p": p})

	case "allee_per_capita":
		K := limit(200, 1000)
		A := limit(5, K/3)
		p := limit(2, K-2)
		r := limit(5, 50)
		val := (float64(r) / 100.0) * (float64(p)/float64(A) - 1.0) * (1.0 - float64(p)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("For a strong Allee model with per-capita maximum rate %d percent per unit time, threshold %d, carrying capacity %d and population %d, what is the per-capita growth rate (1/N)dN/dt? Round to two decimal places.", r, A, K, p)
		ex := fmt.Sprintf("Dividing $rN(N/A-1)(1-N/K)$ by $N$ gives $(%d/100)(%d/%d-1)(1-%d/%d)=%s$.", r, p, A, p, K, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "strong Allee per-capita growth", "per-capita growth is zero at N = A and N = K", map[string]int{"r": r, "A": A, "K": K, "p": p})

	case "allee_max_growth_density":
		K := limit(200, 1000)
		A := limit(5, K/2)
		disc := float64(A*A) - float64(A*K) + float64(K*K)
		val := (float64(A) + float64(K) + math.Sqrt(disc)) / 3.0
		ans := fmt2(val)
		q := fmt.Sprintf("For the strong Allee model dN/dt = rN(N/A - 1)(1 - N/K) with threshold %d and carrying capacity %d, at what population density is total growth largest? Round to two decimal places.", A, K)
		ex := fmt.Sprintf("Setting the derivative of $N(N/A-1)(1-N/K)$ to zero gives $3N^2-2(A+K)N+AK=0$. The larger root is $[A+K+\\sqrt{A^2-AK+K^2}]/3 = %s$.", ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "unimodal recruitment between threshold A and carrying capacity K", "A -> 0 approaches the logistic peak K/2", map[string]int{"A": A, "K": K})

	case "harvest_msy":
		K := limit(10, 100) * 10
		r := limit(10, 80)
		val := (float64(r) / 100.0) * float64(K) / 4.0
		ans := fmt2(val)
		q := fmt.Sprintf("A logistic stock has carrying capacity %d and intrinsic rate %d percent per time unit. What is the maximum sustainable yield rK/4 in individuals per time unit? Round to two decimal places.", K, r)
		ex := fmt.Sprintf("The logistic yield curve peaks at $N=K/2$, giving $MSY=rK/4=(%d/100)\\cdot %d/4 = %s$.", r, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals per time unit", "count per time", "constant-yield harvest from a logistic stock", "harvest above MSY drives a saddle-node collapse", map[string]int{"K": K, "r": r})

	case "harvest_surviving_eq":
		K := limit(10, 100) * 10
		h := limit(10, 90)
		r := limit(10, 80)
		val := float64(K) / 2.0 * (1.0 + math.Sqrt(1.0-float64(h)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("A logistic stock with intrinsic rate %d percent per unit time and carrying capacity %d is harvested at a constant yield equal to %d percent of its maximum sustainable yield. What is the larger positive equilibrium population? Round to two decimal places.", r, K, h)
		ex := fmt.Sprintf("Solving $rN(1-N/K)=H$ with $H=%d/100\\cdot MSY$ gives $N_+=K[1+\\sqrt{1-h}]/2=%s$.", h, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "constant-yield harvest below the saddle-node threshold", "h = 100 percent merges the equilibria at K/2", map[string]int{"K": K, "r": r, "h": h})

	case "harvest_msy_effort":
		r := limit(10, 80)
		qcatch := limit(1, 20)
		val := float64(r) / (2.0 * float64(qcatch))
		ans := fmt2(val)
		q := fmt.Sprintf("In a Schaefer fishery the intrinsic growth rate is %d percent per unit time and the catchability coefficient is %d percent per unit effort. What effort level produces maximum sustainable yield? Round to two decimal places.", r, qcatch)
		ex := fmt.Sprintf("Equilibrium biomass under effort $E$ is $K(1-qE/r)$, so yield peaks at $E_{MSY}=r/(2q)=(%d/100)/(2\\cdot %d/100)=%s$.", r, qcatch, ans)
		return emit(kind, kp, q, ans, ex, "effort units", "effort", "Schaefer harvest proportional to effort and biomass", "doubling catchability halves the effort needed for MSY", map[string]int{"r": r, "q": qcatch})

	case "spruce_net_growth":
		K := limit(300, 1200)
		r := limit(5, 40)
		S := limit(20, 200)
		B := limit(10, 120)
		N := limit(2, K-2)
		val := (float64(r)/100.0)*float64(N)*(1.0-float64(N)/float64(K)) - float64(S)*float64(N)*float64(N)/(float64(B*B)+float64(N*N))
		ans := fmt2(val)
		q := fmt.Sprintf("In a spruce budworm model dN/dt = rN(1 - N/K) minus S times N squared divided by (B squared + N squared) with r = %d percent, K = %d, S = %d, B = %d and N = %d, what is the net growth rate? Round to two decimal places.", r, K, S, B, N)
		ex := fmt.Sprintf("Subtracting bird predation from logistic recruitment gives $(%d/100)(%d)(1-%d/%d) - %d\\cdot %d^2/(%d^2+%d^2) = %s$.", r, N, N, K, S, N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "individuals per time unit", "count per time", "logistic budworm growth with saturating avian predation", "large B removes predation and recovers logistic growth", map[string]int{"r": r, "K": K, "S": S, "B": B, "N": N})

	case "spruce_per_capita":
		K := limit(300, 1200)
		r := limit(5, 40)
		S := limit(20, 200)
		B := limit(10, 120)
		N := limit(2, K-2)
		val := (float64(r)/100.0)*(1.0-float64(N)/float64(K)) - float64(S)*float64(N)/(float64(B*B)+float64(N*N))
		ans := fmt2(val)
		q := fmt.Sprintf("For the spruce budworm model with r = %d percent, K = %d, S = %d, B = %d and population N = %d, what is the per-capita growth rate (1/N)dN/dt? Round to two decimal places.", r, K, S, B, N)
		ex := fmt.Sprintf("Dividing by N gives $(%d/100)(1-%d/%d) - %d\\cdot %d/(%d^2+%d^2) = %s$.", r, N, K, S, N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "spruce budworm per-capita dynamics", "per-capita growth crosses zero at outbreak and refuge equilibria", map[string]int{"r": r, "K": K, "S": S, "B": B, "N": N})

	case "spruce_saturation":
		B := limit(5, 150)
		N := limit(1, 300)
		S := limit(20, 200)
		val := 100.0 * float64(N*N) / float64(B*B+N*N)
		ans := fmt2(val)
		q := fmt.Sprintf("Bird predation in the spruce budworm model is S times N squared divided by (B squared + N squared) with S = %d and half-saturation scale B = %d. At density N = %d, what percentage of the maximum predation rate S is realized? Round to two decimal places.", S, B, N)
		ex := fmt.Sprintf("The fraction is $N^2/(B^2+N^2)=%d^2/(%d^2+%d^2)$, which is %s percent of S; the value of S only sets the ceiling.", N, B, N, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "type III saturating predation response", "N = B gives 50 percent of the maximum rate", map[string]int{"B": B, "N": N, "S": S})

	case "discrete_ricker_step":
		K := limit(200, 1500)
		N0 := limit(10, K)
		r := limit(10, 80)
		val := float64(N0) * math.Exp((float64(r)/100.0)*(1.0-float64(N0)/float64(K)))
		ans := fmt2(val)
		q := fmt.Sprintf("A Ricker population has carrying capacity %d, intrinsic growth parameter %d percent and current size %d. What is the next generation size N(t+1) = N(t) exp(r(1 - N(t)/K))? Round to two decimal places.", K, r, N0)
		ex := fmt.Sprintf("Substituting gives $N_{t+1}=%d\\,e^{(%d/100)(1-%d/%d)} = %s$.", N0, r, N0, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "single-generation Ricker map with density-dependent survival", "N0 = K keeps the population at K", map[string]int{"K": K, "N0": N0, "r": r})

	case "discrete_beverton_holt_step":
		K := limit(200, 1500)
		N0 := limit(10, K)
		R := limit(2, 10)
		val := float64(R*N0) / (1.0 + float64(R-1)*float64(N0)/float64(K))
		ans := fmt2(val)
		q := fmt.Sprintf("A Beverton-Holt stock has low-density multiplication factor R = %d, carrying capacity %d and current size %d. What is the next generation size R N/(1 + (R-1)N/K)? Round to two decimal places.", R, K, N0)
		ex := fmt.Sprintf("The next generation is $%d\\cdot %d/(1+%d\\cdot %d/%d) = %s$.", R, N0, R-1, N0, K, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "Beverton-Holt compensatory competition with fixed carrying capacity", "R = 1 leaves every generation unchanged", map[string]int{"K": K, "N0": N0, "R": R})

	case "discrete_ricker_multiplier":
		K := limit(100, 1000)
		r := limit(10, 90)
		val := 1.0 - float64(r)/100.0
		ans := fmt2(val)
		q := fmt.Sprintf("A Ricker map has carrying capacity %d and intrinsic growth parameter %d percent. What is the multiplier dF/dN evaluated at the positive fixed point N = K? Round to two decimal places.", K, r)
		ex := fmt.Sprintf("At $N=K$ the exponential factor is one and the derivative of $N e^{r(1-N/K)}$ is $1-r = 1-%d/100 = %s$.", r, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "linearization of the Ricker map at carrying capacity", "r = 0 gives a neutral multiplier; |1-r| > 1 destabilizes K", map[string]int{"K": K, "r": r})

	case "chaos_logistic_step":
		r4 := limit(150, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		val := r * x0 * (1.0 - x0)
		ans := fmt4(val)
		q := fmt.Sprintf("The discrete logistic map is x(t+1) = r x(t)(1 - x(t)) with r = %d/100 and x(0) = %d/100. What is x(1)? Give four decimal places.", r4, x)
		ex := fmt.Sprintf("Substituting gives $x_1=(%d/100)(%d/100)(1-%d/100)=%s$.", r4, x, x, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "discrete logistic map with non-overlapping generations", "x0 = 1 or 0 maps to extinction", map[string]int{"r4": r4, "x": x})

	case "chaos_fixed_point":
		r4 := limit(110, 400)
		val := 1.0 - 100.0/float64(r4)
		ans := fmt4(val)
		q := fmt.Sprintf("For the logistic map x(t+1) = r x(t)(1 - x(t)) with r = %d/100 and r > 1, what is the nonzero fixed point x* = 1 - 1/r? Give four decimal places.", r4)
		ex := fmt.Sprintf("Setting $x=rx(1-x)$ and dividing by $x$ gives $1=r(1-x^*)$, so $x^*=1-100/%d=%s$.", r4, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "logistic map fixed points for r > 1", "r = 1 merges the fixed point with zero", map[string]int{"r4": r4})

	case "chaos_second_iterate":
		r4 := limit(150, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		x1 := r * x0 * (1.0 - x0)
		val := r * x1 * (1.0 - x1)
		ans := fmt4(val)
		q := fmt.Sprintf("Apply the discrete logistic map x(t+1) = r x(t)(1 - x(t)) twice starting from x(0) = %d/100 with r = %d/100. What is x(2)? Give four decimal places.", x, r4)
		ex := fmt.Sprintf("First $x_1=%s$, then $x_2=(%d/100)(x_1)(1-x_1)=%s$.", fmt4(x1), r4, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "two iterations of the discrete logistic map", "period-doubling orbits repeat after two steps", map[string]int{"r4": r4, "x": x})

	case "cobweb_logistic_multiplier":
		r4 := limit(110, 400)
		n := limit(1, 10)
		r := float64(r4) / 100.0
		mult := math.Abs(2.0 - r)
		val := math.Pow(mult, float64(n))
		ans := fmt4(val)
		q := fmt.Sprintf("For the logistic map with r = %d/100, the multiplier at the nonzero fixed point has magnitude |2 - r|. What is that magnitude raised to the power %d? Give four decimal places.", r4, n)
		ex := fmt.Sprintf("The local multiplier magnitude is $|2-%d/100|=%s$, so after %d linearized cobweb steps the deviation factor is $%s$.", r4, fmt4(mult), n, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "linearized cobweb iteration near a stable fixed point", "multiplier magnitude below one contracts deviations", map[string]int{"r4": r4, "n": n})

	case "cobweb_linear_decay":
		a := limit(40, 95)
		n := limit(1, 10)
		val := 100.0 * math.Pow(float64(a)/100.0, float64(n))
		ans := fmt2(val)
		q := fmt.Sprintf("A cobweb map near its fixed point contracts deviations by a factor of %d percent per step. After %d steps, what percentage of the original deviation remains? Round to two decimal places.", a, n)
		ex := fmt.Sprintf("The deviation scales as $|a|^n=(%d/100)^{%d}$, leaving %s percent of the initial offset.", a, n, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "linear convergence of a cobweb map with multiplier a in (0,1)", "a = 100 percent never damps; n = 0 leaves all deviation", map[string]int{"a": a, "n": n})

	case "cobweb_map_excess":
		r4 := limit(110, 400)
		x := limit(10, 90)
		r := float64(r4) / 100.0
		x0 := float64(x) / 100.0
		val := r*x0*(1.0-x0) - x0
		ans := fmt4(val)
		q := fmt.Sprintf("In a cobweb construction for x(t+1) = r x(t)(1 - x(t)) with r = %d/100 and x(0) = %d/100, what is the signed vertical distance f(x(0)) - x(0) from the diagonal? Give four decimal places.", r4, x)
		ex := fmt.Sprintf("The map value is $%s$, so subtracting x(0) = %d/100 gives %s; a positive value steps right and a negative value steps left.", fmt4(r*x0*(1-x0)), x, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "single cobweb step relative to the diagonal", "zero excess means x0 is a fixed point", map[string]int{"r4": r4, "x": x})

	case "leslie_next_total":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		N1 := limit(10, 500)
		N2 := limit(10, 500)
		val := float64(f1*N1) + float64(f2*N2) + (float64(s)/100.0)*float64(N1)
		ans := fmt2(val)
		q := fmt.Sprintf("A two-stage Leslie matrix has fecundity %d in stage 1, fecundity %d in stage 2 and survival %d percent from stage 1 to stage 2. The current stage counts are %d and %d. What is the total population in the next generation? Round to two decimal places.", f1, f2, s, N1, N2)
		ex := fmt.Sprintf("Next counts are $N_1'=%d\\cdot %d + %d\\cdot %d$ and $N_2'=(%d/100)\\cdot %d$, so the total is %s.", f1, N1, f2, N2, s, N1, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "female-only Leslie projection with two age classes", "zero survival and zero fecundity give a zero population", map[string]int{"f1": f1, "f2": f2, "s": s, "N1": N1, "N2": N2})

	case "leslie_lambda":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		val := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("A two-stage Leslie matrix has first-stage fecundity %d, second-stage fecundity %d and stage-1 survival %d percent. What is its dominant eigenvalue? Round to two decimal places.", f1, f2, s)
		ex := fmt.Sprintf("The characteristic equation is $\\lambda^2-%d\\lambda-%d\\cdot %d/100=0$, so $\\lambda=[%d+\\sqrt{%d^2+4\\cdot %d\\cdot %d/100}]/2=%s$.", f1, f2, s, f1, f1, f2, s, ans)
		return emit(kind, kp, q, ans, ex, "per generation", "inverse time", "primitive two-stage Leslie matrix with nonnegative fecundities", "higher fecundity raises the dominant eigenvalue", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "leslie_stable_stage2":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		lambda := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		val := 100.0 * sv / (sv + lambda)
		ans := fmt2(val)
		q := fmt.Sprintf("A two-stage Leslie matrix has fecundities %d and %d and survival %d percent from stage 1 to stage 2. What percentage of the stable age distribution lies in stage 2? Round to two decimal places.", f1, f2, s)
		ex := fmt.Sprintf("The eigenvector satisfies $sN_1=\\lambda N_2$ with $\\lambda=%s$, so the stage-2 share is $s/(s+\\lambda)=%s$ percent.", fmt2(lambda), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "stable age distribution of a two-stage Leslie matrix", "if survival approaches zero the older class vanishes", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_r0":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		val := float64(f1) + (float64(s)/100.0)*float64(f2)
		ans := fmt2(val)
		q := fmt.Sprintf("In a two-age life table with fecundities %d at age 1 and %d at age 2 and survival %d percent to age 2, what is the net reproductive rate R0? Round to two decimal places.", f1, f2, s)
		ex := fmt.Sprintf("Each newborn leaves $%d$ offspring at age 1 and reaches age 2 with probability %d/100 to leave $%d$ more, so $R_0=%d+(%d/100)\\cdot %d=%s$.", f1, s, f2, f1, s, f2, ans)
		return emit(kind, kp, q, ans, ex, "offspring per newborn", "dimensionless", "age-structured life table with survival to age 2 and no further ages", "R0 > 1 means the cohort grows", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_generation_time":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		r0 := float64(f1) + sv*float64(f2)
		val := (float64(f1) + 2.0*sv*float64(f2)) / r0
		ans := fmt2(val)
		q := fmt.Sprintf("A two-age life table has fecundities %d at age 1 and %d at age 2, with survival %d percent to age 2. What is the cohort generation time T equal to the age-weighted sum of survival times fecundity divided by R0? Round to two decimal places.", f1, f2, s)
		ex := fmt.Sprintf("With $R_0=%s$ and age-weighted maternity $%d+2(%d/100)%d=%s$, the generation time is $%s/%s=%s$.", fmt2(r0), f1, s, f2, fmt2(float64(f1)+2*sv*float64(f2)), fmt2(float64(f1)+2*sv*float64(f2)), fmt2(r0), ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "cohort generation time in a stable age-structured life table", "all reproduction at age 1 gives T = 1", map[string]int{"f1": f1, "f2": f2, "s": s})

	case "pf_intrinsic_rate":
		f1 := limit(1, 20)
		f2 := limit(1, 30)
		s := limit(10, 90)
		sv := float64(s) / 100.0
		lambda := (float64(f1) + math.Sqrt(float64(f1*f1)+4.0*float64(f2)*sv)) / 2.0
		val := math.Log(lambda)
		ans := fmt4(val)
		q := fmt.Sprintf("A two-stage Leslie matrix has fecundities %d and %d and survival %d percent to age 2. What is the intrinsic rate of increase r = ln(lambda) of the dominant eigenvalue? Give four decimal places.", f1, f2, s)
		ex := fmt.Sprintf("The dominant eigenvalue is $\\lambda=%s$ and $r=\\ln\\lambda=%s$.", fmt2(lambda), ans)
		return emit(kind, kp, q, ans, ex, "per generation", "inverse time", "asymptotic exponential growth rate from the Perron eigenvalue", "lambda = 1 gives r = 0 and a stationary age-structured population", map[string]int{"f1": f1, "f2": f2, "s": s})
	}
	return emit(kind, kp, "Unhandled population family.", "0", "No model is attached to this family.", "none", "none", "unknown", "unknown", nil)
}
