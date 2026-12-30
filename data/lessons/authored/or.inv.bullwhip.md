# Information distortion and the bullwhip effect

The bullwhip effect describes the amplification of demand variability as orders move upstream along a supply chain. Small fluctuations in retail sales can produce much larger fluctuations in distributor, manufacturer and supplier orders. Causes include demand signal processing with moving-average or exponential-smoothing forecasts, order batching, price promotions and rationing or gaming during shortages. Even without batching, an order-up-to policy using a smoothed forecast over a multi-period lead time amplifies variance.

## Definition and notation

Let $D_t$ be demand in period $t$ with variance $\sigma_D^2$ and let $q_t$ be orders placed by a stage. The bullwhip ratio is
$$\frac{\operatorname{Var}(q_t)}{\operatorname{Var}(D_t)}.$$
Under a stationary demand process and an order-up-to policy whose forecast is a moving average of the last $p$ observations, with replenishment lead time $L$ periods, the Chen formula gives
$$\frac{\operatorname{Var}(q)}{\operatorname{Var}(D)} = 1 + \frac{2L}{p} + \frac{2L^2}{p^2}.$$
For exponential smoothing with smoothing parameter $\alpha \in (0,1]$, updated forecasts satisfy
$$F_t = \alpha D_t + (1-\alpha) F_{t-1},$$
where $t$ indexes the current period and $F_{t-1}$ is the previous forecast. If order variance is being computed from demand variance $v$, then $\operatorname{Var}(q) = v(1 + 2L/p + 2L^2/p^2)$.

## Assumptions and derivation

The moving-average amplification formula assumes stationary independent demand, an order-up-to policy that sets orders to forecast lead-time demand plus a constant safety stock, a moving average of $p$ periods and a deterministic lead time $L$. It ignores capacity constraints, batching and promotions, so it is a lower-bound model for amplification arising solely from forecasting and lead time. Exponential smoothing assumes a fixed smoothing constant and stationary demand with no trend or seasonality.

The amplification arises because the order-up-to level is recalculated from the forecast every period. With a moving average of length $p$, a single demand shock affects the forecast for $p$ periods. During lead time $L$, the order must also cover expected demand over $L$ future periods, so the shock influences both the updated forecast and the pipeline coverage. Computing the variance of the resulting moving linear combination of past demands yields the coefficients: each past observation enters the order with weight $1/p$ for forecast updates and extra weight for the lead-time replenishment and summing squared coefficients gives the formula. As $p \to \infty$ (heavy smoothing) or $L \to 0$, the ratio tends to 1 and amplification disappears. As $L$ grows, both the linear and quadratic terms increase the ratio.

Exponential smoothing replaces the uniform moving-average weights with geometrically decaying weights. The update equation is a weighted average of current demand and previous forecast, so a demand shock fades gradually. Forecast updates feed into orders immediately, which is one channel of the bullwhip effect; order batching and price-driven forward buying add further variance not captured by smoothing alone.

## Algorithm and worked example

To evaluate bullwhip amplification under moving-average forecasting, identify $p$ and $L$, compute the ratio $1 + 2L/p + 2L^2/p^2$ and multiply demand variance by that ratio to get order variance. To update an exponential-smoothing forecast, apply the weighted average of current demand and previous forecast. To reduce the effect, shorten lead time $L$, smooth less aggressively when noise is high, share point-of-sale demand information and eliminate batching and promotions.

Worked example. A retailer uses a $p = 6$ period moving-average forecast with a lead time of $L = 3$ periods. The variance amplification ratio is
$$1 + \frac{2(3)}{6} + \frac{2(3)^2}{6^2} = 1 + 1 + \frac{18}{36} = 2.50.$$
If demand variance is $v = 50$, order variance is $50 \times 2.50 = 125$.

For exponential smoothing, suppose smoothing parameter is 20 percent, current demand is 120 units and the previous forecast was 100 units. The updated forecast is
$$F_t = 0.20 \times 120 + 0.80 \times 100 = 24 + 80 = 104 \text{ units}.$$

## Counterexample

The formula is not a universal law for every supply chain. If a manufacturer uses vendor-managed inventory with direct access to retail point-of-sale data and produces to a level schedule, orders may have variance close to demand variance even when $L$ is long, because information distortion is removed. Conversely, a supply chain with zero forecasting distortion can still exhibit bullwhip if customers batch orders at month end or buy forward during price promotions. The moving-average formula models only the demand-signal-processing channel.

A second counterexample to naive smoothing intuition is treating variance ratio as a standard deviation ratio. A ratio of 2.25 means variance doubles and a half, while standard deviation increases only by a factor $\sqrt{2.25} = 1.5$. Comparing standard deviations directly understates the variance explosion.

## Common mistakes

Students often swap $p$ and $L$ in the formula, treating the averaging window as lead time. Lead time $L$ multiplies pipeline coverage and appears in both linear and quadratic terms, while $p$ is the number of periods averaged. Another error computes $\operatorname{Var}(q) = \sigma_D \times \text{ratio}$ using standard deviation instead of variance.

In exponential smoothing, a common error writes $F_t = (1-\alpha)D_t + \alpha F_{t-1}$, which reverses the weights. With $\alpha$ near one the forecast should respond strongly to current demand, so current demand receives weight $\alpha$. Finally, assuming the bullwhip formula captures promotions and batching overstates how much forecast smoothing alone explains.

## Related concepts

The bullwhip effect connects forecasting and base-stock replenishment to multi-echelon supply chains. It builds on variance of linear combinations of random variables and on order-up-to policies and it motivates information sharing, lead-time reduction and vendor-managed inventory in supply-chain design.
