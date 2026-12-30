package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genInteracting(kind string, kp int) generator.Problem {
	switch kind {
	case "lv_prey_equilibrium":
		m := limit(10, 200)
		c := limit(1, 20)
		val := float64(m) / float64(c)
		ans := fmt2(val)
		q := fmt.Sprintf("Lotka-Volterra predator-prey dynamics follow dN/dt = rN - aNP and dP/dt = cNP - mP. The predator mortality is m = %d per unit time and the attack coefficient is c = %d. What is the nonzero prey equilibrium N* = m/c? Round to two decimal places.", m, c)
		ex := fmt.Sprintf("Setting $dP/dt=0$ gives $N^*=m/c=%d/%d=%s$.", m, c, ans)
		return emit(kind, kp, q, ans, ex, "prey", "count", "conservative Lotka-Volterra model with linear attack and mortality", "m = 0 gives a prey-only world with no predation equilibrium", map[string]int{"m": m, "c": c})

	case "lv_predator_equilibrium":
		r := limit(1, 100)
		a := limit(1, 20)
		val := float64(r) / float64(a)
		ans := fmt2(val)
		q := fmt.Sprintf("In the Lotka-Volterra model dN/dt = rN - aNP and dP/dt = cNP - mP, prey growth is r = %d per unit time and attack coefficient is a = %d. What is the nonzero predator equilibrium P* = r/a? Round to two decimal places.", r, a)
		ex := fmt.Sprintf("Setting $dN/dt=0$ at $N\\ne 0$ gives $P^*=r/a=%d/%d=%s$.", r, a, ans)
		return emit(kind, kp, q, ans, ex, "predators", "count", "Lotka-Volterra equilibrium with linear functional response", "r = 0 collapses the predator equilibrium to zero", map[string]int{"r": r, "a": a})

	case "lv_period":
		r := limit(1, 50)
		m := limit(1, 50)
		val := 2.0 * math.Pi / math.Sqrt(float64(r)*float64(m))
		ans := fmt4(val)
		q := fmt.Sprintf("Linearizing a Lotka-Volterra system around its interior equilibrium gives angular frequency sqrt(r m), where prey growth rate r = %d and predator mortality m = %d. What is the small-amplitude oscillation period 2 pi/sqrt(r m)? Give four decimal places.", r, m)
		ex := fmt.Sprintf("The period is $T=2\\pi/\\sqrt{rm}=6.283185/\\sqrt{%d\\cdot %d}=%s$ time units.", r, m, ans)
		return emit(kind, kp, q, ans, ex, "time units", "time", "small-amplitude linear approximation around the neutral center", "larger r or m shortens the cycle period", map[string]int{"r": r, "m": m})

	case "lvcomp_isocline1":
		K1 := limit(500, 1000)
		alpha := limit(10, 80)
		N2 := limit(10, K1/2)
		val := float64(K1) - (float64(alpha)/100.0)*float64(N2)
		ans := fmt2(val)
		q := fmt.Sprintf("In Lotka-Volterra competition, species 1 has carrying capacity %d and competition coefficient %d percent on species 2. Species 2 is at density %d. What is the species-1 zero-growth isocline value N1 = K1 - alpha12 N2? Round to two decimal places.", K1, alpha, N2)
		ex := fmt.Sprintf("Substituting gives $N_1=%d-(%d/100)\\cdot %d=%s$.", K1, alpha, N2, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "two-species Lotka-Volterra competition with linear isoclines", "N2 = 0 recovers the carrying capacity K1", map[string]int{"K1": K1, "alpha": alpha, "N2": N2})

	case "lvcomp_coexist":
		K1 := limit(500, 1000)
		K2 := limit(K1/2, 9*K1/10)
		a12 := limit(10, 40)
		a21 := limit(10, 40)
		al12 := float64(a12) / 100.0
		al21 := float64(a21) / 100.0
		val := (float64(K1) - al12*float64(K2)) / (1.0 - al12*al21)
		ans := fmt2(val)
		q := fmt.Sprintf("Lotka-Volterra competitors have carrying capacities %d and %d with competition coefficients %d percent and %d percent. Assuming stable coexistence, what is the equilibrium density N1? Round to two decimal places.", K1, K2, a12, a21)
		ex := fmt.Sprintf("Solving the two isoclines gives $N_1^*=(K_1-\\alpha_{12}K_2)/(1-\\alpha_{12}\\alpha_{21})=(%d-%d/100\\cdot %d)/(1-(%d/100)(%d/100))=%s$.", K1, a12, K2, a12, a21, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "coexistence when interspecific competition is weaker than intraspecific competition", "alpha product approaching 1 makes the equilibrium singular", map[string]int{"K1": K1, "K2": K2, "a12": a12, "a21": a21})

	case "lvcomp_invasion":
		r1 := limit(1, 10)
		a12 := limit(10, 80)
		K1 := limit(500, 1000)
		K2 := limit(K1/2, K1)
		val := float64(r1) * (1.0 - (float64(a12)/100.0)*float64(K2)/float64(K1))
		ans := fmt2(val)
		q := fmt.Sprintf("Species 1 grows at rate %d and has carrying capacity %d; species 2 is at its carrying capacity %d and exerts competition coefficient %d percent on species 1. What is species 1's per-capita invasion growth rate at the species-2 resident equilibrium? Round to two decimal places.", r1, K1, K2, a12)
		ex := fmt.Sprintf("At $N_2=K_2$, species 1 grows at $r_1(1-\\alpha_{12}K_2/K_1)=%d(1-(%d/100)(%d/%d))=%s$. Positive values mean species 1 can invade and species 2 alone is not stable.", r1, a12, K2, K1, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "invasion criterion at a monoculture resident equilibrium", "growth rate at zero means neutral coexistence", map[string]int{"r1": r1, "a12": a12, "K1": K1, "K2": K2})

	case "holling_type1":
		a := limit(1, 20)
		R := limit(10, 200)
		val := float64(a) * float64(R)
		ans := fmt2(val)
		q := fmt.Sprintf("A Holling Type I predator feeds at linear rate a R with attack rate a = %d and prey density R = %d. What is its consumption rate? Round to two decimal places.", a, R)
		ex := fmt.Sprintf("Type I consumption is proportional to prey density: $aR=%d\\cdot %d=%s$ prey per predator per time.", a, R, ans)
		return emit(kind, kp, q, ans, ex, "prey per predator per time", "rate", "Holling Type I functional response with constant search rate and no handling time", "R = 0 gives zero consumption; real predators eventually saturate", map[string]int{"a": a, "R": R})

	case "holling_type2":
		a := limit(1, 10)
		h := limit(1, 10)
		R := limit(1, 100)
		val := float64(a*R) / (1.0 + float64(a*h*R))
		ans := fmt2(val)
		q := fmt.Sprintf("A Holling Type II predator has attack rate a = %d, handling time h = %d and prey density R = %d. What is its feeding rate aR/(1+ahR)? Round to two decimal places.", a, h, R)
		ex := fmt.Sprintf("Substituting gives $f(R)=%d\\cdot %d/(1+%d\\cdot %d\\cdot %d)=%s$ prey per predator per time. As R grows the rate approaches the handling ceiling 1/h.", a, R, a, h, R, ans)
		return emit(kind, kp, q, ans, ex, "prey per predator per time", "rate", "Holling Type II response with search and handling time", "R -> infinity approaches 1/h; small R is approximately aR", map[string]int{"a": a, "h": h, "R": R})

	case "holling_type3":
		a := limit(1, 10)
		h := limit(1, 10)
		R := limit(1, 100)
		r2 := float64(R * R)
		val := float64(a) * r2 / (1.0 + float64(a*h)*r2)
		ans := fmt2(val)
		q := fmt.Sprintf("A Holling Type III predator has attack rate a = %d, handling time h = %d and prey density R = %d. What is its feeding rate a R squared/(1 + a h R squared)? Round to two decimal places.", a, h, R)
		ex := fmt.Sprintf("With $R^2=%d$, $f(R)=%d\\cdot %d/(1+%d\\cdot %d\\cdot %d)=%s$. The squared term creates sigmoidal switching at low prey density.", R*R, a, R*R, a, h, R*R, ans)
		return emit(kind, kp, q, ans, ex, "prey per predator per time", "rate", "Holling Type III sigmoidal response with learning or prey switching", "R -> infinity approaches 1/h; small R grows quadratically", map[string]int{"a": a, "h": h, "R": R})

	case "rm_prey_eq":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		val := float64(m) / (float64(a) * float64(e-m*h))
		ans := fmt2(val)
		q := fmt.Sprintf("Rosenzweig-MacArthur dynamics use f(N)=aN/(1+ahN) with a = %d, h = %d and predator parameters e = %d and m = %d. What is the prey equilibrium N* where predator growth vanishes, m/(a(e-mh))? Round to two decimal places.", a, h, e, m)
		ex := fmt.Sprintf("Setting $e f(N^*)=m$ gives $N^*=m/[a(e-mh)]=%d/[%d(%d-%d\\cdot %d)]=%s$. Positivity requires $e>mh$.", m, a, e, m, h, ans)
		return emit(kind, kp, q, ans, ex, "prey", "count", "Rosenzweig-MacArthur model with saturating type II predation", "e <= mh leaves no positive predator-sustaining prey level", map[string]int{"a": a, "h": h, "e": e, "m": m})

	case "rm_pred_eq":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		Nstar := float64(m) / (float64(a) * float64(e-m*h))
		K := int(Nstar) + limit(20, 200)
		r := limit(1, 10)
		val := float64(r) * Nstar * (1.0 - Nstar/float64(K)) * float64(e) / float64(m)
		ans := fmt2(val)
		q := fmt.Sprintf("Rosenzweig-MacArthur parameters are a = %d, h = %d, e = %d, m = %d, prey growth r = %d and carrying capacity K = %d. At the prey equilibrium N = m/[a(e-mh)], what is the predator equilibrium P = r N (1 - N/K)/f(N)? Round to two decimal places.", a, h, e, m, r, K)
		ex := fmt.Sprintf("Here $N^*=%s$ and $f(N^*)=m/e$, so $P^*=rN^*(1-N^*/K)e/m=%s$.", fmt2(Nstar), ans)
		return emit(kind, kp, q, ans, ex, "predators", "count", "interior equilibrium of the Rosenzweig-MacArthur model", "if N* reaches K the predator equilibrium collapses to zero", map[string]int{"a": a, "h": h, "e": e, "m": m, "r": r, "K": K})

	case "rm_hopf_K":
		a := limit(1, 10)
		h := limit(1, 5)
		m := limit(1, 8)
		e := limit(2, 20)
		if e <= m*h {
			e = m*h + limit(1, 5)
		}
		Nstar := float64(m) / (float64(a) * float64(e-m*h))
		val := 2.0*Nstar + 1.0/float64(a*h)
		ans := fmt2(val)
		q := fmt.Sprintf("For the Rosenzweig-MacArthur model with attack rate a = %d, handling time h = %d, conversion efficiency e = %d and predator mortality m = %d, the interior equilibrium loses stability when K reaches the Hopf threshold 2N* + 1/(a h). What is that critical carrying capacity? Round to two decimal places.", a, h, e, m)
		ex := fmt.Sprintf("With $N^*=m/[a(e-mh)]=%s$, the trace condition gives $K_H=2N^*+1/(ah)=%s$. Increasing K beyond it produces the paradox of enrichment limit cycle.", fmt2(Nstar), ans)
		return emit(kind, kp, q, ans, ex, "prey capacity", "count", "Hopf bifurcation condition of the Rosenzweig-MacArthur model", "enrichment beyond K_H destabilizes the coexistence equilibrium", map[string]int{"a": a, "h": h, "e": e, "m": m})

	case "mutualism_growth1":
		r1 := limit(1, 10)
		K1 := limit(500, 1000)
		b12 := limit(10, 80)
		N1 := limit(10, K1/2)
		N2 := limit(10, 200)
		val := float64(r1) * (1.0 - float64(N1)/float64(K1) + (float64(b12)/100.0)*float64(N2)/float64(K1))
		ans := fmt2(val)
		q := fmt.Sprintf("A facultative mutualist species 1 has growth rate %d, carrying capacity %d and benefit coefficient %d percent from species 2. At N1 = %d and N2 = %d, what is its per-capita growth rate r1(1 - N1/K1 + beta12 N2/K1)? Round to two decimal places.", r1, K1, b12, N1, N2)
		ex := fmt.Sprintf("Evaluating gives $%d(1-%d/%d+(%d/100)(%d/%d))=%s$.", r1, N1, K1, b12, N2, K1, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "facultative mutualism with linear benefit and logistic self-limitation", "zero partner N2 removes the mutualistic benefit", map[string]int{"r1": r1, "K1": K1, "b12": b12, "N1": N1, "N2": N2})

	case "mutualism_coexist":
		K1 := limit(200, 1000)
		K2 := limit(200, 1000)
		b12 := limit(10, 60)
		b21 := limit(10, 60)
		be12 := float64(b12) / 100.0
		be21 := float64(b21) / 100.0
		val := (float64(K1) + be12*float64(K2)) / (1.0 - be12*be21)
		ans := fmt2(val)
		q := fmt.Sprintf("Facultative mutualists have carrying capacities %d and %d and benefit coefficients %d percent and %d percent. What is the coexistence equilibrium density N1* = (K1 + beta12 K2)/(1 - beta12 beta21)? Round to two decimal places.", K1, K2, b12, b21)
		ex := fmt.Sprintf("Solving $N_1-\\beta_{12}N_2=K_1$ and $N_2-\\beta_{21}N_1=K_2$ gives $N_1^*=(%d+(%d/100)%d)/(1-(%d/100)(%d/100))=%s$.", K1, b12, K2, b12, b21, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "stable facultative mutualism with beta12*beta21 below one", "the product of benefits approaching one causes unbounded runaway growth", map[string]int{"K1": K1, "K2": K2, "b12": b12, "b21": b21})

	case "mutualism_beta_product":
		b12 := limit(10, 80)
		b21 := limit(10, 80)
		val := (float64(b12) / 100.0) * (float64(b21) / 100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("Two facultative mutualists have benefit coefficients beta12 = %d percent and beta21 = %d percent. What is the dimensionless product beta12 beta21 that decides whether linear coexistence remains stable? Give four decimal places.", b12, b21)
		ex := fmt.Sprintf("Converting percentages to decimals gives $(%d/100)(%d/100)=%s$. A product below one keeps the mutualism from running away.", b12, b21, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "stability test for symmetric and asymmetric facultative mutualism", "product equal to one is the runaway boundary", map[string]int{"b12": b12, "b21": b21})

	case "chemostat_mu":
		muMax := limit(10, 100)
		Ks := limit(1, 50)
		S := limit(1, 100)
		val := (float64(muMax) / 100.0) * float64(S) / (float64(Ks) + float64(S))
		ans := fmt4(val)
		q := fmt.Sprintf("Monod growth has maximum specific rate %d percent per hour, half-saturation constant %d and substrate concentration %d. What is the specific growth rate mu = mu max times S/(Ks + S) per hour? Give four decimal places.", muMax, Ks, S)
		ex := fmt.Sprintf("Substituting gives $(%d/100)\\cdot %d/(%d+%d)=%s$ per hour.", muMax, S, Ks, S, ans)
		return emit(kind, kp, q, ans, ex, "per hour", "inverse time", "Monod substrate-limited growth in a well-mixed chemostat", "S = Ks gives half the maximum specific rate", map[string]int{"muMax": muMax, "Ks": Ks, "S": S})

	case "chemostat_residual_substrate":
		muMax := limit(20, 100)
		D := limit(1, muMax-1)
		Ks := limit(1, 50)
		val := float64(D*Ks) / float64(muMax-D)
		ans := fmt2(val)
		q := fmt.Sprintf("A chemostat has maximum specific growth rate %d percent per hour, dilution rate %d percent per hour and Monod constant %d. What is the residual substrate concentration S* = D Ks/(mu max - D) at steady state? Round to two decimal places.", muMax, D, Ks)
		ex := fmt.Sprintf("Setting the dilution rate equal to Monod growth gives $S^*=%d\\cdot %d/(%d-%d)=%s$. Washout occurs when D reaches mu_max.", D, Ks, muMax, D, ans)
		return emit(kind, kp, q, ans, ex, "substrate units", "concentration", "steady state below washout with D < mu_max", "D approaching mu_max sends residual substrate to infinity", map[string]int{"muMax": muMax, "D": D, "Ks": Ks})

	case "chemostat_biomass":
		Y := limit(10, 90)
		Ks := limit(1, 50)
		muMax := limit(20, 100)
		D := limit(1, muMax/2)
		if D > 20 {
			D = 20
		}
		Sstar := float64(D*Ks) / float64(muMax-D)
		S0 := int(Sstar) + limit(5, 100)
		val := (float64(Y) / 100.0) * (float64(S0) - Sstar)
		ans := fmt2(val)
		q := fmt.Sprintf("A chemostat has yield %d percent, feed substrate %d, Monod constant %d, maximum growth rate %d percent per hour and dilution rate %d percent per hour. What is the steady-state biomass X = Y(S0 - S) with S = D Ks/(mu max - D)? Round to two decimal places.", Y, S0, Ks, muMax, D)
		ex := fmt.Sprintf("First $S^*=%d\\cdot %d/(%d-%d)=%s$, then $X^*=(%d/100)(%d-%s)=%s$.", D, Ks, muMax, D, fmt2(Sstar), Y, S0, fmt2(Sstar), ans)
		return emit(kind, kp, q, ans, ex, "biomass units", "concentration", "constant-yield biomass formation from consumed limiting substrate", "if feed equals residual substrate the biomass is zero", map[string]int{"Y": Y, "S0": S0, "Ks": Ks, "muMax": muMax, "D": D})

	case "levins_eq":
		c := limit(10, 80)
		e := limit(1, c-1)
		val := 100.0 * (1.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("In the Levins metapopulation model dp/dt = cp(1-p) - ep with colonization rate c = %d percent and extinction rate e = %d percent, what percentage of patches is occupied at the nonzero equilibrium? Round to two decimal places.", c, e)
		ex := fmt.Sprintf("The nonzero equilibrium is $p^*=1-e/c=1-%d/%d$, which is %s percent of patches.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Levins patch occupancy with propagule rain and constant extinction", "c <= e predicts regional extinction", map[string]int{"c": c, "e": e})

	case "levins_empty":
		c := limit(10, 80)
		e := limit(1, c-1)
		val := 100.0 * float64(e) / float64(c)
		ans := fmt2(val)
		q := fmt.Sprintf("A Levins metapopulation has colonization rate %d percent and extinction rate %d percent. At the nonzero equilibrium what percentage of patches is empty? Round to two decimal places.", c, e)
		ex := fmt.Sprintf("Empty patches make up $1-p^*=e/c=%d/%d$, which is %s percent.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Levins equilibrium with empty and occupied patch states", "e = c leaves no occupied patches", map[string]int{"c": c, "e": e})

	case "levins_rate":
		c := limit(10, 80)
		e := limit(1, c-1)
		p := limit(10, 90)
		pv := float64(p) / 100.0
		val := (float64(c)/100.0)*pv*(1.0-pv) - (float64(e)/100.0)*pv
		ans := fmt4(val)
		q := fmt.Sprintf("In the Levins model with colonization rate %d percent and extinction rate %d percent, what is the net rate of change dp/dt at current occupancy %d percent? Give four decimal places.", c, e, p)
		ex := fmt.Sprintf("Evaluating $dp/dt=(%d/100)(%d/100)(1-%d/100)-(%d/100)(%d/100)=%s$ per unit time.", c, p, p, e, p, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "instantaneous Levins occupancy dynamics away from equilibrium", "dp/dt vanishes at the equilibrium occupancy", map[string]int{"c": c, "e": e, "p": p})

	case "hab_loss_eq":
		c := limit(5, 100)
		e := limit(1, c-1)
		maxH := int(100.0*(1.0-float64(e)/float64(c))) - 3
		if maxH < 0 {
			maxH = 0
		}
		h := limit(0, maxH)
		val := 100.0 * (1.0 - float64(h)/100.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("A Levins metapopulation in a landscape with %d percent habitat destroyed has colonization rate %d and extinction rate %d per year. What percentage of the remaining landscape patches is occupied at equilibrium? Round to two decimal places.", h, c, e)
		ex := fmt.Sprintf("Habitat loss reduces available colonization to $(1-h)p$, so $p^*=1-h-e/c=1-%d/100-%d/%d$, which is %s percent.", h, e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "Levins model with permanently destroyed habitat fraction h", "h at the extinction threshold drives p* to zero", map[string]int{"c": c, "e": e, "h": h})

	case "hab_extinction_threshold":
		c := limit(5, 100)
		e := limit(1, c-1)
		val := 100.0 * (1.0 - float64(e)/float64(c))
		ans := fmt2(val)
		q := fmt.Sprintf("A metapopulation has colonization rate %d and extinction rate %d per year in an intact landscape. What percentage of habitat destruction is the extinction threshold h critical = 1 - e/c? Round to two decimal places.", c, e)
		ex := fmt.Sprintf("The threshold occurs when $1-h-e/c=0$, giving $h_c=1-%d/%d$, which is %s percent of habitat.", e, c, ans)
		return emit(kind, kp, q, ans, ex, "percent habitat lost", "dimensionless", "Levins metapopulation with permanent habitat loss", "loss beyond h_c forces regional extinction", map[string]int{"c": c, "e": e})

	case "hab_relaxation_time":
		c := limit(5, 100)
		e := limit(1, c-1)
		maxH := int(100.0*(1.0-float64(e)/float64(c))) - 4
		if maxH < 0 {
			maxH = 0
		}
		h := limit(0, maxH)
		ps := 1.0 - float64(h)/100.0 - float64(e)/float64(c)
		val := 1.0 / (float64(c) * ps)
		ans := fmt2(val)
		q := fmt.Sprintf("After habitat destruction of %d percent, a Levins metapopulation has colonization rate %d and extinction rate %d per year. At the new positive equilibrium, what is the linear relaxation time constant 1/[c(1-h-e/c)] in years? Round to two decimal places.", h, c, e)
		ex := fmt.Sprintf("Linearizing around $p^*=%s$ gives decay rate $c p^*=c(1-h-e/c)$, so the time constant is $1/(%s)=%s$ years.", fmt4(ps), fmt4(float64(c)*ps), ans)
		return emit(kind, kp, q, ans, ex, "years", "time", "linearized extinction debt decay toward the post-loss equilibrium", "near the extinction threshold the relaxation time diverges", map[string]int{"c": c, "e": e, "h": h})

	case "comm_trace":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		val := float64(-(a + d))
		ans := fmt2(val)
		q := fmt.Sprintf("A two-species community has Jacobian matrix [[-%d, %d], [%d, -%d]]. What is its trace? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("The trace is the sum of the diagonal entries: $-%d + (-%d) = %s$. Negative trace contributes to local stability.", a, d, ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "community Jacobian linearized at an interior equilibrium", "both diagonal entries must be negative for stable self-regulation", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "comm_det":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		val := float64(a*d - b*c)
		ans := fmt2(val)
		q := fmt.Sprintf("A two-species community Jacobian is [[-%d, %d], [%d, -%d]]. What is its determinant? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("The determinant is $(-%d)(-%d)-(%d)(%d)=%d-%d=%s$. Positive determinant and negative trace together give local stability.", a, d, b, c, a*d, b*c, ans)
		return emit(kind, kp, q, ans, ex, "per time squared", "inverse time squared", "two-species community Jacobian determinant", "det = 0 marks a zero eigenvalue and loss of hyperbolicity", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "comm_dominant_eig":
		a := limit(5, 30)
		d := limit(5, 30)
		b := limit(1, 10)
		c := limit(1, 10)
		disc := float64((a-d)*(a-d) + 4*b*c)
		val := (-(float64(a + d)) + math.Sqrt(disc)) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("A two-species community Jacobian is [[-%d, %d], [%d, -%d]]. What is the real part of the eigenvalue closest to zero, that is [-(a+d) + sqrt((a-d) squared + 4bc)]/2? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("With trace $-(a+d)=-%d$ and discriminant $(%d-%d)^2+4(%d)(%d)=%s$, the dominant real part is %s.", a+d, a, d, b, c, fmtClean(disc), ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "eigenvalues of a two-species community Jacobian", "negative dominant real part means local asymptotic stability", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "may_complexity":
		S := limit(5, 100)
		C := limit(5, 50)
		sigma := limit(5, 50)
		val := (float64(sigma) / 100.0) * math.Sqrt(float64(S)*float64(C)/100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("A random food web has %d species, connectance %d percent and interaction strength %d percent. What is May's complexity parameter sigma sqrt(S C)? Give four decimal places.", S, C, sigma)
		ex := fmt.Sprintf("Using connectance $C=%d/100$, $\\sigma\\sqrt{SC}=(%d/100)\\sqrt{%d\\cdot %d/100}=%s$. Values below one predict local stability in the random-matrix approximation.", C, sigma, S, C, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "May random-matrix stability criterion for a large random community", "more species or stronger links push the parameter above one", map[string]int{"S": S, "C": C, "sigma": sigma})

	case "may_critical_sigma":
		S := limit(5, 100)
		C := limit(5, 50)
		val := 1.0 / math.Sqrt(float64(S)*float64(C)/100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("For a random food web with %d species and connectance %d percent, what is the critical interaction strength sigma critical = 1/sqrt(S C) above which May's bound predicts instability? Give four decimal places.", S, C)
		ex := fmt.Sprintf("With $S=%d$ and $C=%d/100$, $\\sigma_c=1/\\sqrt{%d\\cdot %d/100}=%s$.", S, C, S, C, ans)
		return emit(kind, kp, q, ans, ex, "interaction strength", "rate", "May's asymptotic random-matrix bound", "larger S or C lowers the allowed interaction strength", map[string]int{"S": S, "C": C})

	case "may_max_species":
		sigma := limit(5, 50)
		C := limit(5, 50)
		val := 1e6 / (float64(sigma*sigma) * float64(C))
		ans := fmt2(val)
		q := fmt.Sprintf("A random ecological community has interaction strength %d percent and connectance %d percent. According to May's bound, how many species at most can remain stable before sigma sqrt(S C) reaches one? Round to two decimal places.", sigma, C)
		ex := fmt.Sprintf("Solving $\\sigma\\sqrt{SC}=1$ gives $S_c=1/(\\sigma^2 C)=1/[(%d/100)^2(%d/100)]=%s$ species.", sigma, C, ans)
		return emit(kind, kp, q, ans, ex, "species", "count", "inversion of May's stability bound for species richness", "stronger interactions or higher connectance reduce the maximum stable richness", map[string]int{"sigma": sigma, "C": C})
	}
	return emit(kind, kp, "Unhandled interacting family.", "0", "No model is attached to this family.", "none", "none", "unknown", "unknown", nil)
}
