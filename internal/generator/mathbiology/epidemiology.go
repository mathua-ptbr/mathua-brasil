package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func solveFinalSize(R0, s0 float64) float64 {
	// Solve z = s0 (1 - exp(-R0 z)) for the nontrivial final size z > 0.
	lo := 1e-12
	hi := s0
	f := func(z float64) float64 {
		return z - s0 + s0*math.Exp(-R0*z)
	}
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if f(mid) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

func genEpidemiology(kind string, kp int) generator.Problem {
	switch kind {
	case "sir_infections":
		beta := limit(10, 100)
		S := limit(100, 1000)
		I := limit(1, 100)
		R := limit(0, 500)
		N := S + I + R
		val := (float64(beta) / 100.0) * float64(S) * float64(I) / float64(N)
		ans := fmt2(val)
		q := fmt.Sprintf("A closed SIR population of N = %d has S = %d susceptible, I = %d infectious and R = %d recovered individuals. With transmission coefficient beta = %d percent per day, what is the daily incidence beta S I/N? Round to two decimal places.", N, S, I, R, beta)
		ex := fmt.Sprintf("The flow rate is $(%d/100)\\cdot %d\\cdot %d/%d = %s$ new infections per day.", beta, S, I, N, ans)
		return emit(kind, kp, q, ans, ex, "new infections per day", "count per time", "mass-action SIR transmission in a closed homogeneously mixed population", "I = 0 stops transmission completely", map[string]int{"beta": beta, "S": S, "I": I, "R": R, "N": N})

	case "sir_net_dI":
		beta := limit(20, 100)
		gamma := limit(5, 80)
		S := limit(100, 1000)
		I := limit(1, 100)
		R := limit(0, 300)
		N := S + I + R
		val := (float64(beta)/100.0)*float64(S)*float64(I)/float64(N) - (float64(gamma)/100.0)*float64(I)
		ans := fmt2(val)
		q := fmt.Sprintf("In an SIR model with beta = %d percent per day and recovery rate gamma = %d percent per day, the state has N = %d, S = %d, I = %d and R = %d. What is dI/dt = beta S I/N - gamma I? Round to two decimal places.", beta, gamma, N, S, I, R)
		ex := fmt.Sprintf("Subtracting recovery from incidence gives $(%d/100)(%d)(%d)/%d - (%d/100)(%d) = %s$ infectious individuals per day.", beta, S, I, N, gamma, I, ans)
		return emit(kind, kp, q, ans, ex, "infectious individuals per day", "count per time", "SIR infected-class balance with no demography", "dI/dt = 0 marks the epidemic peak", map[string]int{"beta": beta, "gamma": gamma, "S": S, "I": I, "R": R, "N": N})

	case "sir_peak_susceptible":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := 100.0 * float64(gamma) / float64(beta)
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR epidemic has transmission coefficient beta = %d percent per day and recovery rate gamma = %d percent per day. At the peak of the infected curve, what percentage of the population is susceptible? Round to two decimal places.", beta, gamma)
		ex := fmt.Sprintf("At the peak $dI/dt=0$, so $\\beta S/N=\\gamma$ and $S/N=\\gamma/\\beta=%d/%d$, which is %s percent.", gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "percent susceptible", "dimensionless", "SIR epidemic peak condition where infected growth rate is zero", "if gamma >= beta the infected curve never peaks upward", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_basic":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := float64(beta) / float64(gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR pathogen has transmission coefficient beta = %d percent per day and recovery rate gamma = %d percent per day. What is the basic reproduction number R0 = beta/gamma? Round to two decimal places.", beta, gamma)
		ex := fmt.Sprintf("The ratio of transmission to recovery gives $R_0=(%d/100)/(%d/100)=%d/%d=%s$.", beta, gamma, beta, gamma, ans)
		return emit(kind, kp, q, ans, ex, "secondary infections per case", "dimensionless", "SIR model with exponentially distributed infectious period", "R0 = 1 is the epidemic threshold", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_growth_rate":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := float64(beta-gamma) / 100.0
		ans := fmt4(val)
		q := fmt.Sprintf("For an SIR pathogen with beta = %d percent per day and gamma = %d percent per day, what is the early exponential growth rate r = beta - gamma of the infected class? Give four decimal places.", beta, gamma)
		ex := fmt.Sprintf("Linearizing near the disease-free state gives $r=(%d-%d)/100=%s$ per day.", beta, gamma, ans)
		return emit(kind, kp, q, ans, ex, "per day", "inverse time", "early SIR growth while almost everyone is susceptible", "r = 0 occurs exactly at R0 = 1", map[string]int{"beta": beta, "gamma": gamma})

	case "r0_threshold_s":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		val := 100.0 * float64(gamma) / float64(beta)
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR pathogen has beta = %d percent per day and gamma = %d percent per day. What susceptible percentage is the epidemic threshold S critical/N = 1/R0? Round to two decimal places.", beta, gamma)
		ex := fmt.Sprintf("The threshold satisfies $S/N=1/R_0=\\gamma/\\beta=%d/%d$, which is %s percent susceptible.", gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "percent susceptible", "dimensionless", "herd-immunity threshold of the SIR model", "below this susceptible share each case produces fewer than one new infection", map[string]int{"beta": beta, "gamma": gamma})

	case "final_size_residual_s":
		R0pct := limit(150, 500)
		zpct := limit(10, 90)
		R0 := float64(R0pct) / 100.0
		z := float64(zpct) / 100.0
		val := 100.0 * math.Exp(-R0*z)
		ans := fmt2(val)
		q := fmt.Sprintf("In an SIR epidemic with R0 = %d percent and final infected fraction z = %d percent, what percentage of the population remains susceptible according to s infinity = exp(-R0 z)? Round to two decimal places.", R0pct, zpct)
		ex := fmt.Sprintf("Substituting gives $s_\\infty=e^{-(%d/100)(%d/100)}=%s$, so %s percent remain susceptible.", R0pct, zpct, fmt4(math.Exp(-R0*z)), ans)
		return emit(kind, kp, q, ans, ex, "percent susceptible", "dimensionless", "final-size balance between susceptibles and cumulative infections", "larger R0 or attack rate leaves fewer susceptibles", map[string]int{"R0": R0pct, "z": zpct})

	case "final_size_peak":
		var R0pct, s0pct int
		var Ipeak float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(140, 500)
			s0pct = limit(70, 100)
			R0 := float64(R0pct) / 100.0
			s0 := float64(s0pct) / 100.0
			if R0*s0 <= 1.15 {
				continue
			}
			Ipeak = s0 - 1.0/R0 - (1.0/R0)*math.Log(R0*s0)
			if Ipeak > 0.02 {
				break
			}
		}
		if Ipeak < 0.02 {
			R0pct, s0pct = 300, 100
			R0 := 3.0
			Ipeak = 1.0 - 1.0/R0 - math.Log(R0)/R0
		}
		val := 100.0 * Ipeak
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR epidemic starts with susceptible fraction s0 = %d percent and has R0 = %d percent. What is the peak infectious prevalence I peak = s0 - 1/R0 - (1/R0) ln(R0 s0), in percent of the population? Round to two decimal places.", s0pct, R0pct)
		ex := fmt.Sprintf("At the peak $s=1/R_0$; integrating $dI/ds=-1+1/(R_0 s)$ gives $I_{peak}=%s-1/%s-(1/%s)\\ln(%s\\cdot %s)=%s$, or %s percent.", fmt2(float64(s0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), fmt2(float64(s0pct)/100), fmt4(Ipeak), ans)
		return emit(kind, kp, q, ans, ex, "percent of population", "dimensionless", "SIR epidemic with initial susceptible fraction below one and negligible initial infected", "the peak coincides with the threshold susceptible fraction 1/R0", map[string]int{"R0": R0pct, "s0": s0pct})

	case "final_size_z":
		var R0pct, s0pct int
		var z float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(130, 500)
			s0pct = limit(70, 100)
			R0 := float64(R0pct) / 100.0
			s0 := float64(s0pct) / 100.0
			if R0*s0 < 1.12 {
				continue
			}
			z = solveFinalSize(R0, s0)
			if z > 0.02 {
				break
			}
		}
		if z <= 0.02 {
			R0pct, s0pct = 300, 100
			z = solveFinalSize(3.0, 1.0)
		}
		val := 100.0 * z
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR epidemic has R0 = %d percent and begins with susceptible fraction s0 = %d percent. Solving the final-size equation z = s0(1 - exp(-R0 z)) for the positive attack rate z, what percentage of the population is infected? Round to two decimal places.", R0pct, s0pct)
		ex := fmt.Sprintf("The nontrivial root of $z=s_0(1-e^{-R_0 z})$ with $R_0=%s$ and $s_0=%s$ is $z=%s$, which is %s percent.", fmt2(float64(R0pct)/100), fmt2(float64(s0pct)/100), fmt4(z), ans)
		return emit(kind, kp, q, ans, ex, "percent infected", "dimensionless", "SIR final-size relation over a complete epidemic wave", "R0*s0 at or below one yields zero final size", map[string]int{"R0": R0pct, "s0": s0pct})

	case "herd_threshold":
		R0pct := limit(105, 1000)
		val := 100.0 - 10000.0/float64(R0pct)
		ans := fmt2(val)
		q := fmt.Sprintf("A pathogen has basic reproduction number R0 = %d percent. What percentage of the population must be immune to reach the herd-immunity threshold 1 - 1/R0? Round to two decimal places.", R0pct)
		ex := fmt.Sprintf("With $R_0=%s$, the threshold is $1-1/R_0=1-%s=1-100/%d$, which is %s percent.", fmt2(float64(R0pct)/100), fmt2(float64(R0pct)/100), R0pct, ans)
		return emit(kind, kp, q, ans, ex, "percent immune", "dimensionless", "perfectly immunizing infection in a homogeneously mixed population", "R0 near one requires almost no immunity; larger R0 raises the threshold", map[string]int{"R0": R0pct})

	case "herd_vaccine_cov":
		var R0pct, effpct int
		var pct float64
		for tries := 0; tries < 1000; tries++ {
			R0pct = limit(120, 600)
			effpct = limit(50, 100)
			pct = 10000.0 * float64(R0pct-100) / (float64(R0pct) * float64(effpct))
			if pct <= 100.0 {
				break
			}
		}
		if pct > 100.0 {
			R0pct, effpct = 200, 100
			pct = 50
		}
		ans := fmt2(pct)
		q := fmt.Sprintf("A vaccine has efficacy %d percent against a pathogen with R0 = %d percent. What percentage of the population must be vaccinated to push the effective reproduction number to one? Round to two decimal places.", effpct, R0pct)
		ex := fmt.Sprintf("Requiring $R_0(1-e p)=1$ gives $p=(1-1/R_0)/e=[1-100/%d]/(%d/100)$, which is %s percent.", R0pct, effpct, ans)
		return emit(kind, kp, q, ans, ex, "percent vaccinated", "dimensionless", "leaky or all-or-nothing vaccine with constant efficacy in a homogeneous population", "perfect efficacy recovers the classical herd-immunity threshold", map[string]int{"R0": R0pct, "eff": effpct})

	case "herd_effective_r":
		R0pct := limit(120, 600)
		cov := limit(10, 90)
		eff := limit(50, 100)
		R0 := float64(R0pct) / 100.0
		val := R0 * (1.0 - (float64(eff)/100.0)*(float64(cov)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("A pathogen has R0 = %d percent. Vaccination coverage is %d percent and vaccine efficacy is %d percent. What is the effective reproduction number R0(1 - e p)? Round to two decimal places.", R0pct, cov, eff)
		ex := fmt.Sprintf("Substituting gives $%s(1-(%d/100)(%d/100))=%s$. The epidemic still grows when this value exceeds one.", fmt2(R0), eff, cov, ans)
		return emit(kind, kp, q, ans, ex, "effective secondary infections per case", "dimensionless", "homogeneous leaky vaccine with random mixing", "full coverage with full efficacy drives Re to zero", map[string]int{"R0": R0pct, "cov": cov, "eff": eff})

	case "sis_prevalence":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 10000)
		val := 100.0 * (1.0 - float64(gamma)/float64(beta))
		ans := fmt2(val)
		q := fmt.Sprintf("An SIS infection in a population of %d has transmission rate beta = %d percent per day and recovery rate gamma = %d percent per day. What percentage of the population is infectious at the endemic equilibrium 1 - gamma/beta? Round to two decimal places.", N, beta, gamma)
		ex := fmt.Sprintf("Setting $\\beta I(1-I/N)=\\gamma I$ gives $I^*/N=1-\\gamma/\\beta=1-%d/%d$, which is %s percent; the population size %d cancels from the fraction.", gamma, beta, ans, N)
		return emit(kind, kp, q, ans, ex, "percent infectious", "dimensionless", "SIS model with homogeneous mixing and no immunity", "gamma reaching beta eliminates the endemic state", map[string]int{"beta": beta, "gamma": gamma, "N": N})

	case "sis_infected_count":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 10000)
		val := float64(N) * (1.0 - float64(gamma)/float64(beta))
		ans := fmt2(val)
		q := fmt.Sprintf("An SIS model in a population of N = %d has beta = %d percent per day and recovery gamma = %d percent per day. How many individuals are infectious at the endemic equilibrium N(1 - gamma/beta)? Round to two decimal places.", N, beta, gamma)
		ex := fmt.Sprintf("Multiplying the endemic fraction by N gives $%d(1-%d/%d)=%s$ infectious individuals.", N, gamma, beta, ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "SIS endemic equilibrium with constant population size", "no endemic infection exists when gamma >= beta", map[string]int{"beta": beta, "gamma": gamma, "N": N})

	case "sis_net_growth":
		beta := limit(20, 100)
		gamma := limit(5, beta-1)
		N := limit(100, 5000)
		I := limit(1, N-1)
		val := (float64(beta)/100.0)*float64(I)*(1.0-float64(I)/float64(N)) - (float64(gamma)/100.0)*float64(I)
		ans := fmt2(val)
		q := fmt.Sprintf("An SIS model with beta = %d percent per day, gamma = %d percent per day and population N = %d currently has %d infectious individuals. What is dI/dt = beta I(1 - I/N) - gamma I? Round to two decimal places.", beta, gamma, N, I)
		ex := fmt.Sprintf("Evaluating gives $(%d/100)(%d)(1-%d/%d)-(%d/100)(%d)=%s$ individuals per day.", beta, I, I, N, gamma, I, ans)
		return emit(kind, kp, q, ans, ex, "infectious individuals per day", "count per time", "quadratic SIS incidence with recovery", "growth is zero at the endemic prevalence and at zero", map[string]int{"beta": beta, "gamma": gamma, "N": N, "I": I})

	case "seir_serial_interval":
		sigma := limit(10, 100)
		gamma := limit(10, 100)
		val := 100.0/float64(sigma) + 100.0/float64(gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("An SEIR model has incubation rate sigma = %d percent per day and recovery rate gamma = %d percent per day. Assuming independent exponential latent and infectious periods, what is the mean serial interval 1/sigma + 1/gamma in days? Round to two decimal places.", sigma, gamma)
		ex := fmt.Sprintf("The mean latent time is $100/%d$ days and the mean infectious time is $100/%d$ days; their sum is %s days.", sigma, gamma, ans)
		return emit(kind, kp, q, ans, ex, "days", "time", "SEIR model with independent exponential latent and infectious stages", "very fast stages shrink the serial interval toward zero", map[string]int{"sigma": sigma, "gamma": gamma})

	case "seir_latent_survival":
		sigma := limit(10, 100)
		t := limit(1, 20)
		val := 100.0 * math.Exp(-(float64(sigma)/100.0)*float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("In an SEIR model the incubation rate is sigma = %d percent per day. What percentage of newly exposed individuals are still in the latent class after %d days? Round to two decimal places.", sigma, t)
		ex := fmt.Sprintf("Exponential residence in E gives survival $e^{-\\sigma t}=e^{-(%d/100)(%d)}$, which is %s percent.", sigma, t, ans)
		return emit(kind, kp, q, ans, ex, "percent still latent", "dimensionless", "exponential latent period in the SEIR model", "at t = 0 all exposed individuals remain latent", map[string]int{"sigma": sigma, "t": t})

	case "seir_beta_from_R0":
		R0 := limit(2, 8)
		gamma := limit(10, 100)
		val := float64(R0 * gamma)
		ans := fmt2(val)
		q := fmt.Sprintf("An SEIR pathogen has R0 = %d and mean infectious period corresponding to recovery rate gamma = %d percent per day. What is the transmission coefficient beta = R0 gamma expressed in percent per day? Round to two decimal places.", R0, gamma)
		ex := fmt.Sprintf("Rearranging $R_0=\\beta/\\gamma$ gives $\\beta=%d\\cdot %d$ percent per day = %s percent per day.", R0, gamma, ans)
		return emit(kind, kp, q, ans, ex, "percent per day", "inverse time", "SEIR transmission with exponential infectious period", "for fixed R0 a longer infectious period lowers beta", map[string]int{"R0": R0, "gamma": gamma})

	case "vital_R0":
		gamma := limit(1, 20)
		mu := limit(1, 20)
		beta := limit(gamma+mu+10, 150)
		val := float64(beta) / float64(gamma+mu)
		ans := fmt2(val)
		q := fmt.Sprintf("An SIR model with births and deaths has transmission rate beta = %d percent per day, recovery rate gamma = %d percent per day and per-capita birth-death rate mu = %d percent per day. What is R0 = beta/(gamma + mu)? Round to two decimal places.", beta, gamma, mu)
		ex := fmt.Sprintf("Demographic removal adds to recovery, so $R_0=%d/(%d+%d)=%s$.", beta, gamma, mu, ans)
		return emit(kind, kp, q, ans, ex, "secondary infections per case", "dimensionless", "SIR with equal per-capita birth and death rates keeping population size constant", "demographic turnover lowers R0 at fixed beta", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "vital_endemic_I":
		var beta, gamma, mu int
		var Ival float64
		for tries := 0; tries < 500; tries++ {
			gamma = limit(1, 30)
			mu = limit(1, 20)
			beta = limit(gamma+mu+5, 200)
			R0 := float64(beta) / float64(gamma+mu)
			Ival = (float64(mu) / float64(beta)) * (R0 - 1.0)
			if Ival > 0.01 && Ival < 0.9 {
				break
			}
		}
		if Ival <= 0.01 || Ival >= 0.9 {
			beta, gamma, mu = 120, 10, 10
			Ival = (10.0 / 120.0) * (120.0/20.0 - 1.0)
		}
		pct := 100.0 * Ival
		ans := fmt2(pct)
		q := fmt.Sprintf("An SIR model with births, deaths and recovery has beta = %d percent per day, gamma = %d percent per day and mu = %d percent per day. What percentage of the population is infectious at the endemic equilibrium I* = (mu/beta)(R0 - 1)? Round to two decimal places.", beta, gamma, mu)
		ex := fmt.Sprintf("With $R_0=%d/(%d+%d)=%s$, $I^*=(%d/%d)(R_0-1)=%s$, giving %s percent infectious.", beta, gamma, mu, fmt2(float64(beta)/float64(gamma+mu)), mu, beta, fmt4(Ival), ans)
		return emit(kind, kp, q, ans, ex, "percent infectious", "dimensionless", "endemic equilibrium of SIR with demographic turnover", "R0 at or below one removes the endemic state", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "vital_damping":
		gamma := limit(1, 20)
		mu := limit(1, 20)
		beta := limit(gamma+mu+10, 150)
		R0 := float64(beta) / float64(gamma+mu)
		val := (float64(mu) / 100.0) * R0 / 2.0
		ans := fmt4(val)
		q := fmt.Sprintf("In an SIR model with births and deaths, beta = %d percent per day, gamma = %d percent per day and mu = %d percent per day. The real part of the endemic oscillation eigenvalues is -mu R0/2. What is the damping rate mu R0/2 per day? Give four decimal places.", beta, gamma, mu)
		ex := fmt.Sprintf("Using $R_0=%s$ and $\\mu=%d/100$, the damping rate is $\\mu R_0/2=%s$ per day.", fmt2(R0), mu, ans)
		return emit(kind, kp, q, ans, ex, "per day", "inverse time", "linearized damped oscillations around the endemic equilibrium", "larger demographic turnover damps endemic cycles faster", map[string]int{"beta": beta, "gamma": gamma, "mu": mu})

	case "ngm_spectral":
		k11 := limit(1, 20)
		k12 := limit(1, 20)
		k21 := limit(1, 20)
		val := (float64(k11) + math.Sqrt(float64(k11*k11)+4.0*float64(k12*k21))) / 2.0
		ans := fmt2(val)
		q := fmt.Sprintf("A structured population has next-generation matrix [[%d, %d], [%d, 0]]. What is its spectral radius (dominant eigenvalue)? Round to two decimal places.", k11, k12, k21)
		ex := fmt.Sprintf("Solving $\\lambda^2-%d\\lambda-%d\\cdot %d=0$ gives the positive root $\\lambda=[%d+\\sqrt{%d^2+4\\cdot %d\\cdot %d}]/2=%s$.", k11, k12, k21, k11, k11, k12, k21, ans)
		return emit(kind, kp, q, ans, ex, "offspring per generation", "dimensionless", "next-generation matrix for a two-stage structured population", "spectral radius below one predicts decline", map[string]int{"k11": k11, "k12": k12, "k21": k21})

	case "ngm_next_stage1":
		k11 := limit(1, 20)
		k12 := limit(1, 20)
		I1 := limit(1, 100)
		I2 := limit(1, 100)
		val := float64(k11*I1 + k12*I2)
		ans := fmt2(val)
		q := fmt.Sprintf("A next-generation matrix has first-row entries %d and %d. If the current stage counts are %d and %d, what is the expected number of stage-1 infections in the next generation k11 I1 + k12 I2? Round to two decimal places.", k11, k12, I1, I2)
		ex := fmt.Sprintf("Matrix multiplication gives $%d\\cdot %d + %d\\cdot %d = %s$ stage-1 infections.", k11, I1, k12, I2, ans)
		return emit(kind, kp, q, ans, ex, "stage-1 infections", "count", "linear next-generation mapping of stage infectivity", "zero current infections produce zero future stage-1 infections", map[string]int{"k11": k11, "k12": k12, "I1": I1, "I2": I2})

	case "ngm_two_type_R0":
		k12 := limit(1, 50)
		k21 := limit(1, 50)
		val := math.Sqrt(float64(k12 * k21))
		ans := fmt2(val)
		q := fmt.Sprintf("A two-type host-pathogen system has next-generation matrix [[0, %d], [%d, 0]]. What is the basic reproduction number, the spectral radius of the matrix? Round to two decimal places.", k12, k21)
		ex := fmt.Sprintf("The eigenvalues satisfy $\\lambda^2=%d\\cdot %d$, so the spectral radius is $\\sqrt{%d}=%s$.", k12, k21, k12*k21, ans)
		return emit(kind, kp, q, ans, ex, "secondary infections per generation pair", "dimensionless", "alternating two-type transmission with no same-type offspring", "if either transmission route vanishes the spectral radius is zero", map[string]int{"k12": k12, "k21": k21})

	case "vector_R0":
		var m, a, b, c, mu, r, tau int
		var R0 float64
		for tries := 0; tries < 200; tries++ {
			m = limit(1, 20)
			a = limit(1, 5)
			b = limit(10, 80)
			c = limit(10, 80)
			mu = limit(5, 40)
			r = limit(10, 80)
			tau = limit(1, 14)
			R0 = vectorR0(m, a, b, c, mu, r, tau)
			if R0 > 0.1 && R0 < 500 {
				break
			}
		}
		ans := fmt2(R0)
		q := fmt.Sprintf("A Ross-Macdonald vector-borne pathogen has vector-to-host ratio %d, biting rate %d per day, transmission probabilities %d percent and %d percent, vector mortality %d percent per day, host recovery %d percent per day and extrinsic incubation period %d days. What is R0 = sqrt(m a squared b c exp(-mu tau)/(r mu))? Round to two decimal places.", m, a, b, c, mu, r, tau)
		ex := fmt.Sprintf("Substituting the decimal rates $b=%d/100$, $c=%d/100$, $\\mu=%d/100$, $r=%d/100$ and survival $e^{-\\mu\\tau}$ gives $R_0=%s$.", b, c, mu, r, ans)
		return emit(kind, kp, q, ans, ex, "secondary human infections per human", "dimensionless", "Ross-Macdonald vector transmission with fixed extrinsic incubation period", "higher vector mortality shortens infectious life and lowers R0", map[string]int{"m": m, "a": a, "b": b, "c": c, "mu": mu, "r": r, "tau": tau})

	case "vector_capacity":
		m := limit(1, 20)
		a := limit(1, 5)
		b := limit(10, 80)
		c := limit(10, 80)
		mu := limit(5, 40)
		tau := limit(1, 14)
		val := float64(m*a*a) * (float64(b) / 100.0) * (float64(c) / 100.0) * math.Exp(-(float64(mu)/100.0)*float64(tau)) / (float64(mu) / 100.0)
		ans := fmt4(val)
		q := fmt.Sprintf("A mosquito population has vector-to-host ratio %d, biting rate %d per day, transmission probabilities %d percent and %d percent, mortality %d percent per day and extrinsic incubation period %d days. What is the vectorial capacity m a squared b c exp(-mu tau)/mu in infectious bites per human per day? Give four decimal places.", m, a, b, c, mu, tau)
		ex := fmt.Sprintf("Dividing by host recovery leaves $C=m a^2 b c e^{-\\mu\\tau}/\\mu=%s$ per human per day.", ans)
		return emit(kind, kp, q, ans, ex, "infectious bites per human per day", "inverse time", "Ross-Macdonald vectorial capacity before including host recovery", "increasing mortality reduces both lifespan and incubation survival", map[string]int{"m": m, "a": a, "b": b, "c": c, "mu": mu, "tau": tau})

	case "vector_critical_m":
		a := limit(1, 5)
		b := limit(10, 80)
		c := limit(10, 80)
		mu := limit(5, 40)
		r := limit(10, 80)
		tau := limit(1, 14)
		val := float64(r*mu) / (float64(a*a*b*c) * math.Exp(-(float64(mu)/100.0)*float64(tau)))
		ans := fmt2(val)
		q := fmt.Sprintf("A vector-borne pathogen has biting rate %d per day, transmission probabilities %d percent and %d percent, vector mortality %d percent per day, host recovery %d percent per day and extrinsic incubation %d days. What vector-to-host ratio m is needed for R0 = 1, namely r mu/[a squared b c exp(-mu tau)]? Round to two decimal places.", a, b, c, mu, r, tau)
		ex := fmt.Sprintf("Setting $R_0^2=m a^2 b c e^{-\\mu\\tau}/(r\\mu)=1$ gives $m_c=%s$.", ans)
		return emit(kind, kp, q, ans, ex, "vectors per host", "ratio", "threshold vector density for sustained Ross-Macdonald transmission", "faster recovery or higher mortality raises the vector density required for persistence", map[string]int{"a": a, "b": b, "c": c, "mu": mu, "r": r, "tau": tau})

	case "branching_extinct":
		R0pct := limit(105, 600)
		R0 := float64(R0pct) / 100.0
		val := 100.0 / R0
		ans := fmt2(val)
		q := fmt.Sprintf("An outbreak branching process has geometric offspring distribution with mean R0 = %d percent. What percentage extinction probability is predicted by q = 1/R0? Round to two decimal places.", R0pct)
		ex := fmt.Sprintf("The geometric PGF $G(s)=1/(1+R_0-R_0 s)$ has smallest fixed point $q=1/R_0=100/%d$, which is %s percent.", R0pct, ans)
		return emit(kind, kp, q, ans, ex, "percent extinction", "dimensionless", "Galton-Watson branching process with geometric offspring and supercritical R0", "R0 approaching one sends extinction probability to 100 percent", map[string]int{"R0": R0pct})

	case "branching_no_offspring":
		R0pct := limit(50, 500)
		val := 10000.0 / float64(100+R0pct)
		ans := fmt2(val)
		q := fmt.Sprintf("A branching-process outbreak has geometric offspring distribution with mean R0 = %d percent. What is the percentage probability that a single case produces no secondary cases, 1/(1+R0)? Round to two decimal places.", R0pct)
		ex := fmt.Sprintf("For a geometric distribution with mean $R_0=%d/100$, $P(0)=1/(1+R_0)=100/(100+%d)=%s$ percent.", R0pct, R0pct, ans)
		return emit(kind, kp, q, ans, ex, "percent probability", "dimensionless", "geometric offspring distribution parameterized by its mean", "larger R0 lowers the probability of immediate extinction", map[string]int{"R0": R0pct})

	case "branching_exactly_k":
		R0pct := limit(50, 300)
		k := limit(0, 5)
		R0 := float64(R0pct) / 100.0
		p0 := 1.0 / (1.0 + R0)
		val := 100.0 * p0 * math.Pow(R0*p0, float64(k))
		ans := fmt2(val)
		q := fmt.Sprintf("A branching process has geometric offspring distribution with mean R0 = %d percent. What percentage probability does it assign to exactly %d offspring, (1/(1+R0))(R0/(1+R0)) to the k? Round to two decimal places.", R0pct, k)
		ex := fmt.Sprintf("With $p=1/(1+R_0)=%s$, $P(k)=(1-p)p^k=%s\\cdot %s^{%d}$, which is %s percent.", fmt4(p0), fmt4(p0), fmt4(R0*p0), k, ans)
		return emit(kind, kp, q, ans, ex, "percent probability", "dimensionless", "geometric offspring distribution in a branching process", "summing all k gives 100 percent", map[string]int{"R0": R0pct, "k": k})
	}
	return emit(kind, kp, "Unhandled epidemiology family.", "0", "No model is attached to this family.", "none", "none", "unknown", "unknown", nil)
}

func vectorR0(m, a, b, c, mu, r, tau int) float64 {
	num := float64(m*a*a) * (float64(b) / 100.0) * (float64(c) / 100.0) * math.Exp(-(float64(mu)/100.0)*float64(tau))
	den := (float64(r) / 100.0) * (float64(mu) / 100.0)
	return math.Sqrt(num / den)
}
