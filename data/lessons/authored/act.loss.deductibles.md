# Ordinary and franchise deductibles and loss elimination

Deductibles require the policyholder to bear the first portion of each loss, reducing both the number and size of small claims. An ordinary deductible subtracts a fixed amount from each loss above the attachment, while a franchise deductible pays the full loss once it exceeds the threshold. Expected insurer payments and the loss elimination ratio quantify the effect of deductible design on insurance costs.

## Expected payment with an ordinary deductible

With an ordinary deductible $d$, the insurer pays $Y=(X-d)_+=\max(X-d,0)$ for a per-loss ground-up severity $X$. For exponential severity with mean $\theta$, the memoryless property gives $\mathrm{E}[Y]=\mathrm{E}[(X-d)_+]=\int_d^\infty(x-d)\theta^{-1}e^{-x/\theta}\,dx=\theta e^{-d/\theta}$. If the expected annual claim count is $n$, expected aggregate insurer payment is $n\theta e^{-d/\theta}$. With $n=50$, $\theta=1{,}000$ and $d=200$, expected payment per claim is $1{,}000e^{-0.2}=818.73$ and annual expected payment is $50(818.73)=40{,}936.53$.

## Expected payment with a franchise deductible

Under a franchise deductible, the insurer pays the full loss $X$ if $X>d$ and pays zero if $X\le d$. Thus the payment is $X\mathbf{1}_{X>d}$ and its expectation for exponential severity is $\int_d^\infty x\theta^{-1}e^{-x/\theta}\,dx=(d+\theta)e^{-d/\theta}$. Multiplying by expected claim count $n$ gives annual expected payment $n(d+\theta)e^{-d/\theta}$. With $n=50$, $\theta=1{,}000$ and $d=200$, this is $50(1{,}200)e^{-0.2}=60{,}000(0.818731)=49{,}123.88$, which is higher than the ordinary deductible payment because the insured loss above the threshold receives the full amount rather than only the excess.

## Loss elimination ratio under exponential severity

The loss elimination ratio measures the fraction of ground-up expected loss removed by a deductible: $\mathrm{LER}=\mathrm{E}[X]-\mathrm{E}[(X-d)_+]/\mathrm{E}[X]$ for a loss or the analogous reduction for limited losses. For exponential severity, $\mathrm{LER}=1-e^{-d/\theta}$. With $\theta=1{,}000$ and $d=200$, $\mathrm{LER}=1-e^{-0.2}=1-0.818731=0.181269$, so the deductible eliminates about 18.13 percent of expected loss. The LER increases with $d/\theta$ and approaches one as the deductible grows large relative to the mean loss, but it does so at a decreasing rate.

## Definition and notation

For a nonnegative ground-up loss $X$, an ordinary deductible $d\ge0$ makes the insurer payment $Y_{\text{ord}}=(X-d)_+=\max(X-d,0)$. A franchise deductible pays $Y_{\text{fran}}=X\mathbf{1}_{X>d}$. The loss elimination ratio for a deductible is $\mathrm{LER}=(\mathrm{E}[X]-\mathrm{E}[Y])/\mathrm{E}[X]$ when $\mathrm{E}[X]>0$ and $Y$ is the retained insured payment. For exponential severity with mean $\theta>0$, $\mathrm{E}[(X-d)_+]=\theta e^{-d/\theta}$, $\mathrm{E}[X\mathbf{1}_{X>d}]=(d+\theta)e^{-d/\theta}$, and $\mathrm{LER}=1-e^{-d/\theta}$. Deductibles require $d\ge0$ and finite means.

## Assumptions and scope

- Deductibles apply separately to each loss or claim unless a different aggregate deductible is specified.
- Severity has a known ground-up distribution, exponential with mean $\theta$ in the closed-form examples, and claim count is independent of severity.
- The ordinary deductible payment is capped only by the loss amount above $d$; policy limits are considered separately unless added to the contract.
- The loss elimination ratio uses ground-up expected loss in the denominator and requires positive expected severity.

## Derivation

For any nonnegative $X$, $\mathrm{E}[(X-d)_+]=\int_d^\infty\Pr(X>t)\,dt=\int_d^\infty(x-d)f_X(x)\,dx$. For exponential survival $\Pr(X>t)=e^{-t/\theta}$, the survival integral gives $\int_d^\infty e^{-t/\theta}\,dt=\theta e^{-d/\theta}$. For the franchise payment, $\mathrm{E}[X\mathbf{1}_{X>d}]=\int_d^\infty x\theta^{-1}e^{-x/\theta}\,dx$; integrating by parts or writing $x=(x-d)+d$ yields $\theta e^{-d/\theta}+d e^{-d/\theta}=(d+\theta)e^{-d/\theta}$. The LER is $(\theta-\theta e^{-d/\theta})/\theta=1-e^{-d/\theta}$ for decomposable loss expectation; multiplying expected claim count by the per-claim expectation gives annual aggregate expected payments.

## Worked example

Let expected claim count be $n=50$, exponential severity mean $\theta=1{,}000$ and deductible $d=200$. For an ordinary deductible, expected insurer payment per loss is $\theta e^{-d/\theta}=1{,}000e^{-0.2}=818.73$, and annual aggregate expected payment is $50(818.73)=40{,}936.53$. For a franchise deductible, expected payment per loss is $(d+\theta)e^{-d/\theta}=1{,}200(0.818731)=982.48$, giving annual expected payment $49{,}123.88$. The ground-up expected annual loss is $50(1{,}000)=50{,}000$, so the ordinary deductible LER is $1-e^{-0.2}=0.181269$, and the eliminated loss is $50{,}000-40{,}936.53=9{,}063.47$.

## Counterexample

The shortcut formulas in $d$ and $\theta$ require the exponential memoryless severity. For a uniform severity on $[0,M]$, an ordinary deductible $d<M$ has expected payment $\int_d^M(x-d)/(M)\,dx=(M-d)^2/(2M)$, not $\theta e^{-d/\theta}$. Using the exponential formula with $\theta=M/2$ and $d=M/4$ can give a very different answer because exponential severity has infinite right support while uniform severity is bounded. Another failure is to apply a per-claim deductible to aggregate annual losses; if a policy has three small claims below $d$, an aggregate deductible may pay on the sum even though no single claim exceeds the per-claim threshold. Finally, if $d$ exceeds the maximum possible loss, the ordinary payment is zero, while the exponential formula remains positive for every finite $d$.

## Common mistake

A common mistake is to assume the franchise deductible payment equals the ordinary payment plus $d$; it is $X$ on $X>d$, which equals the ordinary payment $X-d$ plus $d$, so conditional on exceeding $d$ it is larger by $d$, but the unconditional expectation differs by $d e^{-d/\theta}$ because the probability of exceeding $d$ is $e^{-d/\theta}$. Another error is to write the LER as $d/\theta$ or as $d/\mathrm{E}[X]$; the exponential LER is $1-e^{-d/\theta}$, which is nonlinear and less than $d/\theta$ for positive $d/\theta$. Finally, forgetting to multiply a per-claim expectation by the expected claim count gives a per-claim number when the question asks for an annual aggregate amount.

## Related concepts

This lesson builds on Claim frequency and severity distributions. It provides the foundation for Policy limits, coinsurance and limited expected value.
