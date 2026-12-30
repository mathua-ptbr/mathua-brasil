# Quota-share and excess-of-loss reinsurance

Reinsurance transfers part of an insurer's risk to a reinsurer. Quota-share treaties cede a fixed percentage of every claim, while excess-of-loss treaties cede losses above an attachment point up to a cover limit. Combining the two creates a quota share of an excess layer. Expected reinsurer loss and recovery follow directly from the payment functions and the severity distribution.

## Quota-share reinsurer expected loss

In a quota-share treaty, the reinsurer assumes fraction $q$ of every loss, so for ground-up aggregate loss $S$ the reinsurer payment is $qS$ and its expected loss is $q\mathrm{E}[S]$. The primary insurer retains $(1-q)\mathrm{E}[S]$. With expected ground-up loss $\mathrm{E}[S]=500{,}000$ and cession percentage $q=0.30$, the reinsurer's expected loss is $0.30(500{,}000)=150{,}000$ and the insurer retains $350{,}000$. Quota share reduces volatility in direct proportion to the retained share because both expected loss and variance scale by $(1-q)$ and $(1-q)^2$ respectively.

## Excess-of-loss layer expected recovery

An excess-of-loss treaty with attachment $a$ and cover limit $L$ makes the reinsurer pay $Y=\min((X-a)_+,L)$ per loss. For exponential ground-up severity with mean $\theta$, the expected payment per loss is $\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. With $n$ expected losses, expected aggregate recovery is $n\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. With $n=100$, $\theta=1{,}000$, $a=200$ and $L=500$, the per-loss expected recovery is $1{,}000(e^{-0.2}-e^{-0.7})=1{,}000(0.818731-0.496585)=322.15$, so aggregate recovery is $32{,}214.54$.

## Quota share ceded on an excess-of-loss layer

When a quota-share reinsurer also takes fraction $q$ of an excess-of-loss layer, the expected payment is scaled by $q$: $\mathrm{E}[Y_{\text{quota-XL}}]=q\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$ for one exponential loss. With $\theta=1{,}000$, $a=200$, $L=500$ and $q=0.25$, this is $0.25(322.1455)=80.54$. More complex programs can layer several excess treaties or apply quota share after excess recovery; the expected values add or multiply linearly according to the order of the contracts, but variance depends on dependence between layers.

## Definition and notation

For ground-up loss $X$ and aggregate loss $S$, a quota-share treaty with cession fraction $q\in[0,1]$ defines reinsurer payment $Y_{\text{QS}}=qS$ and expected loss $q\mathrm{E}[S]$. An excess-of-loss treaty with attachment $a\ge0$ and cover limit $L\ge0$ defines per-loss reinsurer payment $Y_{\text{XL}}=\min((X-a)_+,L)$. For exponential severity with mean $\theta>0$, $\mathrm{E}[Y_{\text{XL}}]=\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. A quota share applied to the XL layer multiplies this expectation by $q$. All expectations require nonnegative parameters and finite means.

## Assumptions and scope

- The reinsurance treaty applies to each loss separately unless it is explicitly an aggregate treaty, and losses are i.i.d. or the expected count is given.
- Quota-share cession percentage $q$ is between zero and one, and the primary insurer retains the complementary share.
- Excess-of-loss attachment $a$ and limit $L$ are nonnegative and the cover responds to the layer from $a$ to $a+L$.
- Expected aggregate recovery equals expected loss count times per-loss expected recovery when claim count is independent of severity.

## Derivation

For quota share, linearity of expectation immediately gives $\mathrm{E}[qS]=q\mathrm{E}[S]$. For excess of loss, write the layer payment as $(X-a)_+-(X-a-L)_+$, because the payment rises one-for-one above $a$ until the loss reaches $a+L$ and then stays at $L$. Taking expectations for exponential severity gives $\theta e^{-a/\theta}-\theta e^{-(a+L)/\theta}=\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. Multiplying by expected claim count $n$ gives expected aggregate recovery by linearity. Applying a quota share on top multiplies the rider's share of each layer payment by $q$, hence scales the expectation by $q$.

## Worked example

Take expected ground-up aggregate loss $500{,}000$ and quota share $q=0.30$. Reinsurer expected loss is $0.30(500{,}000)=150{,}000$ and insurer retained expectation is $350{,}000$. For an excess-of-loss treaty on $n=100$ exponential losses with $\theta=1{,}000$, $a=200$ and $L=500$, expected recovery per loss is $1{,}000(e^{-0.2}-e^{-0.7})=1{,}000(0.818731-0.496585)=322.15$, and aggregate expected recovery is $100(322.15)=32{,}214.56$. With a $q=0.25$ quota share ceded on that excess layer, expected recovery per loss becomes $0.25(322.15)=80.54$. As a check, as $L\to\infty$ the XL expected recovery approaches the ordinary deductible payment $\theta e^{-a/\theta}=818.73$.

## Counterexample

Excess-of-loss expected recovery formulas fail if losses are not independent across claims or if the treaty is aggregate rather than per-loss. For an aggregate stop-loss treaty, recovery depends on $\sum X_i$ relative to an aggregate attachment, and the per-loss expectation $n\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$ is not the aggregate expectation. Another limitation is applying a quota share to a layer when the quota share applies before the excess calculation; the order of contracts matters if the quota share changes the underlying loss passed to the XL layer, because $q\min((X-a)_+,L)$ is not equal to $\min((qX-a)_+,L)$ in general. Finally, if the severity is not exponential, the memoryless layer formula must be replaced by the general difference of stop-loss expectations.

## Common mistake

A common error is to subtract attachment from limit or mix up cover limit with exhaustion point. In the formula $\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$, $L$ is the width of the layer measured from the attachment $a$, not the exhaustion point $a+L$. Another mistake is to multiply by expected claim count after computing expected recovery per loss but then also use the aggregate expected loss as if it were per-loss; units must be consistent. Finally, in quota share, learners sometimes apply $q$ to profit or expense rather than to loss; the cession fraction multiplies the loss payment and expected loss, not the retention percentage.

## Related concepts

This lesson builds on Policy limits, coinsurance and limited expected value and Compound Poisson additivity and thinning. It provides the foundation for Aggregate stop-loss reinsurance and heavy tails.
