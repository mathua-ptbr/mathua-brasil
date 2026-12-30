# Branching-process outbreaks and extinction probability

Early in an outbreak when almost everyone is susceptible, cases can be approximated by a Galton-Watson branching process. Each infected individual produces a random number of secondary cases according to an offspring distribution. Even when the mean offspring number exceeds one, an outbreak can die out by chance; the probability of extinction is the smallest fixed point of the offspring probability generating function.

## Model assumptions

Let $X$ be the number of secondary infections produced by one infectious individual, with probability mass function $p_k=P(X=k)$ and mean $R_0=E[X]$. Assume generations are discrete, each case's offspring are independent and population size is large enough that susceptible depletion is negligible during early branching. The probability generating function is $G(s)=\sum_{k\ge 0}p_k s^k$ for $s\in[0,1]$. Extinction probability $q$ is the smallest solution of $q=G(q)$ in $[0,1]$; if $R_0\le 1$ then $q=1$ and if $R_0>1$ then $q<1$. The geometric offspring distribution with mean $R_0$ has $p_k=\frac{1}{1+R_0}\left(\frac{R_0}{1+R_0}\right)^k$ for $k=0,1,2,\dots$ and $G(s)=\frac{1}{1+R_0-R_0s}$.

## Galton-Watson branching process

In a Galton-Watson process let $Z_n$ be the number of cases in generation $n$ with $Z_0=1$. Given $Z_n$, each of the $Z_n$ cases independently produces offspring with distribution $p_k$ so $Z_{n+1}=\sum_{i=1}^{Z_n}X_i$. The mean satisfies $E[Z_n]=R_0^n$ with $R_0=E[X]$. If $R_0<1$ then $E[Z_n]\to 0$ and extinction occurs with probability one. If $R_0>1$ then $E[Z_n]\to\infty$ yet extinction can still occur with positive probability because early generations can die out. The generating function of $Z_n$ is the n-fold composition $G_n(s)=G(G_{n-1}(s))$ and the extinction probability is the limit of $G_n(0)$ as $n\to\infty$.

## Derivation

### Extinction probability and offspring distribution

Let $q$ be the probability that a branching process descended from one case eventually goes extinct. Conditional on the first case producing $k$ offspring, all $k$ descendant lineages must die out, which occurs with probability $q^k$. Averaging over $k$ gives $q=\sum p_k q^k=G(q)$. The trivial solution $q=1$ always satisfies the equation. For $R_0>1$ there is a unique second root $q_*\in(0,1)$ and it is the biological extinction probability; derivative of $G$ at one is $R_0$, so the fixed point at one is repelling when $R_0>1$. For the geometric distribution $G(q)=\frac{1}{1+R_0-R_0q}$, solving $q(1+R_0-R_0q)=1$ gives $R_0q^2-(1+R_0)q+1=0=(q-1)(R_0q-1)$. The roots are $q=1$ and $q=1/R_0$, so for $R_0>1$ the extinction probability is $q=1/R_0$ and the outbreak probability is $1-1/R_0$.

## Geometric offspring calculations

For geometric offspring with mean $R_0$ the probabilities are $p_0=\frac{1}{1+R_0}$ and $p_k=p_0\left(\frac{R_0}{1+R_0}\right)^k$. The probability of producing exactly $k$ secondary cases is $p_k=\frac{1}{1+R_0}\left(\frac{R_0}{1+R_0}\right)^k$. The probability of no secondary cases is $p_0=\frac{1}{1+R_0}$, which is larger than $e^{-R_0}$ for Poisson offspring when $R_0$ is large. The probabilities sum to one because it is a geometric series with ratio $R_0/(1+R_0)<1$. In percent terms $P(X=0)=100/(1+R_0)$ when $R_0$ is expressed as a decimal or $P(X=0)=10000/(100+R_{0,pct})$ if $R_{0,pct}=100R_0$.

## Worked example

Take a geometric offspring distribution with mean $R_0=2.5$. The extinction probability is $q=1/R_0=1/2.5=0.4$, so there is a 40 percent chance the outbreak dies out and a 60 percent chance it establishes. The probability of zero secondary cases is $p_0=1/(1+2.5)=1/3.5\approx 0.2857$, or 28.57 percent. The probability of exactly two secondary cases is $p_2=\frac{1}{3.5}\left(\frac{2.5}{3.5}\right)^2=\frac{1}{3.5}\cdot\frac{6.25}{12.25}\approx 0.1458$, or 14.58 percent. The mean is $R_0=2.5$ and the generating function satisfies $G(0.4)=1/(1+2.5-2.5\cdot 0.4)=1/2.5=0.4$, confirming the fixed point.

## Counterexample and limitations

The branching approximation neglects susceptible depletion, so it describes early outbreak risk rather than total final size. For a finite population, extinction probability can be higher than the branching formula when the outbreak grows enough to deplete susceptibles, but the early extinction event is captured well. Offspring distributions are not uniquely determined by mean $R_0$: a Poisson distribution with mean 2.5 has different $p_0$ and extinction probability than a geometric one. Using the geometric formula $1/R_0$ for a disease with a different offspring distribution is a modeling error. Finally, if $R_0\le 1$ the formula $1/R_0$ would be at least one and is not the extinction probability; the correct value is one.

### Common mistake

Students often say that when $R_0>1$ an outbreak is certain. The branching process shows a positive extinction probability even for supercritical transmission because early cases can by chance produce zero offspring. Another mistake is to take the larger root of the fixed-point equation; for geometric offspring the roots are $1/R_0$ and 1, and 1 is trivial. Finally, they may forget to convert between $R_0$ as a percentage and a decimal when evaluating $1/(1+R_0)$.

## Related concepts

This lesson builds on R0 threshold and probability generating functions. It connects to outbreak risk assessment, superspreading and stochastic epidemic modeling.
