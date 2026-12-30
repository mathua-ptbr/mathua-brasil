package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func queueingConcepts() []orGen {
	return []orGen{
		{id: "or.q.kendall_little", label: "Kendall notation and Little's law", gen: genKendallLittle},
		{id: "or.q.mm1", label: "M/M/1 birth-death queue and stability", gen: genMM1},
		{id: "or.q.mmc", label: "Multi-server M/M/c queues and Erlang C formula", gen: genMMC},
		{id: "or.q.finite_erlang_b", label: "Finite-buffer M/M/c/K and Erlang B loss systems", gen: genFiniteErlangB},
		{id: "or.q.mg1_pk", label: "M/G/1 queue and Pollaczek-Khinchine formula", gen: genMG1PK},
		{id: "or.q.priority_queues", label: "Nonpreemptive priority queues and c-mu rule", gen: genPriorityQueues},
		{id: "or.q.burke_tandem", label: "Burke's theorem and tandem exponential queues", gen: genBurkeTandem},
		{id: "or.q.jackson_open", label: "Open Jackson queueing networks", gen: genJacksonOpen},
		{id: "or.q.closed_gordon_newell", label: "Closed queueing networks and mean-value analysis", gen: genClosedGordonNewell},
		{id: "or.q.kingman_heavy_traffic", label: "G/G/1 Kingman approximation and heavy traffic", gen: genKingman},
	}
}

func genKendallLittle(kp int) generator.Problem {
	switch kp {
	case 1:
		lam := limit(2, 60)
		W := limit(5, 120)
		L := float64(lam*W) / 60.0
		ctx := pickStr([]string{"clinic waiting room", "service desk", "call center", "repair shop", "checkout lane"})
		q := fmt.Sprintf("In a %s modeled as a stationary queue, arrivals average %d customers per hour and each customer spends %d minutes in the system on average. Use Little's law to compute the long-run average number of customers in the system.", ctx, lam, W)
		ex := fmt.Sprintf("Convert the sojourn time to hours: %d/60 hour. Little's law gives $L = \\lambda W = %d \\times %d/60 = %.2f$ customers.", W, lam, W, L)
		return mkF2("little_l_from_lambda_w", kp, q, L, ex, map[string]int{"lam": lam, "W": W}, "customers")
	case 2:
		lam := limit(2, 60)
		L := limit(1, 80)
		W := 60.0 * float64(L) / float64(lam)
		ctx := pickStr([]string{"customer support counter", "ticket queue", "outpatient clinic", "bank branch", "delivery depot"})
		q := fmt.Sprintf("A %s has average arrival rate %d customers per hour and time-average number in system %d. Compute the average time in system in minutes using Little's law.", ctx, lam, L)
		ex := fmt.Sprintf("Little's law gives $W = L/\\lambda = %d/%d$ hours, which is $60 \\times %d/%d = %.2f$ minutes.", L, lam, L, lam, W)
		return mkF2("little_w_from_l_lambda", kp, q, W, ex, map[string]int{"lam": lam, "L": L}, "minutes")
	default:
		lam := limit(2, 60)
		Wq := limit(1, 90)
		Lq := float64(lam*Wq) / 60.0
		ctx := pickStr([]string{"help desk", "dispatch queue", "payment queue", "laboratory intake", "service counter"})
		q := fmt.Sprintf("At a %s, customers arrive at average rate %d per hour and wait in the queue for %d minutes on average before service begins. Apply Little's law to the queue itself to find the average queue length.", ctx, lam, Wq)
		ex := fmt.Sprintf("Waiting time is %d/60 hour, so the queue-version Little's law gives $L_q = \\lambda W_q = %d \\times %d/60 = %.2f$ customers waiting.", Wq, lam, Wq, Lq)
		return mkF2("little_lq_from_lambda_wq", kp, q, Lq, ex, map[string]int{"lam": lam, "Wq": Wq}, "customers")
	}
}

func genMM1(kp int) generator.Problem {
	switch kp {
	case 1:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		rho := float64(lam) / float64(mu)
		ctx := pickStr([]string{"single-server print queue", "single-clerk registry", "one-lane toll booth", "single-bay car wash", "one-counter cafe"})
		q := fmt.Sprintf("An %s is modeled as M/M/1 with arrival rate %d jobs per hour and service rate %d jobs per hour. Compute the traffic intensity $\\rho = \\lambda/\\mu$.", ctx, lam, mu)
		ex := fmt.Sprintf("Traffic intensity is $\\lambda/\\mu = %d/%d = %.2f$. Stability requires $\\rho < 1$, which holds here.", lam, mu, rho)
		return mkF2("mm1_utilization", kp, q, rho, ex, map[string]int{"lam": lam, "mu": mu}, "dimensionless")
	case 2:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		L := float64(lam) / float64(mu-lam)
		q := fmt.Sprintf("An M/M/1 queue has arrival rate %d jobs per hour and service rate %d jobs per hour. Compute the expected number of jobs in the system $L = \\lambda/(\\mu-\\lambda)$.", lam, mu)
		ex := fmt.Sprintf("The mean number in system is $L = %d/(%d - %d) = %.2f$ jobs.", lam, mu, lam, L)
		return mkF2("mm1_mean_system", kp, q, L, ex, map[string]int{"lam": lam, "mu": mu}, "jobs")
	default:
		mu := limit(5, 60)
		lam := limit(1, mu-1)
		Lq := float64(lam*lam) / float64(mu*(mu-lam))
		q := fmt.Sprintf("An M/M/1 queue has arrival rate %d jobs per hour and service rate %d jobs per hour. Compute the expected number waiting in queue $L_q = \\lambda^2/(\\mu(\\mu-\\lambda))$.", lam, mu)
		ex := fmt.Sprintf("The queue length is $L_q = %d^2/(%d \\times (%d - %d)) = %.2f$ jobs.", lam, mu, mu, lam, Lq)
		return mkF2("mm1_mean_queue", kp, q, Lq, ex, map[string]int{"lam": lam, "mu": mu}, "jobs")
	}
}

func mmcP0(lam, mu, c int) (p0, last, rho float64) {
	a := float64(lam) / float64(mu)
	rho = float64(lam) / float64(c*mu)
	sum := 0.0
	term := 1.0
	for n := 0; n < c; n++ {
		if n > 0 {
			term *= a / float64(n)
		}
		sum += term
	}
	last = term * a / float64(c)
	p0 = 1.0 / (sum + last/(1.0-rho))
	return p0, last, rho
}

func genMMC(kp int) generator.Problem {
	c := limit(2, 4)
	mu := limit(4, 20)
	lo := int(math.Ceil(0.4 * float64(c*mu)))
	hi := int(math.Floor(0.85 * float64(c*mu)))
	if lo < 1 {
		lo = 1
	}
	if hi <= lo {
		hi = lo + 1
	}
	if hi >= c*mu {
		hi = c*mu - 1
	}
	if hi < lo {
		hi = lo
	}
	lam := limit(lo, hi)
	p0, last, rho := mmcP0(lam, mu, c)
	switch kp {
	case 1:
		q := fmt.Sprintf("An M/M/%d queue has arrival rate %d customers per hour and each server works at rate %d customers per hour. Compute the per-server utilization $\\rho = \\lambda/(c\\mu)$.", c, lam, mu)
		ex := fmt.Sprintf("Total service capacity is %d times %d = %d customers per hour, so utilization is %d/%d = %.2f.", c, mu, c*mu, lam, c*mu, rho)
		return mkF2("mmc_utilization", kp, q, rho, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "dimensionless")
	case 2:
		q := fmt.Sprintf("An M/M/%d queue has arrival rate %d customers per hour and each of its %d servers works at rate %d customers per hour. Compute the empty-system probability $P_0$.", c, lam, c, mu)
		ex := fmt.Sprintf("With offered load $a = \\lambda/\\mu = %.4f$ and $\\rho = %.4f$, $P_0 = [\\sum_{n=0}^{%d-1} a^n/n! + a^{%d}/(%d!(1-\\rho))]^{-1} = %.4f$.", float64(lam)/float64(mu), rho, c, c, c, p0)
		return mkF4("mmc_p0", kp, q, p0, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "probability")
	default:
		erlangC := last / (1.0 - rho) * p0
		q := fmt.Sprintf("An M/M/%d queue has arrival rate %d customers per hour and each of its %d servers works at rate %d customers per hour. Compute the Erlang C probability that an arrival waits, $C = \\frac{a^c}{c!(1-\\rho)}P_0$.", c, lam, c, mu)
		ex := fmt.Sprintf("Using $a = %.4f$, $\\rho = %.4f$ and $P_0 = %.4f$, the Erlang C probability is %.4f.", float64(lam)/float64(mu), rho, p0, erlangC)
		return mkF4("mmc_erlang_c", kp, q, erlangC, ex, map[string]int{"lam": lam, "mu": mu, "c": c}, "probability")
	}
}

func erlangB(a, c int) float64 {
	sum := 1.0
	term := 1.0
	for n := 1; n <= c; n++ {
		term *= float64(a) / float64(n)
		sum += term
	}
	return term / sum
}

func genFiniteErlangB(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		c := limit(1, 6)
		if c > a {
			c = a
		}
		B := erlangB(a, c)
		ctx := pickStr([]string{"trunk group", "emergency call center", "satellite uplink pool", "hospital switchboard", "reservation line", "radio channel bank", "telephone exchange", "service hotline"})
		q := fmt.Sprintf("A loss system modeled by Erlang B has %s with %d servers and offered load %d erlangs. Compute the blocking probability $B(c,a)$.", ctx, c, a)
		ex := fmt.Sprintf("Erlang B is $(a^c/c!)/\\sum_{n=0}^{c} a^n/n!$. With a = %d and c = %d this equals %.4f.", a, c, B)
		return mkF4("erlang_b_blocking", kp, q, B, ex, map[string]int{"a": a, "c": c}, "probability")
	default:
		mu := limit(10, 40)
		lam := limit((7*mu)/10, (95*mu)/100)
		if lam >= mu {
			lam = mu - 1
		}
		K := limit(2, 6)
		rho := float64(lam) / float64(mu)
		pblock := (1.0 - rho) * math.Pow(rho, float64(K)) / (1.0 - math.Pow(rho, float64(K+1)))
		if kp == 2 {
			q := fmt.Sprintf("A finite-buffer M/M/1/%d queue has arrival rate %d customers per hour, service rate %d customers per hour and buffer capacity %d. Compute the blocking probability $P_K$ that an arrival finds the system full.", K, lam, mu, K)
			ex := fmt.Sprintf("The traffic intensity is $\\rho = %d/%d = %.4f$. The finite-buffer loss probability is $(1-\\rho)\\rho^K/(1-\\rho^{K+1}) = %.4f$.", lam, mu, rho, pblock)
			return mkF4("finite_buffer_pk_blocking", kp, q, pblock, ex, map[string]int{"lam": lam, "mu": mu, "K": K}, "probability")
		}
		eff := float64(lam) * (1.0 - pblock)
		q := fmt.Sprintf("A finite-buffer M/M/1/%d queue has arrival rate %d customers per hour, service rate %d customers per hour and buffer capacity %d. Compute the effective throughput $\\lambda(1-P_K)$.", K, lam, mu, K)
		ex := fmt.Sprintf("The blocking probability is $P_K = %.4f$, so admitted throughput is %d times (1 - %.4f) = %.2f customers per hour.", pblock, lam, pblock, eff)
		return mkF2("finite_buffer_throughput", kp, q, eff, ex, map[string]int{"lam": lam, "mu": mu, "K": K}, "customers per hour")
	}
}

func genMG1PK(kp int) generator.Problem {
	s := limit(1, 10)
	mu := 60.0 / float64(s)
	maxLam := int(math.Floor(0.85 * mu))
	if maxLam < 1 {
		maxLam = 1
	}
	lam := limit(1, maxLam)
	cs2 := limit(0, 4)
	if kp == 3 {
		v := limit(1, 40)
		rho := float64(lam) * float64(s) / 60.0
		Wq := (float64(lam) / 60.0) * float64(v+s*s) / (2.0 * (1.0 - rho))
		q := fmt.Sprintf("An M/G/1 queue receives %d arrivals per hour. Service time has mean %d minutes and variance %d square minutes. Apply the Pollaczek-Khinchine formula to compute mean waiting time in queue in minutes.", lam, s, v)
		ex := fmt.Sprintf("Here $\\rho = %d \\times %d/60 = %.4f$ and $E[S^2] = %d + %d^2 = %d$ square minutes. Then $W_q = (\\lambda/60)E[S^2]/(2(1-\\rho)) = %.2f$ minutes.", lam, s, rho, v, s, v+s*s, Wq)
		return mkF2("mg1_pk_wq_variance", kp, q, Wq, ex, map[string]int{"lam": lam, "s": s, "v": v}, "minutes")
	}
	rho := float64(lam) * float64(s) / 60.0
	WqHr := rho * float64(1+cs2) / (2.0 * (mu - float64(lam)))
	WqMin := 60.0 * WqHr
	if kp == 1 {
		q := fmt.Sprintf("An M/G/1 queue has %d arrivals per hour, mean service time %d minutes and squared coefficient of variation of service %d. Compute the mean waiting time in queue in minutes using the Pollaczek-Khinchine mean-value formula.", lam, s, cs2)
		ex := fmt.Sprintf("With $\\rho = %.4f$ and $\\mu = %.2f$ per hour, $W_q = \\rho(1+C_s^2)/(2(\\mu-\\lambda)) = %.4f$ hours = %.2f minutes.", rho, mu, WqHr, WqMin)
		return mkF2("mg1_pk_wq_cv", kp, q, WqMin, ex, map[string]int{"lam": lam, "s": s, "cs2": cs2}, "minutes")
	}
	Lq := float64(lam) * WqHr
	q := fmt.Sprintf("An M/G/1 queue has %d arrivals per hour, mean service time %d minutes and squared coefficient of variation of service %d. Compute the mean number waiting in queue $L_q = \\lambda W_q$.", lam, s, cs2)
	ex := fmt.Sprintf("The utilization is $\\rho = %.4f$ and mean queueing time is $W_q = %.4f$ hours. Little's law gives $L_q = %d \\times %.4f = %.2f$ jobs.", rho, WqHr, lam, WqHr, Lq)
	return mkF2("mg1_pk_lq", kp, q, Lq, ex, map[string]int{"lam": lam, "s": s, "cs2": cs2}, "jobs")
}

func genPriorityQueues(kp int) generator.Problem {
	switch kp {
	case 1:
		c1 := limit(1, 50)
		mu1 := limit(1, 50)
		c2 := limit(1, 50)
		mu2 := limit(1, 50)
		diff := c1*mu1 - c2*mu2
		q := fmt.Sprintf("A single-server priority queue holds two job classes. Class 1 has waiting cost %d per hour and service rate %d jobs per hour; class 2 has waiting cost %d per hour and service rate %d jobs per hour. Compute the c-mu index difference $(c_1\\mu_1 - c_2\\mu_2)$ that ranks their priority.", c1, mu1, c2, mu2)
		ex := fmt.Sprintf("Class 1 has index %d times %d = %d and class 2 has index %d times %d = %d. Their difference is %d and the positive sign favors class 1.", c1, mu1, c1*mu1, c2, mu2, c2*mu2, diff)
		return mkInt("priority_cmu_difference", kp, q, diff, ex, map[string]int{"c1": c1, "mu1": mu1, "c2": c2, "mu2": mu2}, "cost rate")
	case 2:
		mu1 := limit(10, 50)
		mu2 := limit(10, 50)
		lam1 := limit(1, mu1/2)
		lam2 := limit(1, mu2/2)
		w0 := 60.0 * (float64(lam1)/float64(mu1*mu1) + float64(lam2)/float64(mu2*mu2))
		q := fmt.Sprintf("A nonpreemptive priority queue has two classes with Poisson arrivals and exponential service. Class 1 has arrival rate %d and service rate %d per hour; class 2 has arrival rate %d and service rate %d per hour. Compute the mean residual service time $W_0$ seen by a new arrival in minutes.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("For exponential service $W_0 = \\sum \\lambda_k/\\mu_k^2 = %d/%d^2 + %d/%d^2 = %.4f$ hours = %.2f minutes.", lam1, mu1, lam2, mu2, w0/60.0, w0)
		return mkF2("priority_residual_wait", kp, q, w0, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "minutes")
	default:
		mu1 := limit(20, 60)
		mu2 := limit(20, 60)
		lam1 := 0
		lam2 := 0
		for {
			lam1 = limit(1, mu1/2)
			lam2 = limit(1, mu2/3)
			if float64(lam1)/float64(mu1)+float64(lam2)/float64(mu2) < 0.95 {
				break
			}
		}
		rho1 := float64(lam1) / float64(mu1)
		w0min := 60.0 * (float64(lam1)/float64(mu1*mu1) + float64(lam2)/float64(mu2*mu2))
		w1 := w0min / (1.0 - rho1)
		q := fmt.Sprintf("A nonpreemptive priority queue serves class 1 before class 2. Class 1 has arrival rate %d and service rate %d per hour; class 2 has arrival rate %d and service rate %d per hour. Both classes have exponential service. Compute the mean waiting time of class 1 before service in minutes.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("The residual wait is $W_0 = %.2f$ minutes and class 1 utilization is $\\rho_1 = %d/%d = %.4f$. The high-priority mean wait is $W_1 = W_0/(1-\\rho_1) = %.2f$ minutes.", w0min, lam1, mu1, rho1, w1)
		return mkF2("priority_high_class_wait", kp, q, w1, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "minutes")
	}
}

func genBurkeTandem(kp int) generator.Problem {
	mu1 := limit(10, 60)
	mu2 := limit(10, 60)
	lam := limit(1, minInt(mu1, mu2)-1)
	rho1 := float64(lam) / float64(mu1)
	rho2 := float64(lam) / float64(mu2)
	switch kp {
	case 1:
		p0 := 1.0 - rho2
		q := fmt.Sprintf("Two stable M/M/1 queues are arranged in series. External arrivals enter the first queue at rate %d per hour; service rates are %d per hour at the first stage and %d per hour at the second. By Burke's theorem the departure process of the first stage is Poisson, so compute the probability that the second queue is empty.", lam, mu1, mu2)
		ex := fmt.Sprintf("Burke's theorem makes the second queue an M/M/1 with arrival rate %d and service rate %d. Its utilization is %.4f, so $P_0 = 1 - \\rho_2 = %.2f$.", lam, mu2, rho2, p0)
		return mkF2("burke_tandem_p0_second", kp, q, p0, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "probability")
	case 2:
		L := rho1/(1.0-rho1) + rho2/(1.0-rho2)
		q := fmt.Sprintf("A tandem pair of M/M/1 queues receives external arrivals at rate %d per hour. Stage service rates are %d and %d per hour. Using Burke's theorem to treat departures as Poisson, compute the expected total number of customers in both queues.", lam, mu1, mu2)
		ex := fmt.Sprintf("Utilizations are %.4f and %.4f. The mean system sizes are $L_1 = %.4f$ and $L_2 = %.4f$, totaling %.2f customers.", rho1, rho2, rho1/(1-rho1), rho2/(1-rho2), L)
		return mkF2("burke_tandem_total_system", kp, q, L, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "customers")
	default:
		W := 60.0 * (1.0/(float64(mu1)-float64(lam)) + 1.0/(float64(mu2)-float64(lam)))
		q := fmt.Sprintf("A tandem pair of M/M/1 queues receives arrivals at rate %d per hour. Stage service rates are %d and %d per hour. Compute the mean total time in the two-stage system in minutes.", lam, mu1, mu2)
		ex := fmt.Sprintf("Each stage is an M/M/1 queue by Burke's theorem. Stage mean times are 60/(%d-%d) and 60/(%d-%d) minutes, so total time is %.2f minutes.", mu1, lam, mu2, lam, W)
		return mkF2("burke_tandem_total_time", kp, q, W, ex, map[string]int{"lam": lam, "mu1": mu1, "mu2": mu2}, "minutes")
	}
}

func genJacksonOpen(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(5, 50)
		r2 := limit(5, 50)
		p := limit(10, 90)
		lam2 := float64(r2) + float64(p)*float64(r1)/100.0
		q := fmt.Sprintf("An open Jackson network has two nodes. External arrivals are %d per hour at node 1 and %d per hour at node 2. A fraction %d percent of node 1 departures is routed to node 2 and the rest leaves the network. Solve the traffic equation for total arrival rate $\\lambda_2$ at node 2.", r1, r2, p)
		ex := fmt.Sprintf("Node 2 receives external arrivals %d plus routed flow %d percent of %d, which is %.2f. Thus $\\lambda_2 = %d + %.2f = %.2f$ per hour.", r2, p, r1, float64(p)*float64(r1)/100.0, r2, float64(p)*float64(r1)/100.0, lam2)
		return mkF2("jackson_traffic_node2", kp, q, lam2, ex, map[string]int{"r1": r1, "r2": r2, "p": p}, "arrivals per hour")
	case 2:
		r1 := limit(5, 30)
		r2 := limit(5, 30)
		p := limit(10, 90)
		lam2 := float64(r2) + float64(p)*float64(r1)/100.0
		mu2 := int(math.Ceil(lam2)) + limit(2, 30)
		rho := lam2 / float64(mu2)
		q := fmt.Sprintf("An open Jackson network routes a fraction %d percent of node 1 departures to node 2. External arrival rates are %d at node 1 and %d at node 2 per hour. Node 2 has service rate %d per hour. Compute node 2 utilization $\\rho_2 = \\lambda_2/\\mu_2$.", p, r1, r2, mu2)
		ex := fmt.Sprintf("The traffic equation gives $\\lambda_2 = %d + (%d/100)\\times%d = %.2f$. Dividing by service rate %d gives utilization %.2f.", r2, p, r1, lam2, mu2, rho)
		return mkF2("jackson_node_utilization", kp, q, rho, ex, map[string]int{"r1": r1, "r2": r2, "p": p, "mu2": mu2}, "dimensionless")
	default:
		mu1 := limit(10, 60)
		mu2 := limit(10, 60)
		lam1 := limit(1, mu1-1)
		lam2 := limit(1, mu2-1)
		rho1 := float64(lam1) / float64(mu1)
		rho2 := float64(lam2) / float64(mu2)
		bothEmpty := (1.0 - rho1) * (1.0 - rho2)
		q := fmt.Sprintf("An open Jackson network has two single-server nodes with independent product-form stationary distributions. Node 1 has arrival rate %d and service rate %d per hour; node 2 has arrival rate %d and service rate %d per hour. Compute the stationary probability that both nodes are empty.", lam1, mu1, lam2, mu2)
		ex := fmt.Sprintf("Node utilizations are %.4f and %.4f. Product form gives $P(0,0) = (1-\\rho_1)(1-\\rho_2) = %.4f$.", rho1, rho2, bothEmpty)
		return mkF4("jackson_both_empty", kp, q, bothEmpty, ex, map[string]int{"lam1": lam1, "mu1": mu1, "lam2": lam2, "mu2": mu2}, "probability")
	}
}

type mvaMetrics struct {
	throughput float64
	q1         float64
	q2         float64
}

func mvaTwoNode(N, s1, s2 int) mvaMetrics {
	var m mvaMetrics
	for n := 1; n <= N; n++ {
		r1 := float64(s1) * (1.0 + m.q1)
		r2 := float64(s2) * (1.0 + m.q2)
		m.throughput = float64(n) / (r1 + r2)
		m.q1 = m.throughput * r1
		m.q2 = m.throughput * r2
	}
	return m
}

func genClosedGordonNewell(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(1, 10)
		s1 := limit(1, 8)
		s2 := limit(1, 8)
		X := mvaTwoNode(N, s1, s2).throughput
		q := fmt.Sprintf("A closed queueing network has %d customers circulating between two single-server nodes with mean service times %d and %d minutes. Using mean-value analysis, compute the system throughput $X(%d)$ in customers per minute.", N, s1, s2, N)
		ex := fmt.Sprintf("Mean-value analysis iterates $R_i(n) = s_i(1+Q_i(n-1))$, $X(n) = n/(R_1(n)+R_2(n))$ and $Q_i(n)=X(n)R_i(n)$ for n = 1 through %d. The final throughput is %.3f customers per minute.", N, X)
		return mkF3("gn_mva_throughput", kp, q, X, ex, map[string]int{"N": N, "s1": s1, "s2": s2}, "customers per minute")
	case 2:
		N := limit(1, 10)
		s1 := limit(1, 8)
		s2 := limit(1, 8)
		q1 := mvaTwoNode(N, s1, s2).q1
		q := fmt.Sprintf("A closed network has %d circulating customers and two single-server nodes with mean service times %d and %d minutes. Apply mean-value analysis to compute the mean number of customers at node 1, $Q_1(%d)$.", N, s1, s2, N)
		ex := fmt.Sprintf("Running the MVA recursion for n = 1 through %d gives $Q_1(%d) = %.2f$ customers.", N, N, q1)
		return mkF2("gn_mva_node_queue", kp, q, q1, ex, map[string]int{"N": N, "s1": s1, "s2": s2}, "customers")
	default:
		s1 := limit(2, 15)
		s2 := limit(2, 15)
		s3 := limit(2, 15)
		bottleneck := maxInt(s1, maxInt(s2, s3))
		Xmax := 1.0 / float64(bottleneck)
		q := fmt.Sprintf("A closed Gordon-Newell network has three single-server nodes with mean service times %d, %d and %d minutes. As the customer population grows, compute the maximum asymptotic throughput $1/\\max_i s_i$ in customers per minute.", s1, s2, s3)
		ex := fmt.Sprintf("The bottleneck node is the one with largest service time max(%d, %d, %d) = %d minutes, so maximum throughput is 1/%d = %.4f customers per minute.", s1, s2, s3, bottleneck, bottleneck, Xmax)
		return mkF4("gn_bottleneck_throughput", kp, q, Xmax, ex, map[string]int{"s1": s1, "s2": s2, "s3": s3}, "customers per minute")
	}
}

func genKingman(kp int) generator.Problem {
	switch kp {
	case 1:
		mu := limit(10, 60)
		lam := limit(1, mu-1)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			cs2 = 1
		}
		rho := float64(lam) / float64(mu)
		Wq := 60.0 * (rho / (1.0 - rho)) * (float64(ca2+cs2) / 2.0) / float64(mu)
		q := fmt.Sprintf("A G/G/1 queue has arrival rate %d and service rate %d customers per hour, arrival squared coefficient of variation %d and service squared coefficient of variation %d. Apply Kingman's approximation to estimate mean waiting time in queue in minutes.", lam, mu, ca2, cs2)
		ex := fmt.Sprintf("Utilization is $\\rho = %d/%d = %.4f$. Kingman gives $W_q \\approx (\\rho/(1-\\rho))((c_a^2+c_s^2)/2)(1/\\mu) = %.4f$ hours = %.2f minutes.", lam, mu, rho, Wq/60.0, Wq)
		return mkF2("kingman_wq", kp, q, Wq, ex, map[string]int{"lam": lam, "mu": mu, "ca2": ca2, "cs2": cs2}, "minutes")
	case 2:
		mu := limit(10, 60)
		lam := limit(1, mu-1)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			ca2 = 1
		}
		rho := float64(lam) / float64(mu)
		Lq := float64(lam) * (rho / (1.0 - rho)) * (float64(ca2+cs2) / 2.0) / float64(mu)
		q := fmt.Sprintf("A G/G/1 queue has arrival rate %d and service rate %d customers per hour, arrival squared coefficient of variation %d and service squared coefficient of variation %d. Use Kingman's waiting-time approximation and Little's law to estimate mean queue length $L_q$.", lam, mu, ca2, cs2)
		ex := fmt.Sprintf("Kingman gives mean wait in hours and Little's law multiplies by %d. The resulting queue length is $L_q \\approx %d \\times (\\rho/(1-\\rho))((%d+%d)/2)/%d = %.2f$ customers.", lam, lam, ca2, cs2, mu, Lq)
		return mkF2("kingman_lq", kp, q, Lq, ex, map[string]int{"lam": lam, "mu": mu, "ca2": ca2, "cs2": cs2}, "customers")
	default:
		s := limit(1, 20)
		ca2 := limit(0, 4)
		cs2 := limit(0, 4)
		if ca2+cs2 == 0 {
			ca2 = 1
		}
		Wq := 9.0 * (float64(ca2+cs2) / 2.0) * float64(s)
		q := fmt.Sprintf("In heavy traffic a G/G/1 queue operates at utilization 0.9 with mean service time %d minutes, arrival squared coefficient of variation %d and service squared coefficient of variation %d. Use Kingman's approximation to estimate mean queueing time in minutes.", s, ca2, cs2)
		ex := fmt.Sprintf("At $\\rho = 0.9$, $\\rho/(1-\\rho) = 9$. Kingman gives $W_q \\approx 9 \\times ((%d+%d)/2) \\times %d = %.2f$ minutes.", ca2, cs2, s, Wq)
		return mkF2("kingman_heavy_traffic_wq", kp, q, Wq, ex, map[string]int{"s": s, "ca2": ca2, "cs2": cs2}, "minutes")
	}
}
