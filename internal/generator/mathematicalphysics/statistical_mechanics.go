package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func statisticalMechanicsConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.sm.lattice_gibbs", label: "Lattice spin models and finite-volume Gibbs measures", gen: genLatticeGibbs},
		{id: "mathphys.sm.dlr_equations", label: "Infinite-volume Gibbs states and DLR equations", gen: genDLR},
		{id: "mathphys.sm.thermodynamic_limit", label: "Existence of the thermodynamic limit for free energy", gen: genThermodynamicLimit},
		{id: "mathphys.sm.transfer_matrix", label: "Transfer-matrix solution of the one-dimensional Ising model", gen: genTransferMatrix},
		{id: "mathphys.sm.peierls_argument", label: "Peierls contour argument for 2D Ising phase transition", gen: genPeierlsArgument},
		{id: "mathphys.sm.high_temp_cluster", label: "High-temperature and cluster expansions", gen: genHighTempCluster},
		{id: "mathphys.sm.griffiths_fkg", label: "Correlation inequalities: Griffiths and FKG", gen: genGriffithsFKG},
		{id: "mathphys.sm.lee_yang", label: "Lee-Yang circle theorem and analyticity of free energy", gen: genLeeYang},
		{id: "mathphys.sm.block_spin_rg", label: "Real-space renormalization group and coarse graining", gen: genBlockSpinRG},
		{id: "mathphys.sm.rg_universality", label: "RG fixed points, scaling dimensions and universality", gen: genRGUniversality},
	}
}

func genLatticeGibbs(kp int) generator.Problem {
	switch kp {
	case 1:
		Lx := limit(2, 20)
		Ly := limit(2, 20)
		ans := Lx*(Ly-1) + Ly*(Lx-1)
		return mkProblem("lattice_gibbs_bonds", kp,
			fmt.Sprintf(`An open rectangular lattice has $L_x = %d$ sites horizontally and $L_y = %d$ sites vertically with nearest-neighbor bonds only. Compute the number of interior nearest-neighbor bonds without double-counting.`, Lx, Ly),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Horizontal bonds number $L_x(L_y-1) = %d \cdot %d = %d$ and vertical bonds number $L_y(L_x-1) = %d \cdot %d = %d$. Their sum is $%d$.`, Lx, Ly-1, Lx*(Ly-1), Ly, Lx-1, Ly*(Lx-1), ans),
			physMeta{
				unit: "dimensionless", dimension: "bond count",
				signConvention: "each nearest-neighbor pair counted once",
				coordinates:    "open Lx by Ly square lattice",
				modelValidity:  "finite planar hypercubic lattice with open boundary conditions",
				limitingCase:   "a 2 by 2 plaquette has four bonds and a 1 by Ly chain has Ly-1 bonds",
			},
			pfacts("Lx", Lx, "Ly", Ly))
	case 2:
		beta := limit(1, 4)
		Delta := limit(1, 5)
		g := limit(1, 5)
		p0 := 1.0 / (1.0 + float64(g)*math.Exp(-float64(beta*Delta)))
		return mkProblem("lattice_gibbs_boltzmann_prob", kp,
			fmt.Sprintf(`A finite two-level spin system has ground-state energy $0$ with degeneracy $1$ and excited-state energy $\Delta = %d$ with degeneracy $g = %d$. At inverse temperature $\beta = %d$, compute the ground-state Boltzmann probability. Round to 4 decimal places.`, Delta, g, beta),
			fmtFloat4(p0),
			fmt.Sprintf(`The partition function is $Z = 1 + %d e^{-%d \cdot %d}$, so $p_0 = 1/(1 + %d e^{-%d}) = %s$. Finite-volume partition sums are finite and analytic in $\beta$.`, g, beta, Delta, g, beta*Delta, fmtFloat4(p0)),
			physMeta{
				unit: "dimensionless", dimension: "probability",
				signConvention: "Boltzmann weights exp(-beta E) with beta > 0",
				coordinates:    "finite-dimensional spin configuration space",
				modelValidity:  "finite-volume Gibbs distribution with two energy levels",
				limitingCase:   "p0 tends to 1 as beta -> infinity and to 1/(1+g) as beta -> 0",
			},
			pfacts("beta", beta, "Delta", Delta, "g", g))
	default:
		a := limit(1, 8)
		b := limit(1, 8)
		c := limit(1, 8)
		d := limit(1, 8)
		for a*d == b*c {
			d = limit(1, 8)
			if d == c {
				d++
			}
		}
		p := float64(a) / float64(a+b)
		q := float64(c) / float64(c+d)
		ans := p*math.Log(p/q) + (1-p)*math.Log((1-p)/(1-q))
		if ans < 0 {
			ans = 0
		}
		return mkProblem("lattice_gibbs_kl_excess", kp,
			fmt.Sprintf(`A trial distribution on two states assigns weights $%d$ and $%d$, while a finite-volume Gibbs distribution assigns weights $%d$ and $%d$. Compute the Kullback-Leibler excess $D(\nu\|\mu) = p\ln(p/q) + (1-p)\ln((1-p)/(1-q))$ in nats. Round to 4 decimal places.`, a, b, c, d),
			fmtFloat4(ans),
			fmt.Sprintf(`Normalizing gives $p = %d/%d$ and $q = %d/%d$. Evaluating the relative entropy gives $%s$ nats, which is the Gibbs variational free-energy excess over the minimizing Gibbs state.`, a, a+b, c, c+d, fmtFloat4(ans)),
			physMeta{
				unit: "nats", dimension: "relative entropy",
				signConvention: "nonnegative Kullback-Leibler divergence D(nu||mu)",
				coordinates:    "probability simplex on two spin states",
				modelValidity:  "finite discrete Gibbs measure and positive trial weights",
				limitingCase:   "excess vanishes iff the trial distribution equals the Gibbs distribution",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	}
}

func genDLR(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 30)
		S := limit(-6, 6)
		if S == 0 {
			S = 1
		}
		K := float64(q) / 10.0
		ans := math.Tanh(K * float64(S))
		return mkProblem("dlr_single_site_expectation", kp,
			fmt.Sprintf(`In a finite-range Ising DLR specification with coupling $\beta J = %d/10$, a site has neighbor spin sum $\sum_{y\sim 0}\eta_y = %d$. Compute the single-site conditional expectation $\gamma_0(+1)-\gamma_0(-1) = \tanh(\beta J \sum\eta_y)$. Round to 4 decimal places.`, q, S),
			fmtFloat4(ans),
			fmt.Sprintf(`The conditional mean is $\tanh((%d/10) \cdot %d) = \tanh(%s) = %s$. This local specification defines the DLR equations for an infinite-volume Gibbs state.`, q, S, fmtFloat2(K*float64(S)), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "conditional spin expectation",
				signConvention: "single-site spin sigma_0 in {-1,+1} with positive coupling",
				coordinates:    "one lattice site conditioned on its finite neighbor set",
				modelValidity:  "ferromagnetic finite-range Ising Gibbs specification with finite neighbor sum",
				limitingCase:   "expectation vanishes when the neighbor sum is zero and approaches sign(S) at low temperature",
			},
			pfacts("q", q, "S", S))
	case 2:
		q := limit(1, 30)
		S := limit(-6, 6)
		if S == 0 {
			S = 1
		}
		K := float64(q) / 10.0
		pPlus := 1.0 / (1.0 + math.Exp(-2.0*K*float64(S)))
		return mkProblem("dlr_conditional_probability", kp,
			fmt.Sprintf(`At a site with coupling $\beta J = %d/10$ and neighbor spin sum $%d$, compute the conditional probability $\gamma_0(\sigma_0=+1\mid\eta) = (1+\tanh(\beta J\sum\eta_y))/2$. Round to 4 decimal places.`, q, S),
			fmtFloat4(pPlus),
			fmt.Sprintf(`The conditional mean is $\tanh(%s)$, so $\gamma_0(+1\mid\eta) = 1/(1+e^{-2 \cdot %s}) = %s$. Consistency of nested kernels is the DLR identity $\gamma_\Lambda\gamma_\Delta = \gamma_\Lambda$.`, fmtFloat2(K*float64(S)), fmtFloat2(K*float64(S)), fmtFloat4(pPlus)),
			physMeta{
				unit: "dimensionless", dimension: "conditional probability",
				signConvention: "positive spin probability in a ferromagnetic specification",
				coordinates:    "site spin conditioned on neighbor configuration",
				modelValidity:  "regular conditional probability from a finite-range Gibbs specification",
				limitingCase:   "probability equals 1/2 for zero neighbor sum and approaches 0 or 1 at low temperature",
			},
			pfacts("q", q, "S", S))
	default:
		m0 := limit(1, 20)
		a := limit(0, 10)
		ans := float64(m0) * float64(2*a-10) / 10.0
		return mkProblem("dlr_phase_coexistence_magnetization", kp,
			fmt.Sprintf(`A non-extremal DLR state is the convex mixture $\mu = \alpha\mu^+ + (1-\alpha)\mu^-$ with $\alpha = %d/10$. The pure phases have spontaneous magnetizations $+m_0$ and $-m_0$ with $m_0 = %d$. Compute the magnetization $m = (2\alpha-1)m_0$. Round to 2 decimal places.`, a, m0),
			fmtFloat2(ans),
			fmt.Sprintf(`With $\alpha = %d/10$, $2\alpha-1 = %d/10$. Multiplying by $m_0 = %d$ gives $m = %s$. Non-uniqueness of such DLR mixtures signals phase coexistence.`, a, 2*a-10, m0, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "magnetization per site",
				signConvention: "symmetry-broken phases with equal magnitude and opposite magnetization",
				coordinates:    "infinite-volume spin configuration space",
				modelValidity:  "convex combination of two extremal DLR states at coexistence",
				limitingCase:   "magnetization vanishes at alpha = 1/2 and reaches plus or minus m0 at the endpoints",
			},
			pfacts("m0", m0, "a", a))
	}
}

func genThermodynamicLimit(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		L := limit(5, 50)
		ans := float64(2*d) / float64(L)
		return mkProblem("thermo_limit_surface_ratio", kp,
			fmt.Sprintf(`For a $d$-dimensional cube of side $L$ with $d = %d$ and $L = %d$, compute the edge surface-to-volume ratio $2d/L$. Round to 4 decimal places.`, d, L),
			fmtFloat4(ans),
			fmt.Sprintf(`The edge boundary of a $d$-dimensional cube has size $2d L^{d-1}$, while its volume is $L^d$. The ratio is $2d/L = 2 \cdot %d / %d = %s$, which vanishes as $L \to \infty$.`, d, L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inverse length",
				signConvention: "positive edge-boundary-to-volume ratio",
				coordinates:    "d-dimensional cubic box of side L",
				modelValidity:  "hypercubic lattice box with edge boundary vanishing relative to volume",
				limitingCase:   "ratio tends to zero as L grows and decreases with spatial dimension at fixed L",
			},
			pfacts("d", d, "L", L))
	case 2:
		d := limit(2, 4)
		L := limit(2, 10)
		k := limit(2, 10)
		ans := ipowInt(k, d)
		return mkProblem("thermo_limit_subcube_count", kp,
			fmt.Sprintf(`A $d$-dimensional cube of side $kL$ is tiled by subcubes of side $L$, with $d = %d$, $L = %d$ and $k = %d$. Compute the number of subcubes produced by the tiling.`, d, L, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Along each of the $d = %d$ directions the cube divides into $k = %d$ intervals. Thus the tiling contains $k^d = %d^%d = %d$ subcubes, giving the bond-error count used in Fekete subadditivity.`, d, k, k, d, ans),
			physMeta{
				unit: "dimensionless", dimension: "subcube count",
				signConvention: "positive integer count of equal subblocks",
				coordinates:    "d-dimensional cubic tiling",
				modelValidity:  "exact tiling of B_(kL) by translated copies of B_L",
				limitingCase:   "linear tiling in d = 1 has k subcubes and cubic tiling grows as k^3",
			},
			pfacts("d", d, "L", L, "k", k))
	default:
		d := limit(1, 6)
		J := limit(1, 10)
		h := limit(-15, 15)
		ans := -d*J - absInt(h)
		return mkProblem("thermo_limit_ising_ground_energy", kp,
			fmt.Sprintf(`For the ferromagnetic Ising Hamiltonian $H = -J\sum_{\langle i,j\rangle}\sigma_i\sigma_j - h\sum_i\sigma_i$ on a $d$-dimensional hypercubic lattice with coordination $2d$, take $d = %d$, $J = %d$ and $h = %d$. Compute the ground-state energy per site.`, d, J, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Every one of the $d$ bonds per site contributes $-J$ and the field aligns all spins to give $-|h|$. Thus $e_{gs} = -dJ - |h| = -%d \cdot %d - %d = %d$. This gives exact thermodynamic energy bounds per site.`, d, J, absInt(h), ans),
			physMeta{
				unit: "dimensionless", dimension: "energy per site",
				signConvention: "ferromagnetic J > 0 with H = -J sum sigma_i sigma_j - h sum sigma_i",
				coordinates:    "d-dimensional hypercubic lattice per-site energy density",
				modelValidity:  "translation-invariant finite-range Ising interactions",
				limitingCase:   "zero field leaves -dJ and strong field lowers the energy linearly in |h|",
			},
			pfacts("d", d, "J", J, "h", h))
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func genTransferMatrix(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 30)
		p := limit(-30, 30)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		ans := 2.0 * math.Exp(K) * math.Cosh(H)
		return mkProblem("transfer_matrix_trace", kp,
			fmt.Sprintf(`For the 2 by 2 Ising transfer matrix with diagonal entries $e^{\beta J \pm \beta h}$ and off-diagonal entries $e^{-\beta J}$, take $\beta J = %d/10$ and $\beta h = %d/10$. Compute $\operatorname{Tr} T$, which is the partition function of a one-spin periodic ring. Round to 4 decimal places.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`The trace is $e^{K+H}+e^{K-H} = 2e^{K}\cosh H = 2e^{%s}\cosh(%s) = %s$.`, fmtFloat2(K), fmtFloat2(H), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "partition function",
				signConvention: "transfer matrix T_ab = exp(K ab + H(a+b)/2) in standard symmetric convention",
				coordinates:    "one-dimensional spin chain with periodic boundary",
				modelValidity:  "nearest-neighbor 1D Ising model with finite coupling and field",
				limitingCase:   "trace tends to 2 at K = H = 0 and grows exponentially with K",
			},
			pfacts("q", q, "p", p))
	case 2:
		a := limit(1, 30)
		b := limit(5, 25)
		K := float64(a) / float64(b)
		ans := math.Log(2.0 * math.Cosh(K))
		return mkProblem("transfer_matrix_free_energy", kp,
			fmt.Sprintf(`For the zero-field one-dimensional Ising model at coupling $\beta J = K = %d/%d$, the largest transfer-matrix eigenvalue is $\lambda_+ = 2\cosh K$. Compute the free energy per spin $\psi = \ln \lambda_+$. Round to 4 decimal places.`, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`Evaluating gives $\psi = \ln(2\cosh(%d/%d)) = \ln(2\cosh(%s)) = %s$. Perron-Frobenius positivity makes $\psi$ analytic for finite beta.`, a, b, fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "free energy per spin in units kT",
				signConvention: "zero magnetic field and positive coupling beta J > 0",
				coordinates:    "thermodynamic limit of a one-dimensional Ising chain",
				modelValidity:  "finite-range 1D Ising transfer matrix with positive Perron eigenvalue",
				limitingCase:   "psi tends to log 2 at high temperature and to K + log(1+e^{-2K}) at low temperature",
			},
			pfacts("a", a, "b", b))
	default:
		a := limit(5, 30)
		b := limit(5, 20)
		r := limit(1, 4)
		K := float64(a) / float64(b)
		ans := math.Pow(math.Tanh(K), float64(r))
		return mkProblem("transfer_matrix_correlation", kp,
			fmt.Sprintf(`For the infinite zero-field one-dimensional Ising model with $\beta J = %d/%d$, the two-point correlation is $\langle\sigma_0\sigma_r\rangle = \tanh^r(\beta J)$. Compute this correlation at separation $r = %d$. Round to 4 decimal places.`, a, b, r),
			fmtFloat4(ans),
			fmt.Sprintf(`With $\tanh(\beta J) = \tanh(%s)$, raising to power $r = %d$ gives $%s$. The correlation length grows as $1/|\ln\tanh(\beta J)|$ at low temperature.`, fmtFloat4(K), r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "spin-spin correlation",
				signConvention: "ferromagnetic positive correlation sigma_0 sigma_r",
				coordinates:    "infinite one-dimensional Ising chain at zero field",
				modelValidity:  "grillage of 1D nearest-neighbor Ising spins with finite beta J > 0",
				limitingCase:   "correlation equals 1 at r = 0 and decays exponentially at large separation without a finite-temperature phase transition in 1D",
			},
			pfacts("a", a, "b", b, "r", r))
	}
}

func genPeierlsArgument(kp int) generator.Problem {
	switch kp {
	case 1:
		J := limit(1, 20)
		L := 2 * limit(2, 20)
		ans := 2 * J * L
		return mkProblem("peierls_energy_penalty", kp,
			fmt.Sprintf(`A Peierls contour on the dual square lattice has even length $|\gamma| = %d$ and separates a flipped spin cluster from its surroundings. With coupling $J = %d$, compute the energy penalty $\Delta E = 2J|\gamma|$.`, L, J),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Each boundary bond contributes $2J$ to the energy difference, so $\Delta E = 2 \cdot %d \cdot %d = %d$. In d >= 2 the minimal contour length is 4 around a single flipped spin.`, J, L, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "ferromagnetic J > 0 and positive energy cost of a flipped cluster",
				coordinates:    "dual square lattice contour enclosing the origin",
				modelValidity:  "Peierls contour expansion on Z^2 with finite coupling J",
				limitingCase:   "penalty grows linearly with perimeter and is minimal for a four-bond plaquette",
			},
			pfacts("J", J, "L", L))
	case 2:
		q := limit(1, 20)
		J := limit(1, 20)
		L := 2 * limit(2, 15)
		beta := float64(q) / 10.0
		ans := 2.0 * beta * float64(J*L)
		return mkProblem("peierls_probability_exponent", kp,
			fmt.Sprintf(`A Peierls contour of even length $|\gamma| = %d$ has probability bounded by $e^{-2\beta J|\gamma|}$. With $\beta = %d/10$ and $J = %d$, compute the positive exponent $2\beta J|\gamma|$ appearing in that bound. Round to 4 decimal places.`, L, q, J),
			fmtFloat4(ans),
			fmt.Sprintf(`The exponent is $2 \cdot (%d/10) \cdot %d \cdot %d = %s$. Thus the contour probability is at most $e^{-%s}$.`, q, J, L, fmtFloat4(ans), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "exponent of probability bound",
				signConvention: "positive exponent for decaying upper bound exp(-2 beta J |gamma|)",
				coordinates:    "finite-volume Ising with plus boundary conditions",
				modelValidity:  "rigorous Peierls contour estimate for finite contours on Z^2",
				limitingCase:   "exponent grows linearly with beta, J and perimeter, making large contours unlikely",
			},
			pfacts("q", q, "J", J, "L", L))
	default:
		b := limit(1, 10)
		j := limit(1, 5)
		K := float64(b*j) / 10.0
		ans := 3.0 * math.Exp(-2.0*K)
		return mkProblem("peierls_convergence_parameter", kp,
			fmt.Sprintf(`For a 2D Peierls contour expansion the convergence parameter is $x = 3e^{-2\beta J}$. With $\beta = %d/10$ and $J = %d$, compute $x$. Round to 4 decimal places.`, b, j),
			fmtFloat4(ans),
			fmt.Sprintf(`The product is $\beta J = %s$, so $x = 3e^{-2 \cdot %s} = %s$. Convergent contour summation requires $x < 1$, giving a rigorous low-temperature threshold.`, fmtFloat4(K), fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "convergence parameter",
				signConvention: "positive series parameter requiring x < 1 for convergence",
				coordinates:    "low-temperature Peierls contour expansion on Z^2",
				modelValidity:  "ferromagnetic nearest-neighbor Ising model with positive beta J",
				limitingCase:   "x decreases exponentially as beta J grows and x >= 1 does not establish ordering",
			},
			pfacts("b", b, "j", j))
	}
}

func genHighTempCluster(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(1, 10)
		j := limit(1, 5)
		L := 2 * limit(2, 8)
		K := float64(b*j) / 10.0
		ans := math.Pow(math.Tanh(K), float64(L))
		return mkProblem("high_temp_contour_weight", kp,
			fmt.Sprintf(`In the high-temperature graphical expansion of the Ising model at $\beta J = %d \cdot %d / 10 = %s$, a closed even contour of length $L = %d$ carries weight $t^L$ with $t = \tanh(\beta J)$. Compute this weight. Round to 4 decimal places.`, b, j, fmtFloat4(K), L),
			fmtFloat4(ans),
			fmt.Sprintf(`First $t = \tanh(%s) = %s$. Raising to length $L = %d$ gives $%s$, which suppresses long even subgraphs at high temperature.`, fmtFloat4(K), fmtFloat4(math.Tanh(K)), L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "graphical expansion weight",
				signConvention: "positive high-temperature parameter t = tanh(beta J) for beta J > 0",
				coordinates:    "even subgraphs of the square Ising lattice",
				modelValidity:  "high-temperature graphical expansion away from the critical point",
				limitingCase:   "weight tends to zero as temperature grows and approaches 1 at low temperature",
			},
			pfacts("b", b, "j", j, "L", L))
	case 2:
		n := limit(2, 6)
		a := limit(1, 10)
		w := float64(a) / 10.0
		bound := float64(ipowInt(n, n-2)) * math.Pow(w, float64(n))
		return mkProblem("high_temp_penrose_tree_bound", kp,
			fmt.Sprintf(`For $n = %d$ polymers of equal weight $w = %d/10$ whose incompatibility graph is complete, the Penrose tree-graph bound is $|\phi^T| \le n^{n-2}w^n$. Compute this bound. Round to 4 decimal places.`, n, a),
			fmtFloat4(bound),
			fmt.Sprintf(`A complete graph on $n = %d$ vertices has $n^{n-2} = %d$ spanning trees by Cayley's formula. Multiplying by $w^n = (%d/10)^%d$ gives $%s$.`, n, ipowInt(n, n-2), a, n, fmtFloat4(bound)),
			physMeta{
				unit: "dimensionless", dimension: "Ursell coefficient bound",
				signConvention: "nonnegative tree-graph majorant for polymer weights",
				coordinates:    "incompatibility graph on polymer species",
				modelValidity:  "finite polymer system with nonnegative weights and Penrose tree bound",
				limitingCase:   "bound grows with connectivity and vanishes as weights vanish",
			},
			pfacts("n", n, "a", a))
	default:
		d := limit(1, 50)
		radius := 1.0 / (float64(2*d+1) * math.E)
		return mkProblem("high_temp_kotecky_preiss_radius", kp,
			fmt.Sprintf(`For a lattice polymer gas in dimension $d = %d$, the Kotecky-Preiss convergence criterion guarantees convergence when polymer activities satisfy $|w| \le 1/((2d+1)e)$. Compute this radius. Round to 4 decimal places.`, d),
			fmtFloat4(radius),
			fmt.Sprintf(`Substituting $d = %d$ gives $|w| \le 1/((%d + 1)e) = %s$. The factor $e$ comes from the exponential cluster weight in the tree-graph resummation.`, d, 2*d, fmtFloat4(radius)),
			physMeta{
				unit: "dimensionless", dimension: "polymer activity radius",
				signConvention: "positive convergence radius for absolute polymer activity",
				coordinates:    "lattice polymer model in d spatial dimensions",
				modelValidity:  "Kotecky-Preiss small-activity criterion for convergent cluster expansions",
				limitingCase:   "radius decreases as the lattice dimension and coordination increase",
			},
			pfacts("d", d))
	}
}

func genGriffithsFKG(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 15)
		p := limit(1, 15)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		den := math.Cosh(2*H) + math.Exp(-2*K)
		ans := math.Sinh(2*H) / den
		return mkProblem("griffiths_ferro_single_spin", kp,
			fmt.Sprintf(`Two ferromagnetic Ising spins have Hamiltonian $H = -J\sigma_1\sigma_2 - h(\sigma_1+\sigma_2)$ with $\beta J = %d/10$ and $\beta h = %d/10$. Compute the single-spin expectation $\langle\sigma_1\rangle = \sinh(2\beta h)/(\cosh(2\beta h)+e^{-2\beta J})$. Round to 4 decimal places.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`With $K = %d/10$ and $H = %d/10$, $\langle\sigma_1\rangle = \sinh(%s)/(\cosh(%s)+e^{-%s}) = %s$. Positivity reflects the Griffiths first inequality for positive fields.`, q, p, fmtFloat2(2*H), fmtFloat2(2*H), fmtFloat2(2*K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "spin expectation",
				signConvention: "ferromagnetic J > 0 and positive field h > 0 give positive magnetization",
				coordinates:    "two-spin Ising state with equal applied fields",
				modelValidity:  "finite ferromagnetic Ising model with nonnegative couplings and fields",
				limitingCase:   "expectation tends to zero as H -> 0 and to 1 as H -> infinity",
			},
			pfacts("q", q, "p", p))
	case 2:
		b := limit(1, 15)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		ans := 4.0 * K
		return mkProblem("griffiths_fkg_lattice_ratio", kp,
			fmt.Sprintf(`For ferromagnetic two-spin Ising weights at coupling $\beta J = %d \cdot %d / 10 = %s$, compute the logarithm of the FKG lattice ratio $\ln[\mu(++ )\mu(--)/(\mu(+-)\mu(-+))]$, which equals $4\beta J$. Round to 4 decimal places.`, b, j, fmtFloat4(K)),
			fmtFloat4(ans),
			fmt.Sprintf(`The four weights carry exponentials $K(++ ), K(--)$, $-K(+-)$ and $-K(-+)$, so the log ratio is $K+K+K+K = 4%s = %s$. It is nonnegative precisely for ferromagnetic $K \ge 0$.`, fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "logarithm of FKG ratio",
				signConvention: "nonnegative lattice-condition log ratio for ferromagnetic coupling J > 0",
				coordinates:    "configuration space of two neighboring Ising spins",
				modelValidity:  "finite-range ferromagnetic Ising measure with arbitrary fields",
				limitingCase:   "log ratio vanishes at infinite temperature and grows linearly with beta J",
			},
			pfacts("b", b, "j", j))
	default:
		q := limit(1, 15)
		p := limit(1, 15)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		den := math.Cosh(2*H) + math.Exp(-2*K)
		m1 := math.Sinh(2*H) / den
		m12 := (math.Cosh(2*H) - math.Exp(-2*K)) / den
		ans := m12 - m1*m1
		if ans < 0 && ans > -1e-12 {
			ans = 0
		}
		return mkProblem("griffiths_covariance_margin", kp,
			fmt.Sprintf(`For the two-spin ferromagnetic Ising model with $\beta J = %d/10$ and equal fields $\beta h = %d/10$, compute the covariance $\operatorname{Cov}(\sigma_1,\sigma_2) = \langle\sigma_1\sigma_2\rangle - \langle\sigma_1\rangle^2$. Round to 4 decimal places.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`Here $\langle\sigma_1\sigma_2\rangle = (\cosh 2H - e^{-2K})/(\cosh 2H + e^{-2K}) = %s$ and $\langle\sigma_1\rangle = %s$. Subtracting the square gives the nonnegative Griffiths covariance $%s$.`, fmtFloat4(m12), fmtFloat4(m1), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "spin covariance",
				signConvention: "positive GKS-II covariance for ferromagnetic couplings",
				coordinates:    "two-spin Ising Gibbs measure with equal fields",
				modelValidity:  "finite ferromagnetic Ising model with positive field",
				limitingCase:   "covariance vanishes when coupling K -> 0 and grows with K",
			},
			pfacts("q", q, "p", p))
	}
}

func genLeeYang(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		theta := math.Acos(-math.Exp(-2.0 * K))
		return mkProblem("lee_yang_zero_angle", kp,
			fmt.Sprintf(`For the two-spin periodic Ising ring in fugacity $z$, the Lee-Yang polynomial is $P(z) = z^2 + 2e^{-2K}z + 1$ with $K = %d \cdot %d / 10 = %s$. Its roots are $e^{\pm i\theta}$ with $\theta = \arccos(-e^{-2K})$. Compute $\theta$ in radians. Round to 4 decimal places.`, b, j, fmtFloat4(K)),
			fmtFloat4(theta),
			fmt.Sprintf(`Since $\cos\theta = -e^{-2K} = %s$, $\theta = \arccos(%s) = %s$ radians. All zeros lie on the unit circle, as required by the Lee-Yang theorem for ferromagnetic coupling.`, fmtFloat4(math.Exp(-2*K)), fmtFloat4(-math.Exp(-2*K)), fmtFloat4(theta)),
			physMeta{
				unit: "radians", dimension: "Lee-Yang zero angle",
				signConvention: "roots on unit circle at exp(+/- i theta) with theta in [0,pi]",
				coordinates:    "complex fugacity plane restricted to the unit circle",
				modelValidity:  "ferromagnetic two-spin periodic Ising graph with K > 0",
				limitingCase:   "theta approaches pi at K -> 0 and pi/2 as K -> infinity",
			},
			pfacts("b", b, "j", j))
	case 2:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		im := math.Sqrt(1.0 - math.Exp(-4.0*K))
		return mkProblem("lee_yang_imag_part", kp,
			fmt.Sprintf(`For the Lee-Yang polynomial $P(z) = z^2 + 2e^{-2K}z + 1$ with $K = %d \cdot %d / 10 = %s$, each root has modulus 1. Compute $|\operatorname{Im} z| = \sqrt{1 - e^{-4K}}$. Round to 4 decimal places.`, b, j, fmtFloat4(K)),
			fmtFloat4(im),
			fmt.Sprintf(`At a root on the unit circle, $\operatorname{Re} z = -e^{-2K}$, so $|\operatorname{Im} z| = \sqrt{1-e^{-4K}} = \sqrt{1-%s} = %s$. The unit-circle property is the Lee-Yang circle theorem.`, fmtFloat4(math.Exp(-4*K)), fmtFloat4(im)),
			physMeta{
				unit: "dimensionless", dimension: "imaginary part of fugacity root",
				signConvention: "positive magnitude of imaginary part of unit-modulus roots",
				coordinates:    "Lee-Yang roots in the complex fugacity plane",
				modelValidity:  "ferromagnetic Ising ring satisfying the Lee-Yang circle theorem",
				limitingCase:   "imaginary part vanishes at K -> 0 and approaches 1 at low temperature",
			},
			pfacts("b", b, "j", j))
	default:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		re := -math.Exp(-2.0 * K)
		return mkProblem("lee_yang_real_part", kp,
			fmt.Sprintf(`For the Lee-Yang polynomial $P(z) = z^2 + 2e^{-2K}z + 1$ with $K = %d \cdot %d / 10 = %s$, compute the real part $\operatorname{Re} z = -e^{-2K}$ of either root, locating its distance from the pinch point $z = 1$. Round to 4 decimal places.`, b, j, fmtFloat4(K)),
			fmtFloat4(re),
			fmt.Sprintf(`Summing the two roots gives $-2e^{-2K}$, so each root has real part $\operatorname{Re} z = -e^{-2K} = %s$. The roots stay on the unit circle and avoid the positive real axis for finite nonzero field.`, fmtFloat4(re)),
			physMeta{
				unit: "dimensionless", dimension: "real part of fugacity root",
				signConvention: "negative real part for roots approaching the negative real axis at low temperature",
				coordinates:    "complex fugacity plane and pinch point z = 1",
				modelValidity:  "Lee-Yang zero-free sector away from the zero-field pinch",
				limitingCase:   "real part tends to -1 as K -> 0 and to 0 as K -> infinity",
			},
			pfacts("b", b, "j", j))
	}
}

func genBlockSpinRG(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(2, 4)
		d := limit(1, 3)
		Kblock := limit(2, 15)
		blockSize := ipowInt(b, d)
		N := Kblock * blockSize
		return mkProblem("block_spin_remaining_blocks", kp,
			fmt.Sprintf(`A $d = %d$-dimensional lattice of $N = %d$ spins is coarse-grained into blocks of linear size $b = %d$ spins per side. Compute the number of remaining block spins $N/b^d$.`, d, N, b),
			fmt.Sprintf("%d", Kblock),
			fmt.Sprintf(`Each block contains $b^d = %d^%d = %d$ spins. Dividing the original $%d$ spins by $%d$ gives $%d$ block spins.`, b, d, blockSize, N, blockSize, Kblock),
			physMeta{
				unit: "dimensionless", dimension: "number of block spins",
				signConvention: "positive count of coarse-grained block variables",
				coordinates:    "d-dimensional cubic lattice partitioned into b^d blocks",
				modelValidity:  "exact block partition of a finite hypercubic lattice",
				limitingCase:   "b = 1 leaves N spins and large b drastically reduces the number of degrees of freedom",
			},
			pfacts("b", b, "d", d, "N", N))
	case 2:
		q := limit(1, 30)
		b := limit(2, 6)
		K := float64(q) / 10.0
		ans := math.Pow(math.Tanh(K), float64(b))
		return mkProblem("block_spin_decimation_recursion", kp,
			fmt.Sprintf(`In exact one-dimensional decimation with decimation factor $b = %d$, the renormalized coupling satisfies $\tanh K' = (\tanh K)^b$. For $K = %d/10$, compute $\tanh K'$. Round to 4 decimal places.`, b, q),
			fmtFloat4(ans),
			fmt.Sprintf(`First $\tanh(%s) = %s$. Raising to the power $b = %d$ gives $\tanh K' = %s$, which is smaller than $\tanh K$ and flows toward the high-temperature fixed point.`, fmtFloat2(K), fmtFloat4(math.Tanh(K)), b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "renormalized coupling parameter",
				signConvention: "ferromagnetic tanh K > 0 and monotone decimation recursion",
				coordinates:    "one-dimensional Ising coupling space",
				modelValidity:  "exact decimation of nearest-neighbor 1D Ising chain",
				limitingCase:   "recursion drives tanh K to zero at high temperature and to 1 only at zero temperature",
			},
			pfacts("q", q, "b", b))
	default:
		xi0 := limit(1, 100)
		b := limit(2, 5)
		n := limit(1, 4)
		ans := float64(xi0) / math.Pow(float64(b), float64(n))
		return mkProblem("block_spin_rescaled_correlation_length", kp,
			fmt.Sprintf(`A spin system has initial correlation length $\xi_0 = %d$. After $n = %d$ decimation steps with block factor $b = %d$, the rescaled correlation length is $\xi_n = \xi_0/b^n$. Compute $\xi_n$. Round to 4 decimal places.`, xi0, n, b),
			fmtFloat4(ans),
			fmt.Sprintf(`The total rescaling factor is $b^n = %d^%d = %d$. Dividing gives $\xi_n = %d/%d = %s$. Correlation lengths shrink toward zero under iterated decimation away from a critical fixed point.`, b, n, ipowInt(b, n), xi0, ipowInt(b, n), fmtFloat4(ans)),
			physMeta{
				unit: "lattice spacings", dimension: "correlation length",
				signConvention: "positive correlation length shrinking under coarse-graining",
				coordinates:    "sequence of renormalized lattice scales",
				modelValidity:  "real-space RG transformation with constant block factor b > 1",
				limitingCase:   "correlation length tends to zero as n grows unless the system sits at a critical fixed point",
			},
			pfacts("xi0", xi0, "b", b, "n", n))
	}
}

func genRGUniversality(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(1, 30)
		q := limit(1, 10)
		for p == q {
			q = limit(1, 10)
		}
		b := limit(2, 5)
		lambda := float64(p) / float64(q)
		ans := math.Log(math.Abs(lambda)) / math.Log(float64(b))
		return mkProblem("rg_scaling_exponent", kp,
			fmt.Sprintf(`A linearized renormalization-group flow with rescaling factor $b = %d$ has Jacobian eigenvalue $\lambda = %d/%d$. Compute the scaling exponent $y = \ln|\lambda|/\ln b$. Round to 4 decimal places.`, b, p, q),
			fmtFloat4(ans),
			fmt.Sprintf(`The eigenvalue magnitude is $|\lambda| = %d/%d$. Therefore $y = \ln(%d/%d)/\ln(%d) = %s$. Positive y is relevant, zero is marginal and negative is irrelevant.`, p, q, p, q, b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "RG scaling exponent",
				signConvention: "y = ln|lambda|/ln b with b > 1; y > 0 relevant",
				coordinates:    "linearized coupling space near an RG fixed point",
				modelValidity:  "differentiable real-space RG map linearized around a fixed point",
				limitingCase:   "y = 0 is marginal and |lambda| = 1 defines the marginal stability surface",
			},
			pfacts("p", p, "q", q, "b", b))
	case 2:
		d := limit(1, 6)
		a := limit(1, 30)
		b := limit(1, 10)
		yh := float64(a) / float64(b)
		ans := float64(d) + 2.0 - 2.0*yh
		return mkProblem("rg_eta_from_yh", kp,
			fmt.Sprintf(`In spatial dimension $d = %d$, the magnetic scaling field has exponent $y_h = %d/%d$. Using the scaling relation $y_h = (d+2-\eta)/2$, compute the anomalous dimension $\eta = d+2-2y_h$. Round to 4 decimal places.`, d, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $\eta = %d + 2 - 2 \cdot (%d/%d) = %s$. For the exact 2D Ising universality class $d = 2$ and $y_h = 15/8$ give $\eta = 1/4$.`, d, a, b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "critical exponent eta",
				signConvention: "y_h = (d+2-eta)/2 with positive scaling field exponent",
				coordinates:    "critical fixed point in (d, y_h) exponent space",
				modelValidity:  "scale-invariant critical point obeying magnetic scaling relation",
				limitingCase:   "mean-field y_h = (d+2)/2 gives eta = 0",
			},
			pfacts("d", d, "a", a, "b", b))
	default:
		d := limit(1, 5)
		a := limit(1, 20)
		b := limit(1, 10)
		yt := float64(a) / float64(b)
		nu := 1.0 / yt
		ans := 2.0 - float64(d)*nu
		return mkProblem("rg_alpha_from_hyperscaling", kp,
			fmt.Sprintf(`In spatial dimension $d = %d$, the thermal RG eigenvalue is $y_t = %d/%d$ so $\nu = 1/y_t$. Use Josephson hyperscaling $\alpha = 2 - d\nu$ to compute the specific-heat exponent $\alpha$. Round to 4 decimal places.`, d, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`First $\nu = %d/%d$ and then $\alpha = 2 - %d \cdot (%d/%d) = %s$. Hyperscaling can fail above the upper critical dimension where a dangerously irrelevant variable enters.`, b, a, d, b, a, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "critical exponent alpha",
				signConvention: "hyperscaling relation alpha = 2 - d nu below upper critical dimension",
				coordinates:    "critical exponent tuple constrained by scaling laws",
				modelValidity:  "critical point with hyperscaling valid in dimension d <= d_u",
				limitingCase:   "2D Ising y_t = 1 gives alpha = 0 and mean-field hyperscaling breaks above d_u = 4",
			},
			pfacts("d", d, "a", a, "b", b))
	}
}
