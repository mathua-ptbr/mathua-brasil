package mathbiology

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func genSpatialEvolution(kind string, kp int) generator.Problem {
	switch kind {
	case "fisher_speed":
		D := limit(1, 50)
		r := limit(5, 100)
		val := 2.0 * math.Sqrt(float64(D)*(float64(r)/100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("A Fisher-KPP population diffuses with coefficient D = %d mm squared per day and grows logistically at intrinsic rate %d percent per day. What is the minimal traveling-wave speed 2 sqrt(D r) in mm/day? Round to two decimal places.", D, r)
		ex := fmt.Sprintf("With $r=%d/100$ per day, $c^*=2\\sqrt{Dr}=2\\sqrt{%d\\cdot %d/100}=%s$ mm/day.", r, D, r, ans)
		return emit(kind, kp, q, ans, ex, "mm/day", "velocity", "Fisher-KPP reaction-diffusion with logistic growth and small-density linear spreading", "faster diffusion or faster growth raises the minimal wave speed", map[string]int{"D": D, "r": r})

	case "fisher_front_pos":
		D := limit(1, 50)
		r := limit(5, 100)
		t := limit(1, 30)
		c := 2.0 * math.Sqrt(float64(D)*(float64(r)/100.0))
		val := c * float64(t)
		ans := fmt2(val)
		q := fmt.Sprintf("A Fisher-KPP invasion has diffusion coefficient %d mm squared per day, intrinsic growth rate %d percent per day and has traveled for %d days at the minimal wave speed. How far has the wave front advanced in mm? Round to two decimal places.", D, r, t)
		ex := fmt.Sprintf("The minimal speed is $2\\sqrt{%d\\cdot %d/100}=%s$ mm/day, so after %d days the front is at $x=ct=%s$ mm.", D, r, fmt4(c), t, ans)
		return emit(kind, kp, q, ans, ex, "mm", "length", "asymptotic traveling front at the KPP minimal speed", "long time front position grows linearly in time", map[string]int{"D": D, "r": r, "t": t})

	case "fisher_length":
		D := limit(1, 50)
		r := limit(5, 100)
		val := math.Sqrt(float64(D) / (float64(r) / 100.0))
		ans := fmt2(val)
		q := fmt.Sprintf("In a Fisher-KPP model the diffusion coefficient is %d mm squared per day and the growth rate is %d percent per day. What is the characteristic reaction-diffusion length sqrt(D/r) in mm, which sets the wave-front width? Round to two decimal places.", D, r)
		ex := fmt.Sprintf("The length scale is $\\sqrt{D/r}=\\sqrt{%d/(%d/100)}=%s$ mm.", D, r, ans)
		return emit(kind, kp, q, ans, ex, "mm", "length", "balance of diffusion and logistic reaction near the leading edge", "strong diffusion or slow growth widens the front", map[string]int{"D": D, "r": r})

	case "chemo_flux":
		chi := limit(1, 20)
		rho := limit(1, 100)
		grad := limit(1, 100)
		val := float64(chi * rho * grad)
		ans := fmt2(val)
		q := fmt.Sprintf("In Keller-Segel chemotaxis a cell density rho = %d responds to a chemical gradient of magnitude %d with chemotactic sensitivity chi = %d. What is the magnitude of the chemotactic flux chi rho |grad c|? Round to two decimal places.", rho, grad, chi)
		ex := fmt.Sprintf("The directed flux is $J=\\chi\\rho|\\nabla c|=%d\\cdot %d\\cdot %d=%s$.", chi, rho, grad, ans)
		return emit(kind, kp, q, ans, ex, "cells per area per time", "flux", "Keller-Segel chemotaxis with constant sensitivity and prescribed gradient", "without a chemical gradient the directed flux is zero", map[string]int{"chi": chi, "rho": rho, "grad": grad})

	case "chemo_critical_mass":
		D := limit(1, 50)
		chi := limit(1, 50)
		val := 8.0 * math.Pi * float64(D) / float64(chi)
		ans := fmt2(val)
		q := fmt.Sprintf("In the two-dimensional Keller-Segel model the diffusion coefficient is %d and the chemotactic sensitivity is %d. What is the critical mass M critical = 8 pi D/chi separating dispersion from finite-time blowup? Round to two decimal places.", D, chi)
		ex := fmt.Sprintf("Substituting gives $M_c=8\\pi\\cdot %d/%d=%s$. Above this mass the attractive flux overwhelms diffusion.", D, chi, ans)
		return emit(kind, kp, q, ans, ex, "cell mass", "count", "parabolic-elliptic Keller-Segel model in two spatial dimensions", "stronger chemotaxis lowers the critical mass while diffusion raises it", map[string]int{"D": D, "chi": chi})

	case "chemo_peclet":
		chi := limit(1, 20)
		rho := limit(1, 100)
		L := limit(1, 100)
		D := limit(1, 50)
		val := float64(chi*rho*L) / float64(D)
		ans := fmt2(val)
		q := fmt.Sprintf("Aggregating cells have chemotactic sensitivity %d, density %d, length scale %d and diffusion coefficient %d. What is the chemotactic Peclet number chi rho L/D? Round to two decimal places.", chi, rho, L, D)
		ex := fmt.Sprintf("The dimensionless ratio is $Pe=%d\\cdot %d\\cdot %d/%d=%s$; values much larger than one mean directed chemotaxis dominates diffusion.", chi, rho, L, D, ans)
		return emit(kind, kp, q, ans, ex, "dimensionless", "dimensionless", "ratio of chemotactic drift to diffusive transport over length L", "zero chemotaxis gives zero Peclet number", map[string]int{"chi": chi, "rho": rho, "L": L, "D": D})

	case "turing_margin":
		a := limit(1, 4)
		d := limit(a+1, a+5)
		b := limit(2, 12)
		c := limit(2, 12)
		for b*c <= a*d {
			b = limit(2, 12)
			c = limit(2, 12)
		}
		Du := limit(1, 10)
		Dv := limit(10, 100)
		det := float64(b*c - a*d)
		val := float64(a*Dv) - float64(d*Du) - 2.0*math.Sqrt(float64(Du*Dv)*det)
		ans := fmt2(val)
		q := fmt.Sprintf("A two-species reaction-diffusion system has Jacobian [[%d, -%d], [%d, -%d]], activator diffusivity %d and inhibitor diffusivity %d. What is the Turing instability margin a Dv - d Du - 2 sqrt(Du Dv det J)? Round to two decimal places.", a, b, c, d, Du, Dv)
		ex := fmt.Sprintf("Here $\\det J=bc-ad=%d$, so the margin is $%d\\cdot %d-%d\\cdot %d-2\\sqrt{%d\\cdot %d\\cdot %d}=%s$. A positive value means diffusion destabilizes the homogeneous state.", b*c-a*d, a, Dv, d, Du, Du, Dv, b*c-a*d, ans)
		return emit(kind, kp, q, ans, ex, "inverse time times diffusivity", "rate times diffusivity", "two-species Turing system with stable reaction Jacobian and unequal diffusivities", "equal diffusivities give a nonpositive margin", map[string]int{"a": a, "d": d, "b": b, "c": c, "Du": Du, "Dv": Dv})

	case "turing_det_mode":
		a := limit(1, 4)
		d := limit(a+1, a+5)
		b := limit(2, 12)
		c := limit(2, 12)
		for b*c <= a*d {
			b = limit(2, 12)
			c = limit(2, 12)
		}
		Du := limit(1, 10)
		Dv := limit(10, 100)
		k := limit(1, 5)
		k2 := float64(k * k)
		val := (float64(a)-float64(Du)*k2)*(-float64(d)-float64(Dv)*k2) + float64(b*c)
		ans := fmt2(val)
		q := fmt.Sprintf("For a Turing system with Jacobian [[%d, -%d], [%d, -%d]], diffusivities %d and %d and wavenumber k = %d, what is the determinant of J - k squared D at mode k, namely (a - Du k squared)(-d - Dv k squared) + bc? Round to two decimal places.", a, b, c, d, Du, Dv, k)
		ex := fmt.Sprintf("With $k^2=%d$, $\\det(J-k^2D)=(%d-%d\\cdot %d)(-%d-%d\\cdot %d)+%d\\cdot %d=%s$. Negative determinant flags a growing spatial mode.", k*k, a, Du, k*k, d, Dv, k*k, b, c, ans)
		return emit(kind, kp, q, ans, ex, "inverse time squared", "inverse time squared", "dispersion relation of a two-species reaction-diffusion linearization", "determinant negative at some k signals Turing instability", map[string]int{"a": a, "d": d, "b": b, "c": c, "Du": Du, "Dv": Dv, "k": k})

	case "turing_critical_ratio":
		a := limit(1, 4)
		d := limit(a+1, a+6)
		b := limit(2, 14)
		c := limit(2, 14)
		for b*c <= a*d {
			b = limit(2, 14)
			c = limit(2, 14)
		}
		det := float64(b*c - a*d)
		s := (math.Sqrt(det) + math.Sqrt(det+float64(a*d))) / float64(a)
		val := s * s
		ans := fmt2(val)
		q := fmt.Sprintf("A Turing system has reaction Jacobian [[%d, -%d], [%d, -%d]]. What is the critical diffusivity ratio r critical = Dv/Du above which diffusion can destabilize the homogeneous steady state? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("Setting $a r-d=2\\sqrt{r\\det J}$ with $\\det J=%d$ and solving for $s=\\sqrt{r}$ gives $s=(\\sqrt{%d}+\\sqrt{%d+%d})/%d$, so $r_c=s^2=%s$.", b*c-a*d, b*c-a*d, b*c-a*d, a*d, a, ans)
		return emit(kind, kp, q, ans, ex, "diffusivity ratio", "dimensionless", "onset of Turing instability when inhibitor diffuses faster than activator", "r below this threshold leaves the homogeneous state stable", map[string]int{"a": a, "d": d, "b": b, "c": c})

	case "hw_heterozygote":
		p := limit(10, 990)
		pf := float64(p) / 1000.0
		val := 100.0 * 2.0 * pf * (1.0 - pf)
		ans := fmt2(val)
		q := fmt.Sprintf("A diploid locus is at Hardy-Weinberg equilibrium with allele frequency p = %d per thousand. What percentage of individuals is heterozygous 2pq? Round to two decimal places.", p)
		ex := fmt.Sprintf("With $p=%d/1000$, $2p(1-p)=2\\cdot %s\\cdot %s$, which is %s percent of the population.", p, fmt4(pf), fmt4(1-pf), ans)
		return emit(kind, kp, q, ans, ex, "percent heterozygous", "dimensionless", "Hardy-Weinberg equilibrium in a large random-mating diploid population", "maximum heterozygosity occurs at p = 0.5", map[string]int{"p": p})

	case "hw_allele_from_counts":
		nAA := limit(1, 100)
		nAa := limit(1, 100)
		nBB := limit(1, 100)
		total := nAA + nAa + nBB
		val := 100.0 * float64(2*nAA+nAa) / float64(2*total)
		ans := fmt2(val)
		q := fmt.Sprintf("A sample contains %d AA, %d Aa and %d aa individuals. What is the allele frequency p of A in percent? Round to two decimal places.", nAA, nAa, nBB)
		ex := fmt.Sprintf("There are $2\\cdot %d+%d=%d$ A alleles among $2\\cdot %d=%d$ total alleles, so $p=100\\cdot %d/%d=%s$ percent.", nAA, nAa, 2*nAA+nAa, total, 2*total, 2*nAA+nAa, 2*total, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "codominant genotype counts in a diploid sample", "only one homozygote and no heterozygotes gives p = 0 or 100 percent", map[string]int{"nAA": nAA, "nAa": nAa, "nBB": nBB})

	case "hw_expected_AA":
		p := limit(10, 990)
		N := limit(20, 2000)
		pf := float64(p) / 1000.0
		val := float64(N) * pf * pf
		ans := fmt2(val)
		q := fmt.Sprintf("A population of %d diploid individuals has allele frequency p = %d per thousand at Hardy-Weinberg equilibrium. What is the expected number of AA homozygotes N times p squared? Round to two decimal places.", N, p)
		ex := fmt.Sprintf("The expected AA frequency is $p^2=(%d/1000)^2=%s$, so the expected count is $%d\\cdot %s=%s$.", p, fmt4(pf*pf), N, fmt4(pf*pf), ans)
		return emit(kind, kp, q, ans, ex, "individuals", "count", "Hardy-Weinberg genotype proportions in a finite sample expectation", "larger allele frequency raises homozygote count quadratically", map[string]int{"p": p, "N": N})

	case "sel_haploid":
		p := limit(10, 990)
		w1 := limit(5, 30)
		w2 := limit(5, 30)
		for w1 == w2 {
			w2 = limit(5, 30)
		}
		pf := float64(p) / 1000.0
		f1 := float64(w1) / 10.0
		f2 := float64(w2) / 10.0
		val := 100.0 * pf * f1 / (pf*f1 + (1.0-pf)*f2)
		ans := fmt2(val)
		q := fmt.Sprintf("A haploid population has allele frequency p = %d per thousand and fitnesses w1 = %d tenths and w2 = %d tenths for the two alleles. What is p' after one generation of viability selection in percent? Round to two decimal places.", p, w1, w2)
		ex := fmt.Sprintf("After selection $p'=p w_1/[p w_1+(1-p)w_2]$, so the new frequency is %s percent.", ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "haploid viability selection with constant fitnesses and no mutation or drift", "equal fitnesses leave the allele frequency unchanged", map[string]int{"p": p, "w1": w1, "w2": w2})

	case "sel_overdominance_eq":
		s := limit(1, 50)
		t := limit(1, 50)
		val := 100.0 * float64(t) / float64(s+t)
		ans := fmt2(val)
		q := fmt.Sprintf("A diploid locus under overdominance has homozygote selection coefficients s = %d percent against AA and t = %d percent against aa, with heterozygote fitness one. What is the equilibrium allele frequency p* = t/(s+t) in percent? Round to two decimal places.", s, t)
		ex := fmt.Sprintf("Balancing selection equates $s p^*=t(1-p^*)$, giving $p^*=t/(s+t)=%d/(%d+%d)$, which is %s percent.", t, s, t, ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "diploid selection with heterozygote advantage and constant fitnesses", "equal selection coefficients place the equilibrium at p = 0.5", map[string]int{"s": s, "t": t})

	case "sel_mean_fitness":
		p := limit(10, 990)
		s := limit(1, 50)
		t := limit(1, 50)
		pf := float64(p) / 1000.0
		sf := float64(s) / 100.0
		tf := float64(t) / 100.0
		val := pf*pf*(1.0-sf) + 2.0*pf*(1.0-pf) + (1.0-pf)*(1.0-pf)*(1.0-tf)
		ans := fmt4(val)
		q := fmt.Sprintf("With allele frequency p = %d per thousand, selection coefficient s = %d percent against AA and t = %d percent against aa with heterozygote fitness one, what is the mean fitness p squared(1-s) + 2pq + q squared(1-t)? Give four decimal places.", p, s, t)
		ex := fmt.Sprintf("Substituting $p=%s$, $q=%s$, $s=%s$ and $t=%s$ gives mean fitness %s.", fmt4(pf), fmt4(1-pf), fmt4(sf), fmt4(tf), ans)
		return emit(kind, kp, q, ans, ex, "relative fitness", "dimensionless", "diploid viability selection with constant selection coefficients", "mean fitness lies between the smallest and largest genotype fitnesses", map[string]int{"p": p, "s": s, "t": t})

	case "mutsel_haploid_q":
		muE5 := limit(1, 50)
		s := limit(1, 80)
		val := 100.0 * float64(muE5) / float64(s)
		ans := fmt2(val)
		q := fmt.Sprintf("A haploid locus experiences deleterious mutation at rate %d times $10^{-5}$ and selection coefficient %d percent. What is the mutation-selection equilibrium frequency q* = mu/s expressed in units of $10^{-5}$? Round to two decimal places.", muE5, s)
		ex := fmt.Sprintf("With $\\mu=%d\\times 10^{-5}$ and $s=%d/100$, $q^*=\\mu/s=%s\\times 10^{-5}$.", muE5, s, ans)
		return emit(kind, kp, q, ans, ex, "units of $10^{-5}$", "dimensionless", "haploid mutation-selection balance with weak deleterious mutation", "stronger selection lowers the equilibrium mutant frequency", map[string]int{"muE5": muE5, "s": s})

	case "mutsel_error_threshold":
		sigma := limit(2, 20)
		L := limit(10, 1000)
		val := 1000.0 * math.Log(float64(sigma)) / float64(L)
		ans := fmt2(val)
		q := fmt.Sprintf("A quasispecies has superiority parameter sigma = %d over the mutant cloud and genome length L = %d sites. What is the Eigen error threshold ln(sigma)/L expressed in units of $10^{-3}$ per site? Round to two decimal places.", sigma, L)
		ex := fmt.Sprintf("Per-site mutation rate above $u_c=\\ln(%d)/%d$ per site destroys the master sequence; multiplied by 1000 this is %s in units of $10^{-3}$.", sigma, L, ans)
		return emit(kind, kp, q, ans, ex, "units of $10^{-3}$ per site", "mutation rate per site", "quasispecies error threshold with multiplicative fitness and uniform per-site mutation", "longer genomes tolerate a smaller per-site error rate", map[string]int{"sigma": sigma, "L": L})

	case "mutsel_partial_dom":
		muE5 := limit(1, 30)
		s := limit(1, 50)
		h := limit(10, 100)
		val := 10000.0 * float64(muE5) / (float64(h) * float64(s))
		ans := fmt2(val)
		q := fmt.Sprintf("A diploid deleterious allele mutates at rate %d times $10^{-5}$, has selection coefficient %d percent and dominance coefficient %d percent. In mutation-selection balance q* = mu/(h s), what is q* expressed in units of $10^{-5}$? Round to two decimal places.", muE5, s, h)
		ex := fmt.Sprintf("Using $\\mu=%d\\times 10^{-5}$, $s=%d/100$ and $h=%d/100$, $q^*=%s\\times 10^{-5}$.", muE5, s, h, ans)
		return emit(kind, kp, q, ans, ex, "units of $10^{-5}$", "dimensionless", "diploid mutation-selection balance with partial dominance of a deleterious allele", "complete dominance doubles the equilibrium frequency relative to a recessive allele", map[string]int{"muE5": muE5, "s": s, "h": h})

	case "wf_fixation":
		N := limit(10, 100)
		i := limit(1, 2*N-1)
		val := 100.0 * float64(i) / float64(2*N)
		ans := fmt2(val)
		q := fmt.Sprintf("A neutral allele is present in %d of the %d gene copies in a diploid Wright-Fisher population of size %d. What is its probability of eventual fixation in percent? Round to two decimal places.", i, 2*N, N)
		ex := fmt.Sprintf("Neutral fixation probability equals the initial frequency $p=i/(2N)=%d/%d$, which is %s percent.", i, 2*N, ans)
		return emit(kind, kp, q, ans, ex, "percent probability", "dimensionless", "neutral Wright-Fisher drift without selection or mutation", "an allele at frequency one fixes with probability 100 percent", map[string]int{"N": N, "i": i})

	case "wf_heterozygosity":
		H0 := limit(20, 100)
		N := limit(20, 100)
		t := limit(1, 50)
		val := float64(H0) * math.Pow(1.0-1.0/(2.0*float64(N)), float64(t))
		ans := fmt2(val)
		q := fmt.Sprintf("A Wright-Fisher population of diploid size %d has initial heterozygosity %d percent. Ignoring mutation, what percentage heterozygosity remains after %d generations, H0(1 - 1/(2N)) to the t? Round to two decimal places.", N, H0, t)
		ex := fmt.Sprintf("Each generation loses fraction $1/(2N)=1/%d$ of heterozygosity, so $H_t=%d(1-1/%d)^{%d}=%s$ percent.", 2*N, H0, 2*N, t, ans)
		return emit(kind, kp, q, ans, ex, "percent heterozygosity", "dimensionless", "neutral Wright-Fisher drift with no mutation and constant population size", "heterozygosity decays toward zero at rate 1/(2N)", map[string]int{"H0": H0, "N": N, "t": t})

	case "wf_variance":
		p := limit(10, 990)
		N := limit(10, 100)
		pf := float64(p) / 1000.0
		val := 10000.0 * pf * (1.0 - pf) / (2.0 * float64(N))
		ans := fmt2(val)
		q := fmt.Sprintf("In a Wright-Fisher population of diploid size %d an allele has frequency p = %d per thousand. What is the one-generation sampling variance p(1-p)/(2N) expressed in units of $10^{-4}$? Round to two decimal places.", N, p)
		ex := fmt.Sprintf("With $p=%s$ and $2N=%d$, $\\mathrm{Var}(p')=p(1-p)/(2N)=%s\\times 10^{-4}$.", fmt4(pf), 2*N, ans)
		return emit(kind, kp, q, ans, ex, "units of $10^{-4}$", "dimensionless", "binomial sampling of alleles in the Wright-Fisher model", "larger population size reduces drift variance", map[string]int{"p": p, "N": N})

	case "coal_first":
		N := limit(10, 5000)
		n := limit(2, 20)
		val := 4.0 * float64(N) / float64(n*(n-1))
		ans := fmt2(val)
		q := fmt.Sprintf("In a Kingman coalescent for %d lineages in a diploid population of size %d, where each pair coalesces at rate 1/(2N) per generation, what is the expected time to the first coalescence 4N/[n(n-1)] in generations? Round to two decimal places.", n, N)
		ex := fmt.Sprintf("There are $\\binom{n}{2}=%d$ pairs, so the total rate is %d/(2N) per generation and the mean waiting time is $4N/[n(n-1)]=%s$ generations.", n*(n-1)/2, n*(n-1)/2, ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "Kingman coalescent with pair coalescence rate 1/(2N) per generation", "more lineages shorten the first coalescence wait", map[string]int{"N": N, "n": n})

	case "coal_tmrca":
		N := limit(10, 5000)
		n := limit(2, 20)
		val := 4.0 * float64(N) * float64(n-1) / float64(n)
		ans := fmt2(val)
		q := fmt.Sprintf("For a sample of %d lineages from a diploid population of size %d under the Kingman coalescent, what is the expected time to the most recent common ancestor 4N(1 - 1/n) in generations? Round to two decimal places.", n, N)
		ex := fmt.Sprintf("Summing the waiting times from k = 2 to k = n gives $4N(1-1/n)=4\\cdot %d\\cdot %d/%d=%s$ generations.", N, n-1, n, ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "Kingman coalescent TMRCA for a sample of n lineages", "larger samples settle near 4N generations", map[string]int{"N": N, "n": n})

	case "coal_branch_length":
		N := limit(10, 5000)
		n := limit(2, 20)
		h := 0.0
		for k := 1; k <= n-1; k++ {
			h += 1.0 / float64(k)
		}
		val := 4.0 * float64(N) * h
		ans := fmt2(val)
		q := fmt.Sprintf("In the Kingman coalescent with diploid population size %d, what is the expected total branch length 4N H sub n-1 in generations for a sample of %d lineages, where H is the harmonic number? Round to two decimal places.", N, n)
		ex := fmt.Sprintf("Summing $4N/(k-1)$ over k = 2 through %d gives $4N H_{%d}=4\\cdot %d\\cdot %s=%s$ generations.", n, n-1, N, fmt4(h), ans)
		return emit(kind, kp, q, ans, ex, "generations", "time", "total branch length of a Kingman coalescent tree", "total branch length governs expected neutral pairwise diversity", map[string]int{"N": N, "n": n})

	case "repl_payoff_diff":
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		d := limit(1, 20)
		x := limit(10, 90)
		xf := float64(x) / 100.0
		val := float64(a-b-c+d)*xf + float64(b-d)
		ans := fmt2(val)
		q := fmt.Sprintf("A symmetric two-strategy game has payoff matrix [[%d, %d], [%d, %d]] and strategy-1 frequency %d percent. What is the payoff difference f1 - f2 = (a-b-c+d)x + (b-d)? Round to two decimal places.", a, b, c, d, x)
		ex := fmt.Sprintf("Substituting $x=%d/100$ gives $f_1-f_2=(%d-%d-%d+%d)(%d/100)+(%d-%d)=%s$.", x, a, b, c, d, x, b, d, ans)
		return emit(kind, kp, q, ans, ex, "payoff difference", "payoff", "symmetric two-strategy matrix game in a well-mixed population", "payoff difference zero marks an interior equilibrium", map[string]int{"a": a, "b": b, "c": c, "d": d, "x": x})

	case "repl_equilibrium":
		a := limit(8, 20)
		c := limit(1, 7)
		d := limit(8, 20)
		b := limit(1, 7)
		denom := a - b - c + d
		val := 100.0 * float64(d-b) / float64(denom)
		ans := fmt2(val)
		q := fmt.Sprintf("A two-strategy replicator system has payoff matrix [[%d, %d], [%d, %d]]. What is the interior equilibrium frequency of strategy 1, x* = (d-b)/(a-b-c+d), in percent? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("The replicator equation changes sign when $f_1=f_2$, giving $x^*=(%d-%d)/(%d-%d-%d+%d)=%s$, which is %s percent.", d, b, a, b, c, d, fmt4(float64(d-b)/float64(denom)), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "interior mixed equilibrium of a two-strategy symmetric game", "if payoffs make the equilibrium leave (0,1) one strategy dominates", map[string]int{"a": a, "b": b, "c": c, "d": d})

	case "repl_growth":
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		d := limit(1, 20)
		x := limit(10, 90)
		xf := float64(x) / 100.0
		diff := float64(a-b-c+d)*xf + float64(b-d)
		val := xf * (1.0 - xf) * diff
		ans := fmt2(val)
		q := fmt.Sprintf("For the replicator equation dx/dt = x(1-x)(f1-f2) with payoff matrix [[%d, %d], [%d, %d]] and current frequency x = %d percent, what is dx/dt? Round to two decimal places.", a, b, c, d, x)
		ex := fmt.Sprintf("The payoff difference is $%s$, so $dx/dt=(%s)(1-%s)(%s)=%s$.", fmt4(diff), fmt4(xf), fmt4(xf), fmt4(diff), ans)
		return emit(kind, kp, q, ans, ex, "per unit time", "inverse time", "replicator dynamics for a symmetric two-strategy game", "growth vanishes at pure strategies and at interior equilibria", map[string]int{"a": a, "b": b, "c": c, "d": d, "x": x})

	case "ess_hawk_dove":
		V := limit(5, 50)
		C := limit(V+1, 150)
		val := 100.0 * float64(V) / float64(C)
		ans := fmt2(val)
		q := fmt.Sprintf("In the hawk-dove game the resource value is V = %d and the injury cost is C = %d. What is the mixed evolutionarily stable frequency of hawks, V/C, in percent? Round to two decimal places.", V, C)
		ex := fmt.Sprintf("The unique mixed ESS has hawk frequency $V/C=%d/%d$, which is %s percent. The payoff difference between hawks and doves vanishes there.", V, C, ans)
		return emit(kind, kp, q, ans, ex, "percent hawks", "dimensionless", "symmetric hawk-dove contest with resource value V and injury cost C > V", "higher injury cost lowers the ESS hawk frequency", map[string]int{"V": V, "C": C})

	case "ess_invasion":
		a := limit(1, 50)
		c := limit(1, 50)
		for a == c {
			c = limit(1, 50)
		}
		val := float64(c - a)
		ans := fmt2(val)
		q := fmt.Sprintf("In a symmetric two-strategy game the resident strategy earns %d against itself while a rare mutant earns %d against the resident. What is the mutant invasion fitness c - a? Round to two decimal places.", a, c)
		ex := fmt.Sprintf("A rare mutant's growth advantage is $c-a=%d-%d=%s$. Positive values mean the resident is not evolutionarily stable against this mutant.", c, a, ans)
		return emit(kind, kp, q, ans, ex, "payoff difference", "payoff", "rare-mutant invasion test for a pure strategy resident", "zero invasion fitness requires a second-order stability check", map[string]int{"a": a, "c": c})

	case "ess_mixed_general":
		a := limit(1, 5)
		d := limit(1, 5)
		b := limit(10, 30)
		c := limit(10, 30)
		denom := a - b - c + d
		val := 100.0 * float64(d-b) / float64(denom)
		ans := fmt2(val)
		q := fmt.Sprintf("A symmetric anti-coordination game has payoff matrix [[%d, %d], [%d, %d]]. What is its mixed evolutionarily stable frequency x* = (d-b)/(a-b-c+d) in percent? Round to two decimal places.", a, b, c, d)
		ex := fmt.Sprintf("With $a-b-c+d=%d$ negative, the interior equilibrium $x^*=(%d-%d)/(%d)=%s$ is stable, which is %s percent.", denom, d, b, denom, fmt4(float64(d-b)/float64(denom)), ans)
		return emit(kind, kp, q, ans, ex, "percent", "dimensionless", "mixed ESS of a symmetric anti-coordination game with a-b-c+d < 0", "negative slope at the interior equilibrium makes the polymorphism stable", map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
	return emit(kind, kp, "Unhandled spatial or evolutionary family.", "0", "No model is attached to this family.", "none", "none", "unknown", "unknown", nil)
}
