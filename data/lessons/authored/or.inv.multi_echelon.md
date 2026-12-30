# Multi-echelon serial supply chains and Clark-Scarf

A multi-echelon supply chain links successive inventory stages, such as factory, central warehouse and retail store, where each stage replenishes the next with a lead time. Lead times add along the chain and demand uncertainty at downstream customers propagates upstream over cumulative lead times. Clark-Scarf decomposition solves certain serial stochastic inventory problems by transforming echelon inventory variables and separating the stages into a single-stage dynamic program.

## Definition and notation

Consider a serial chain of stages $1, \dots, m$ with stage lead times $L_1, \dots, L_m$ measured in periods. The total supply-chain lead time from upstream supply to the final customer is the sum
$$L_{\text{tot}} = \sum_{i=1}^m L_i.$$
Demand rate is $d$ units per period. Pipeline inventory carried between stages over lead times $L_1$ and $L_2$ is $d(L_1 + L_2)$. At stage $i$, echelon inventory includes local stock at stage $i$ and all downstream stock, while local inventory includes only stock physically at that stage.

For a two-stage serial chain with independent stage demand-rate variances $v_1$ and $v_2$ and corresponding lead times $L_1$ and $L_2$, echelon lead-time demand variance is
$$\operatorname{Var}_L = v_1 L_1 + v_2 L_2,$$
and safety stock with safety factor $z$ is
$$SS = z\sqrt{v_1 L_1 + v_2 L_2}.$$

## Assumptions and derivation

The serial multi-echelon model assumes a linear chain of stages, deterministic stage lead times, stationary demand and no capacity or lot-sizing constraints in the basic echelon base-stock version. It assumes each stage can place orders with its upstream supplier and that information about downstream demand is available for echelon inventory accounting. Clark-Scarf decomposition requires a specific separable cost structure and no batch-ordering constraints; with fixed order costs or capacity limits, the decomposition no longer applies directly.

Lead times add along a serial chain because a replenishment must traverse every upstream stage before reaching the downstream stage. If stage 1 takes $L_1$ periods to replenish stage 2 and stage 2 takes $L_2$ periods to replenish stage 3, an order triggered at stage 3 sees a total replenishment delay of $L_1 + L_2$ or more depending on which stage holds the trigger. In deterministic flow, pipeline inventory equals throughput times the total time spent in the pipeline, giving $d$ times total lead time by Little's law.

Variance of lead-time demand aggregates independent variance contributions across stages. If stage $i$ contributes variance $v_i$ per period over $L_i$ periods of exposure, the combined variance is the sum $v_i L_i$. Standard deviation is the square root and safety stock at service factor $z$ is proportional to that standard deviation. This aggregation is why long multi-stage chains need larger buffers unless information sharing or postponement reduces effective lead times.

Clark-Scarf transformation defines echelon inventory position at each stage as local inventory position plus all downstream inventory and scheduled receipts. In the echelon variables, ordering decisions decouple into single-stage inventory problems solved backward from the most downstream stage. For deterministic and stationary cases, the optimal echelon base-stock levels satisfy newsvendor-type critical fractile conditions at each stage.

## Algorithm and worked example

To analyze a serial chain, sum stage lead times to obtain total lead time, compute pipeline inventory as demand rate times lead time, then aggregate stage variance exposures $v_i L_i$, take the square root and multiply by the safety factor. For full dynamic optimization, transform to echelon inventory variables, solve the most downstream stage's single-stage problem and work backward through upstream stages using the Clark-Scarf decomposition.

Worked example. A three-echelon serial supply chain has stage lead times $L_1 = 2$, $L_2 = 3$ and $L_3 = 4$ periods. Total lead time is
$$L_{\text{tot}} = 2 + 3 + 4 = 9 \text{ periods}.$$
With constant demand $d = 50$ units per period, pipeline inventory across the first two stages is
$$50 \times (2 + 3) = 50 \times 5 = 250 \text{ units}.$$

For a two-echelon chain, suppose stage variance inputs are $v_1 = 10$ with $L_1 = 2$ and $v_2 = 15$ with $L_2 = 3$ and safety factor $z = 2$. Lead-time variance is
$$v_1 L_1 + v_2 L_2 = 10 \times 2 + 15 \times 3 = 20 + 45 = 65.$$
The standard deviation is $\sqrt{65} \approx 8.062$, so safety stock is
$$SS = 2 \times \sqrt{65} \approx 16.12 \text{ units}.$$

## Counterexample

Treating each echelon as an independent single-stage inventory system ignores that downstream demand is served from upstream stock and that lead times compound. If each stage sets safety stock using only its own local lead time and local demand variance, total chain safety stock can be insufficient during correlated demand surges. Conversely, summing independent safety stocks at every stage can overstock because a unit of echelon safety stock at an upstream stage buffers multiple downstream positions in a serial chain.

A second failure is applying Clark-Scarf decomposition when fixed ordering costs exist at stages. The decomposition assumes separable stage costs without batch setup charges. With fixed order costs, echelon base-stock policies are generally not optimal and the problem becomes a multi-echelon lot-sizing problem.

## Common mistakes

Students often add stage standard deviations instead of aggregating variances $v_i L_i$ before taking the square root. Standard deviations do not add unless random variables are perfectly correlated. Another mistake uses only the local lead time $L_i$ for an upstream stage when downstream exposure actually spans cumulative lead time.

A frequent conceptual error confuses pipeline inventory with safety stock. Pipeline inventory is in-transit stock equal to demand rate times lead time, while safety stock is extra buffer held against uncertainty. Finally, treating echelon holding cost as the same as local holding cost distorts stage tradeoffs; echelon cost accounts for value added across stages.

## Related concepts

Multi-echelon serial chains extend base-stock policies and risk pooling across stages. They connect to the bullwhip effect because lead times and forecasting amplify orders upstream and to discrete-event simulation when exact Clark-Scarf assumptions fail under capacity or batch constraints.
