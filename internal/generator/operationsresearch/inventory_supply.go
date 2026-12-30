package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func inventorySupplyConcepts() []orGen {
	return []orGen{
		{id: "or.inv.eoq", label: "Economic order quantity and square-root law", gen: genEOQ},
		{id: "or.inv.eoq_discounts", label: "Production lot size and quantity discounts", gen: genEOQDiscounts},
		{id: "or.inv.wagner_whitin", label: "Dynamic lot sizing and Wagner-Whitin property", gen: genWagnerWhitin},
		{id: "or.inv.newsvendor", label: "Single-period newsvendor model and critical fractile", gen: genNewsvendor},
		{id: "or.inv.base_stock", label: "Periodic-review base-stock policies", gen: genBaseStock},
		{id: "or.inv.s_s_policy", label: "Fixed ordering costs and (s, S) inventory policies", gen: genSSPolicy},
		{id: "or.inv.qr_safety_stock", label: "Continuous-review (Q, R) policies and safety stock", gen: genQRSafetyStock},
		{id: "or.inv.risk_pooling", label: "Inventory risk pooling and square-root consolidation", gen: genRiskPooling},
		{id: "or.inv.multi_echelon", label: "Multi-echelon serial supply chains and Clark-Scarf", gen: genMultiEchelon},
		{id: "or.inv.bullwhip", label: "Information distortion and the bullwhip effect", gen: genBullwhip},
	}
}

func genEOQ(kp int) generator.Problem {
	switch kp {
	case 1:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		qopt := math.Sqrt(2 * float64(D) * float64(K) / float64(h))
		q := fmt.Sprintf("A retailer faces annual demand %d, fixed ordering cost %d per order and holding cost %d per unit per year. Compute the economic order quantity $\\sqrt{2DK/h}$.", D, K, h)
		ex := fmt.Sprintf("The square-root law gives $\\sqrt{2 \\times %d \\times %d / %d} = %.2f$ units per order.", D, K, h, qopt)
		return mkF2("eoq_order_quantity", kp, q, qopt, ex, map[string]int{"D": D, "K": K, "h": h}, "units")
	case 2:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		cost := math.Sqrt(2 * float64(D) * float64(K) * float64(h))
		q := fmt.Sprintf("Annual demand is %d units, ordering cost is %d per order and holding cost is %d per unit per year. At the economic order quantity, what is the combined annual ordering and holding cost $\\sqrt{2DKh}$?", D, K, h)
		ex := fmt.Sprintf("At the EOQ the ordering and holding components are equal, so their sum is $\\sqrt{2 \\times %d \\times %d \\times %d} = %.2f$ per year.", D, K, h, cost)
		return mkF2("eoq_total_variable_cost", kp, q, cost, ex, map[string]int{"D": D, "K": K, "h": h}, "cost per year")
	default:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		orders := math.Sqrt(float64(D) * float64(h) / (2 * float64(K)))
		q := fmt.Sprintf("With annual demand %d, ordering cost %d per order and holding cost %d per unit per year, how many orders per year are placed under the economic order quantity policy?", D, K, h)
		ex := fmt.Sprintf("The optimal cycle length is $Q/D$, so orders per year are $D/Q = \\sqrt{Dh/(2K)} = \\sqrt{%d \\times %d / (2 \\times %d)} = %.2f$.", D, h, K, orders)
		return mkF2("eoq_orders_per_year", kp, q, orders, ex, map[string]int{"D": D, "K": K, "h": h}, "orders per year")
	}
}

func genEOQDiscounts(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(5, 50)
		p := d + limit(1, 50)
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		epq := math.Sqrt(2 * float64(D) * float64(K) * float64(p) / (float64(h) * float64(p-d)))
		q := fmt.Sprintf("A production lot has annual demand %d, daily demand rate %d, daily production rate %d, setup cost %d and holding cost %d per unit per year. Compute the economic production quantity $\\sqrt{2DKp/(h(p-d))}$.", D, d, p, K, h)
		ex := fmt.Sprintf("The production factor $p/(p-d) = %d/(%d - %d)$ scales the setup cost, giving $\\sqrt{2 \\times %d \\times %d \\times %d / (%d \\times %d)} = %.2f$ units.", p, p, d, D, K, p, h, p-d, epq)
		return mkF2("lot_epq", kp, q, epq, ex, map[string]int{"D": D, "d": d, "p": p, "K": K, "h": h}, "units")
	case 2:
		D := limit(100, 5000)
		P := limit(5, 100)
		K := limit(10, 200)
		h := limit(1, 30)
		Q := limit(10, 500)
		total := float64(D*P) + float64(K*D)/float64(Q) + (float64(h)/100.0)*float64(P)*float64(Q)/2.0
		q := fmt.Sprintf("An all-units quantity discount offers unit price %d. Annual demand is %d, ordering cost is %d and the annual holding rate is %d percent of item value. For an order size of %d units, compute total annual purchase plus ordering plus holding cost.", P, D, K, h, Q)
		ex := fmt.Sprintf("Purchase cost is %d times %d = %d, ordering cost is %d times %d / %d = %.2f and holding cost is (%d/100) times %d times %d / 2 = %.2f. The total is %.2f.", D, P, D*P, K, D, Q, float64(K*D)/float64(Q), h, P, Q, (float64(h)/100.0)*float64(P)*float64(Q)/2.0, total)
		return mkF2("lot_discount_total_cost", kp, q, total, ex, map[string]int{"D": D, "P": P, "K": K, "h": h, "Q": Q}, "cost per year")
	default:
		D := limit(100, 5000)
		Qmin := limit(10, 500)
		K := limit(10, 200)
		orders := (D + Qmin - 1) / Qmin
		cost := orders * K
		q := fmt.Sprintf("A quantity discount requires ordering at least %d units per order. Annual demand is %d and each order costs %d to place. What is the minimum annual ordering cost that qualifies for the discount?", Qmin, D, K)
		ex := fmt.Sprintf("At least ceil(%d / %d) = %d orders are needed, so the ordering cost is %d times %d = %d.", D, Qmin, orders, orders, K, cost)
		return mkInt("lot_discount_ordering_cost", kp, q, cost, ex, map[string]int{"D": D, "Qmin": Qmin, "K": K}, "cost per year")
	}
}

func genWagnerWhitin(kp int) generator.Problem {
	switch kp {
	case 1:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		d3 := limit(1, 30)
		K := limit(20, 200)
		h := limit(1, 10)
		planA := 3 * K
		planB := 2*K + h*d2
		planC := 2*K + h*d3
		planD := K + h*d2 + 2*h*d3
		best := planA
		if planB < best {
			best = planB
		}
		if planC < best {
			best = planC
		}
		if planD < best {
			best = planD
		}
		q := fmt.Sprintf("A three-period lot-sizing problem has demands %d, %d and %d, setup cost %d per production period and holding cost %d per unit per period. With no initial inventory and no backlogging, what is the minimum total setup and holding cost?", d1, d2, d3, K, h)
		ex := fmt.Sprintf("The candidate order schedules cost: every period 3 times %d = %d; order in periods 1 and 2 costs %d + %d times %d = %d; order in periods 1 and 3 costs %d + %d times %d = %d; order only in period 1 costs %d + %d times %d + 2 times %d times %d = %d. The minimum is %d.", K, planA, 2*K, h, d2, planB, 2*K, h, d3, planC, K, h, d2, h, d3, planD, best)
		return mkInt("ww_three_period_cost", kp, q, best, ex, map[string]int{"d1": d1, "d2": d2, "d3": d3, "K": K, "h": h}, "cost")
	case 2:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		K := limit(20, 200)
		h := limit(1, 10)
		cost := K + h*d2
		q := fmt.Sprintf("A lot-sizing plan orders enough in period 1 to cover demands %d in period 1 and %d in period 2. Setup cost is %d and holding cost is %d per unit per period. What are the setup and holding costs of this plan?", d1, d2, K, h)
		ex := fmt.Sprintf("One setup costs %d and the %d units for period 2 are held for one period at cost %d times %d = %d. Total cost is %d.", K, d2, h, d2, h*d2, cost)
		return mkInt("ww_two_period_plan_cost", kp, q, cost, ex, map[string]int{"d1": d1, "d2": d2, "K": K, "h": h}, "cost")
	default:
		T := limit(6, 40)
		k := limit(2, 6)
		if k > T {
			k = T
		}
		ctx := pickStr([]string{"lot-sizing plan", "production schedule", "order calendar", "inventory plan", "replenishment schedule"})
		count := chooseInt(T-1, k-1)
		q := fmt.Sprintf("In a %d-period %s with zero initial inventory, an order must occur in period 1. How many zero-inventory-ordering schedules contain exactly %d order periods in total?", T, ctx, k)
		ex := fmt.Sprintf("Period 1 is fixed as an order period, so choose the remaining %d order periods from the other %d periods: C(%d, %d) = %d.", k-1, T-1, T-1, k-1, count)
		return mkInt("ww_order_schedule_count", kp, q, count, ex, map[string]int{"T": T, "k": k}, "schedules")
	}
}

func genNewsvendor(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(5, 100)
		s := limit(0, c-1)
		p := c + limit(1, 100)
		fractile := float64(p-c) / float64(p-s)
		q := fmt.Sprintf("A newsvendor buys at unit cost %d, sells at price %d and salvages unsold units for %d. Compute the critical fractile $C_u/(C_u + C_o)$.", c, p, s)
		ex := fmt.Sprintf("The underage cost is %d - %d = %d and the overage cost is %d - %d = %d. The critical fractile is %d / (%d + %d) = %.4f.", p, c, p-c, c, s, c-s, p-c, p-c, c-s, fractile)
		return mkF4("newsvendor_fractile", kp, q, fractile, ex, map[string]int{"c": c, "p": p, "s": s}, "dimensionless")
	case 2:
		N := limit(10, 80)
		c := limit(5, 100)
		s := limit(0, c-1)
		p := c + limit(1, 100)
		fractile := float64(p-c) / float64(p-s)
		Q := int(math.Ceil(float64(N) * fractile))
		q := fmt.Sprintf("Demand is equally likely to be any integer from 1 through %d. Unit cost is %d, selling price is %d and salvage value is %d. Using the critical fractile, what order quantity is optimal?", N, c, p, s)
		ex := fmt.Sprintf("The critical fractile is (%d - %d)/(%d - %d) = %.4f. Multiplying by %d and rounding up gives ceil(%.2f) = %d units.", p, c, p, s, fractile, N, float64(N)*fractile, Q)
		return mkInt("newsvendor_uniform_quantity", kp, q, Q, ex, map[string]int{"N": N, "c": c, "p": p, "s": s}, "units")
	default:
		N := limit(5, 60)
		Q := limit(2, N)
		co := limit(1, 50)
		cost := float64(co) * float64(Q*(Q-1)) / (2 * float64(N))
		q := fmt.Sprintf("Demand is uniformly distributed on the integers 1 through %d. A newsvendor orders %d units and incurs an overage cost of %d per unsold unit. What is the expected overage cost?", N, Q, co)
		ex := fmt.Sprintf("For uniform demand on 1 through %d, the expected leftover units are $Q(Q-1)/(2N) = %d \\times %d / (2 \\times %d) = %.4f$. Multiplying by the overage cost %d gives %.2f.", N, Q, Q-1, N, float64(Q*(Q-1))/(2*float64(N)), co, cost)
		return mkF2("newsvendor_expected_overage", kp, q, cost, ex, map[string]int{"N": N, "Q": Q, "co": co}, "cost")
	}
}

func genBaseStock(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(5, 100)
		L := limit(1, 12)
		sigma := limit(2, 30)
		z := limit(1, 3)
		S := float64(d*L) + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("A periodic-review base-stock policy faces deterministic demand %d per period, lead time %d periods, demand standard deviation %d per period and safety factor %d. Compute the base-stock level $dL + z\\sigma\\sqrt{L}$.", d, L, sigma, z)
		ex := fmt.Sprintf("Lead-time demand is %d times %d = %d and safety stock is %d times %d times sqrt(%d) = %.2f. Their sum is %.2f.", d, L, d*L, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), S)
		return mkF2("basestock_level_stochastic", kp, q, S, ex, map[string]int{"d": d, "L": L, "sigma": sigma, "z": z}, "units")
	case 2:
		S := limit(50, 500)
		H := limit(0, S-1)
		P := limit(0, S-1-H)
		order := S - H - P
		q := fmt.Sprintf("A base-stock policy has order-up-to level %d. Current on-hand inventory is %d units and %d units are already on order in the pipeline. What quantity should be ordered now?", S, H, P)
		ex := fmt.Sprintf("The inventory position is on hand plus pipeline, %d + %d = %d. Ordering up to %d requires %d - %d = %d units.", H, P, H+P, S, S, H+P, order)
		return mkInt("basestock_order_quantity", kp, q, order, ex, map[string]int{"S": S, "H": H, "P": P}, "units")
	default:
		d := limit(5, 100)
		L := limit(1, 12)
		R := limit(1, 6)
		S := d * (L + R)
		q := fmt.Sprintf("A deterministic periodic-review base-stock policy has demand %d per period, lead time %d periods and review period %d periods. What order-up-to level covers the full risk period?", d, L, R)
		ex := fmt.Sprintf("The risk period is L + R = %d + %d = %d periods, so the base-stock level is %d times %d = %d units.", L, R, L+R, d, L+R, S)
		return mkInt("basestock_deterministic_level", kp, q, S, ex, map[string]int{"d": d, "L": L, "R": R}, "units")
	}
}

func genSSPolicy(kp int) generator.Problem {
	switch kp {
	case 1:
		x := limit(10, 100)
		s := x + limit(1, 50)
		S := s + limit(1, 100)
		order := S - x
		q := fmt.Sprintf("An (s, S) inventory policy has reorder point %d and order-up-to level %d. The current inventory position is %d and a demand review triggers an order. How many units are ordered?", s, S, x)
		ex := fmt.Sprintf("Because %d is below the reorder point %d, the policy orders up to %d, giving %d - %d = %d units.", x, s, S, S, x, order)
		return mkInt("ss_order_quantity", kp, q, order, ex, map[string]int{"s": s, "S": S, "x": x}, "units")
	case 2:
		d := limit(5, 100)
		L := limit(1, 12)
		ss := limit(0, 100)
		s := d*L + ss
		q := fmt.Sprintf("A continuous-review (s, S) policy sets the reorder point from lead-time demand plus safety stock. Demand is %d units per period, lead time is %d periods and safety stock is %d units. Compute the reorder point $s$.", d, L, ss)
		ex := fmt.Sprintf("Lead-time demand is %d times %d = %d, so the reorder point is %d + %d = %d.", d, L, d*L, d*L, ss, s)
		return mkInt("ss_reorder_point", kp, q, s, ex, map[string]int{"d": d, "L": L, "ss": ss}, "units")
	default:
		K := limit(10, 200)
		D := limit(100, 5000)
		Q := limit(10, 500)
		cost := float64(K*D) / float64(Q)
		q := fmt.Sprintf("An inventory policy orders %d units at a time. Annual demand is %d and each order has fixed cost %d. Compute the annual ordering cost $KD/Q$.", Q, D, K)
		ex := fmt.Sprintf("Orders per year are %d / %d = %.4f, each costing %d, so annual ordering cost is %.2f.", D, Q, float64(D)/float64(Q), K, cost)
		return mkF2("ss_annual_ordering_cost", kp, q, cost, ex, map[string]int{"K": K, "D": D, "Q": Q}, "cost per year")
	}
}

func genQRSafetyStock(kp int) generator.Problem {
	switch kp {
	case 1:
		z := limit(1, 3)
		sigma := limit(2, 30)
		L := limit(1, 16)
		ss := float64(z*sigma) * math.Sqrt(float64(L))
		q := fmt.Sprintf("A continuous-review (Q, R) policy uses safety factor %d, per-period demand standard deviation %d and lead time %d periods. Compute the safety stock $z\\sigma\\sqrt{L}$.", z, sigma, L)
		ex := fmt.Sprintf("The lead-time standard deviation is $\\sigma\\sqrt{L} = %d\\sqrt{%d} = %.2f$, so safety stock is %d times that or %.2f units.", sigma, L, float64(sigma)*math.Sqrt(float64(L)), z, ss)
		return mkF2("qr_safety_stock", kp, q, ss, ex, map[string]int{"z": z, "sigma": sigma, "L": L}, "units")
	case 2:
		d := limit(5, 100)
		L := limit(1, 12)
		z := limit(1, 3)
		sigma := limit(2, 30)
		R := float64(d*L) + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("A (Q, R) policy has mean demand %d per period, lead time %d periods, demand standard deviation %d per period and safety factor %d. Compute the reorder point $R = dL + z\\sigma\\sqrt{L}$.", d, L, sigma, z)
		ex := fmt.Sprintf("Lead-time demand is %d times %d = %d and safety stock is %d times %d times sqrt(%d) = %.2f, so R = %.2f.", d, L, d*L, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), R)
		return mkF2("qr_reorder_point", kp, q, R, ex, map[string]int{"d": d, "L": L, "z": z, "sigma": sigma}, "units")
	default:
		Q := limit(20, 500)
		z := limit(1, 3)
		sigma := limit(2, 30)
		L := limit(1, 12)
		avg := float64(Q)/2.0 + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("A (Q, R) policy orders %d units at a time and carries safety stock with factor %d, per-period standard deviation %d and lead time %d periods. Compute average inventory $Q/2 + z\\sigma\\sqrt{L}$.", Q, z, sigma, L)
		ex := fmt.Sprintf("Cycle stock is %d / 2 = %.2f and safety stock is %d times %d times sqrt(%d) = %.2f, giving average inventory %.2f.", Q, float64(Q)/2.0, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), avg)
		return mkF2("qr_average_inventory", kp, q, avg, ex, map[string]int{"Q": Q, "z": z, "sigma": sigma, "L": L}, "units")
	}
}

func genRiskPooling(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(2, 25)
		z := limit(1, 3)
		sigma := limit(5, 100)
		ss := float64(z*sigma) * math.Sqrt(float64(k))
		q := fmt.Sprintf("A firm consolidates %d identical independent sites. Each site has demand standard deviation %d and the firm uses safety factor %d. Compute the pooled safety stock $z\\sigma\\sqrt{k}$.", k, sigma, z)
		ex := fmt.Sprintf("Pooled demand standard deviation is $\\sigma\\sqrt{k} = %d\\sqrt{%d} = %.2f$, so safety stock is %d times that or %.2f units.", sigma, k, float64(sigma)*math.Sqrt(float64(k)), z, ss)
		return mkF2("pooling_safety_stock", kp, q, ss, ex, map[string]int{"k": k, "z": z, "sigma": sigma}, "units")
	case 2:
		k := limit(2, 25)
		z := limit(1, 3)
		sigma := limit(5, 100)
		saving := float64(z*sigma) * (float64(k) - math.Sqrt(float64(k)))
		q := fmt.Sprintf("A firm consolidates %d identical independent sites, each with demand standard deviation %d, using safety factor %d. How much safety stock is saved by pooling compared with keeping separate safety stocks at every site?", k, sigma, z)
		ex := fmt.Sprintf("Separate safety stock is %d times %d times %d = %.2f, pooled safety stock is %d times %d times sqrt(%d) = %.2f and the saving is %.2f units.", k, z, sigma, float64(k*z*sigma), z, sigma, k, float64(z*sigma)*math.Sqrt(float64(k)), saving)
		return mkF2("pooling_safety_saving", kp, q, saving, ex, map[string]int{"k": k, "z": z, "sigma": sigma}, "units")
	default:
		k := limit(2, 25)
		sigma := limit(5, 100)
		mu := limit(50, 500)
		cv := 100.0 * float64(sigma) / (float64(mu) * math.Sqrt(float64(k)))
		q := fmt.Sprintf("Demand at each of %d independent sites has mean %d and standard deviation %d. After pooling all sites, what is the coefficient of variation of pooled demand, expressed in percent?", k, mu, sigma)
		ex := fmt.Sprintf("Pooled mean is %d times %d and pooled standard deviation is %d times sqrt(%d). The pooled coefficient of variation is %.2f percent.", k, mu, sigma, k, cv)
		return mkF2("pooling_cv_percent", kp, q, cv, ex, map[string]int{"k": k, "mu": mu, "sigma": sigma}, "percent")
	}
}

func genMultiEchelon(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := limit(1, 20)
		l2 := limit(1, 20)
		l3 := limit(1, 20)
		total := l1 + l2 + l3
		q := fmt.Sprintf("A three-echelon serial supply chain has stage lead times %d, %d and %d periods. What is the total supply-chain lead time from raw material to customer?", l1, l2, l3)
		ex := fmt.Sprintf("Lead times add along a serial chain, so the total is %d + %d + %d = %d periods.", l1, l2, l3, total)
		return mkInt("echelon_total_lead_time", kp, q, total, ex, map[string]int{"l1": l1, "l2": l2, "l3": l3}, "periods")
	case 2:
		d := limit(5, 100)
		l1 := limit(1, 15)
		l2 := limit(1, 15)
		pipe := d * (l1 + l2)
		q := fmt.Sprintf("A two-stage serial supply chain carries constant demand %d units per period. Upstream stage lead time is %d periods and downstream stage lead time is %d periods. How many units are in the pipeline across both stages?", d, l1, l2)
		ex := fmt.Sprintf("Total lead time is %d + %d = %d periods, so pipeline inventory is %d times %d = %d units.", l1, l2, l1+l2, d, l1+l2, pipe)
		return mkInt("echelon_pipeline_inventory", kp, q, pipe, ex, map[string]int{"d": d, "l1": l1, "l2": l2}, "units")
	default:
		z := limit(1, 3)
		v1 := limit(1, 40)
		L1 := limit(1, 12)
		v2 := limit(1, 40)
		L2 := limit(1, 12)
		varSum := float64(v1*L1 + v2*L2)
		S := float64(z) * math.Sqrt(varSum)
		q := fmt.Sprintf("A two-echelon serial chain has independent stage demand-rate variances %d and %d with corresponding lead times %d and %d periods. With safety factor %d, compute total echelon safety stock $z\\sqrt{v_1L_1 + v_2L_2}$.", v1, v2, L1, L2, z)
		ex := fmt.Sprintf("Lead-time demand variance is %d times %d plus %d times %d = %.0f, whose square root is %.2f. Multiplying by safety factor %d gives %.2f units.", v1, L1, v2, L2, varSum, math.Sqrt(varSum), z, S)
		return mkF2("echelon_safety_stock", kp, q, S, ex, map[string]int{"z": z, "v1": v1, "L1": L1, "v2": v2, "L2": L2}, "units")
	}
}

func genBullwhip(kp int) generator.Problem {
	switch kp {
	case 1:
		L := limit(1, 20)
		p := limit(2, 30)
		ratio := 1.0 + 2.0*float64(L)/float64(p) + 2.0*float64(L*L)/float64(p*p)
		ctx := pickStr([]string{"retail supply chain", "distribution channel", "manufacturing pipeline", "wholesale network", "logistics channel"})
		q := fmt.Sprintf("In a %s, an order-up-to policy uses a %d-period moving average forecast and a lead time of %d periods. Under the Chen bullwhip formula $1 + 2L/p + 2L^2/p^2$, what is the variance amplification ratio of orders to demand?", ctx, p, L)
		ex := fmt.Sprintf("Substituting p = %d and L = %d gives $1 + 2(%d)/%d + 2(%d)^2/%d^2 = %.2f$.", p, L, L, p, L, p, ratio)
		return mkF2("bullwhip_ma_ratio", kp, q, ratio, ex, map[string]int{"L": L, "p": p}, "ratio")
	case 2:
		a := limit(10, 90)
		d := limit(10, 200)
		f := limit(10, 200)
		next := (float64(a*d) + float64((100-a)*f)) / 100.0
		q := fmt.Sprintf("An exponential-smoothing forecast has smoothing parameter %d percent. Current demand is %d units and the previous forecast was %d units. Compute the updated forecast $\\alpha D_t + (1-\\alpha)F_{t-1}$.", a, d, f)
		ex := fmt.Sprintf("The update is (%d/100) times %d plus (%d/100) times %d = %.2f units.", a, d, 100-a, f, next)
		return mkF2("bullwhip_exp_smoothing", kp, q, next, ex, map[string]int{"a": a, "d": d, "f": f}, "units")
	default:
		v := limit(10, 200)
		L := limit(1, 20)
		p := limit(2, 30)
		orderVar := float64(v) * (1.0 + 2.0*float64(L)/float64(p) + 2.0*float64(L*L)/float64(p*p))
		q := fmt.Sprintf("Demand variance per period is %d. A moving average of %d periods feeds an order-up-to policy with lead time %d periods. Compute the variance of orders using the amplification formula $v(1 + 2L/p + 2L^2/p^2)$.", v, p, L)
		ex := fmt.Sprintf("The amplification factor is $1 + 2(%d)/%d + 2(%d)^2/%d^2 = %.4f$. Multiplying by demand variance %d gives %.2f.", L, p, L, p, 1.0+2.0*float64(L)/float64(p)+2.0*float64(L*L)/float64(p*p), v, orderVar)
		return mkF2("bullwhip_order_variance", kp, q, orderVar, ex, map[string]int{"v": v, "L": L, "p": p}, "variance")
	}
}
