# Policy limits, coinsurance and limited expected value

Policy limits cap the insurer's payment on a loss, protecting against severe individual claims, while coinsurance shares the loss between insurer and policyholder. Combining deductibles, limits and coinsurance gives a layered payment function. Limited expected value $E[X\wedge u]$ is the basic building block for pricing limits and for computing stop-loss premiums and reinsurance layers.

## Limited expected value for a policy limit

The limited expected value of a ground-up loss $X$ at limit $u$ is $\mathrm{E}[X\wedge u]=\mathrm{E}[\min(X,u)]$. For exponential severity with mean $\theta$, $\mathrm{E}[X\wedge u]=\int_0^u(1-e^{-x/\theta})\,dx=\theta(1-e^{-u/\theta})$, or equivalently $\mathrm{E}[X]-\mathrm{E}[(X-u)_+]=\theta-\theta e^{-u/\theta}$. With $\theta=1{,}000$ and $u=500$, $\mathrm{E}[X\wedge u]=1{,}000(1-e^{-0.5})=1{,}000(0.393469)=393.47$. As $u\to\infty$ the limited expected value approaches the mean $\theta$; at $u=0$ it equals zero.

## Expected payment with a deductible and a policy limit

With both an ordinary deductible $d$ and a maximum covered loss $u>d$, the insurer pays $Y=\min((X-d)_+,u-d)$, which is the ordinary deductible layer between $d$ and $u$. Its expectation is $\mathrm{E}[(X-d)_+]-\mathrm{E}[(X-u)_+]=\mathrm{E}[X\wedge u]-\mathrm{E}[X\wedge d]$; for exponential severity this is $\theta(e^{-d/\theta}-e^{-u/\theta})$. With $\theta=1{,}000$, $d=200$ and $u=800$, this is $1{,}000(e^{-0.2}-e^{-0.8})=1{,}000(0.818731-0.449329)=369.40$. The result is positive, smaller than the deductible-only payment $\theta e^{-200/1000}=818.73$, and vanishes if $u=d$.

## Coinsurance share on a deductible claim

Coinsurance with share $c\in[0,1]$ makes the insurer pay fraction $c$ of the loss remaining after any deductible. With an ordinary deductible $d$ and no limit, expected insurer payment is $c\theta e^{-d/\theta}$ for exponential severity. With coinsurance $c$ and a policy limit, multiply the layer expectation by $c$. With $\theta=1{,}000$, $d=200$ and $c=0.80$, the expected payment per loss is $0.80(1{,}000)e^{-0.2}=654.99$. Coinsurance scales both the benefits and the variability linearly in $c$, whereas a fixed deductible affects small losses proportionally more.

## Definition and notation

The limited expected value of a nonnegative loss $X$ at limit $u\ge0$ is $\mathrm{E}[X\wedge u]=\mathrm{E}[\min(X,u)]$. For exponential severity with mean $\theta>0$, $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$. With ordinary deductible $d\ge0$, maximum covered loss $u\ge d$ and coinsurance share $c\in[0,1]$, the insurer payment is $Y=c\min((X-d)_+,u-d)$. Its expectation for exponential severity is $c\theta(e^{-d/\theta}-e^{-u/\theta})$. When $u=d$ the layer has zero width and expected payment is zero; when $d=0$ the expression reduces to coinsurance on a limited loss.

## Assumptions and scope

- Loss $X$ is nonnegative and the policy limit $u$, deductible $d$ and coinsurance share $c$ are fixed contract parameters with $0\le c\le1$ and $0\le d\le u$.
- The payment function is applied loss by loss unless an aggregate limit is specified, and the expectations assume independent claims with identical severity distribution.
- Exponential severity has constant mean $\theta$ and memoryless tail; other severity distributions require their own limited expected value formulas.
- Coinsurance multiplies the insurer's share of the covered loss, while policyholder retains the remaining fraction including amounts below the deductible.

## Derivation

The limited expected value identity follows from integrating the survival function: $\mathrm{E}[X\wedge u]=\int_0^u\Pr(X>t)\,dt$. For exponential survival $e^{-t/\theta}$ this integral is $\theta(1-e^{-u/\theta})$. Alternatively, $\mathrm{E}[X\wedge u]=\mathrm{E}[X]-\mathrm{E}[(X-u)_+]=\theta-\theta e^{-u/\theta}$ using the stop-loss identity. The deductible-limit payment can be written $(X-d)_+-(X-u)_+$ for $X\ge d$, which equals $\min((X-d)_+,u-d)$; taking expectations gives $\theta e^{-d/\theta}-\theta e^{-u/\theta}$. Multiplying by coinsurance share $c$ scales the entire expectation by $c$, completing the formula.

## Worked example

Take exponential severity with mean $\theta=1{,}000$. At limit $u=500$, limited expected value is $1{,}000(1-e^{-0.5})=393.47$. With deductible $d=200$ and maximum covered loss $u=800$, expected insurer payment is $1{,}000(e^{-0.2}-e^{-0.8})=1{,}000(0.818731-0.449329)=369.40$. Adding coinsurance $c=0.80$ with $d=200$ and no limit gives $0.80(1{,}000)e^{-0.2}=654.99$. As a check, the limited expected value at $d=200$ is $1{,}000(1-e^{-0.2})=181.27$, at $u=800$ is $1{,}000(1-e^{-0.8})=550.67$, and their difference $550.67-181.27=369.40$ matches the layer formula.

## Counterexample

The formula $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$ is specific to exponential severity and fails for a heavy-tailed Pareto loss. For a Pareto with tail index $\alpha>1$, $X\wedge u$ has expectation that grows to a finite mean as $u\to\infty$ only if $\alpha>1$, and the convergence is slower than exponential; applying the exponential formula would understate the limited expected value at moderate limits. Another failure is to use $u$ without checking $u\ge d$: if $u<d$, the expression $\min((X-d)_+,u-d)$ becomes negative, violating limited liability, so the contract must specify $u\ge d$ and the formula must be restricted accordingly.

## Common mistake

A common error is to write $\mathrm{E}[X\wedge u]=\theta(1-e^{-u/\theta})$ but then treat the policy limit as applying after the deductible to the full loss; the layer expectation is the difference of limited expected values at $u$ and $d$, not simply the limited expected value at $u-d$. Another mistake is to multiply by coinsurance after taking the difference incorrectly or to forget that coinsurance scales both expected payment and variance by $c^2$ for variance. Learners also confuse maximum covered loss $u$ with the payment limit $u-d$; the contract parameter $u$ is the loss threshold, while the insurer's maximum payment in the layer is $u-d$ before coinsurance.

## Related concepts

This lesson builds on Ordinary and franchise deductibles and loss elimination. It provides the foundation for Quota-share and excess-of-loss reinsurance.
