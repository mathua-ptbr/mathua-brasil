# Lundberg inequality and exact exponential ruin

Ruin theory quantifies the probability that an insurer's surplus ever falls below zero. Lundberg's inequality gives a universal exponential upper bound in terms of the adjustment coefficient, and for exponential claims the exact ruin probability has a matching exponential form with a simple prefactor. Inverting the exact ruin probability determines the initial capital needed to keep ruin risk below a target.

## Lundberg inequality upper bound

Lundberg's inequality states that the ultimate ruin probability satisfies $\psi(u)\le e^{-Ru}$ for initial capital $u\ge0$, where $R$ is the adjustment coefficient from the Lundberg equation. The bound is valid under the Cramer-Lundberg assumptions and the net profit condition. For exponential claims with mean $\mu$ and safety loading $\theta$, $R=\theta/((1+\theta)\mu)$. With $\mu=1{,}000$, $\theta=0.20$ and $u=10{,}000$, $R=1/6{,}000$ and the bound is $e^{-10000/6000}=e^{-1.666667}=0.188876$.

## Exact ruin probability for exponential claims

For exponential claims the exact ultimate ruin probability is $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$ with $R=\theta/((1+\theta)\mu)$. This satisfies the Lundberg upper bound because $1/(1+\theta)<1$ and shares the same exponential decay rate. With $\mu=1{,}000$, $\theta=0.20$ and $u=10{,}000$, $R=1/6{,}000$, $e^{-Ru}=0.188876$ and $\psi(u)=0.188876/1.20=0.157396$. At $u=0$ the formula gives $\psi(0)=1/(1+\theta)$, which is less than one when $\theta>0$ because the positive premium drift can lift the surplus above zero before the first large claim.

## Initial surplus for a target ruin probability

The same exact formula can be solved for the initial capital needed to make $\psi(u)$ no larger than a target probability $\eta$. Setting $\frac{1}{1+\theta}e^{-Ru}\le\eta$ gives $e^{-Ru}\le(1+\theta)\eta$ and hence $u\ge\frac{1}{R}\ln\frac{1}{(1+\theta)\eta}=\frac{(1+\theta)\mu}{\theta}\ln\frac{1}{(1+\theta)\eta}$. With $\mu=1{,}000$, $\theta=0.20$ and target ruin $\eta=0.05$, the required initial capital is $(1.20\cdot1{,}000/0.20)\ln(1/(1.20\cdot0.05))=6{,}000\ln(1/0.06)=6{,}000(2.813411)=16{,}880.46$. This formula gives the capital allowing for the prefactor $1/(1+\theta)$, not just the Lundberg bound.

## Definition and notation

In the Cramer-Lundberg model with adjustment coefficient $R>0$, Lundberg's inequality states $\psi(u)\le e^{-Ru}$ for all $u\ge0$, where $\psi(u)=\Pr(\inf_{t\ge0}U(t)<0\mid U(0)=u)$ is the ultimate ruin probability. For exponential claim severity with mean $\mu>0$ and safety loading $\theta>0$, $R=\theta/((1+\theta)\mu)$ and the exact ruin probability is $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$. The capital ensuring $\psi(u)\le\eta$ for $0<\eta<1/(1+\theta)$ is $u=\frac{(1+\theta)\mu}{\theta}\ln\frac{1}{(1+\theta)\eta}$. The formulas require $\theta>0$, $\mu>0$ and a valid adjustment coefficient.

## Assumptions and scope

- The insurer's surplus follows the Cramer-Lundberg process with Poisson claim arrivals, i.i.d. severities and positive net profit condition $c>\lambda\mu$.
- Claims are paid immediately and premiums are collected continuously without expenses or investment income, so surplus is the classical risk reserve.
- For the exact exponential formula, claim severity is exponential with mean $\mu$ and the adjustment coefficient $R=\theta/((1+\theta)\mu)$ applies.
- The target probability $\eta$ must satisfy $0<\eta<1/(1+\theta)$ for the capital formula to yield a finite positive initial capital; otherwise the prefactor alone exceeds $\eta$.

## Derivation

Lundberg's inequality follows by applying the martingale $e^{-R U(t)}$: because $R$ solves the Lundberg equation, $\mathrm{E}[e^{-R(U(t)-u)}]=1$ under the net profit condition, and stopping at the ruin time plus the optional stopping theorem gives $1\ge e^{-Ru}\mathrm{E}[e^{-R U(\tau)}\mid\tau<\infty]\psi(u)\ge e^{-Ru}\psi(u)$ since $U(\tau)\le0$ implies $e^{-R U(\tau)}\ge1$. For exponential claims, solving the renewal equation or using the memoryless property yields $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$; differentiating or substituting verifies it satisfies the integro-differential ruin equation. Inverting $\frac{1}{1+\theta}e^{-Ru}\le\eta$ gives $-Ru\le\ln((1+\theta)\eta)$, so $u\ge-\frac{1}{R}\ln((1+\theta)\eta)=\frac{1}{R}\ln\frac{1}{(1+\theta)\eta}$, and substituting $1/R=(1+\theta)\mu/\theta$ gives the capital formula.

## Worked example

Take exponential claims with mean $\mu=1{,}000$, safety loading $\theta=0.20$ and initial capital $u=10{,}000$. The adjustment coefficient is $R=0.20/(1.20\cdot1{,}000)=1/6{,}000=0.000166667$. Lundberg's bound is $e^{-Ru}=e^{-10000/6000}=e^{-1.666667}=0.188876$. The exact ruin probability is $\psi(u)=\frac{1}{1.20}(0.188876)=0.157396$. For a target ruin probability $\eta=0.05$ with the same $\mu$ and $\theta$, the required capital is $u=(1.20\cdot1{,}000/0.20)\ln(1/(1.20\cdot0.05))=6{,}000\ln(1/0.06)=6{,}000(2.813411)=16{,}880.46$. Plugging this $u$ back into $\psi$ gives $e^{-16880.46/6000}=e^{-2.813411}=0.060000$ and $\psi(u)=\frac{1}{1.20}(0.060000)=0.050000=\eta$.

## Counterexample

The exact formula $\psi(u)=\frac{1}{1+\theta}e^{-Ru}$ is special to exponential claim sizes. For a Pareto severity distribution the ruin probability decays as a power law rather than exponentially, so using the exponential formula with the same mean and loading understates ruin risk at large capital. Another failure is using Lundberg's inequality as if it were an equality: at $u=\ln 2/R$, the bound equals 0.5, while for exponential claims the exact probability is $0.5/(1+\theta)<0.5$; reporting the bound as the ruin probability overstates it. Finally, if $\theta\le0$, the net profit condition fails and ruin occurs almost surely from any finite capital, so neither the inequality nor the exact formula applies.

## Common mistake

A common mistake is to omit the prefactor $1/(1+\theta)$ in the exact exponential ruin probability and quote the Lundberg bound $e^{-Ru}$ as the exact value. Another error is to put the prefactor in the exponent or multiply the exponent by $(1+\theta)$; the prefactor is a multiplicative constant independent of $u$. In the capital formula, learners frequently omit the factor $(1+\theta)$ inside the logarithm, solving $e^{-Ru}\le\eta$ instead of $\frac{1}{1+\theta}e^{-Ru}\le\eta$, which produces an initial capital that is too small to meet the target.

## Related concepts

This lesson builds on Net profit condition and Lundberg adjustment coefficient. It supports later risk aggregation and capital applications in the domain.
