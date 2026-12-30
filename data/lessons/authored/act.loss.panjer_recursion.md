# Ab0 class and Panjer recursion for aggregate claims

Panjer recursion computes the aggregate claim distribution exactly for frequency distributions in the $(a,b,0)$ class, including Poisson, binomial and negative binomial. The recursion expresses the probability that aggregate claims equal $k$ in terms of lower aggregate probabilities and the severity probabilities. It is the standard exact algorithm for compound distributions before resorting to simulation or normal approximations.

## Panjer recursion with Poisson frequency and two-point severity

The $(a,b,0)$ frequency class satisfies $p_n=(a+b/n)p_{n-1}$ for $n\ge1$, with $p_0$ fixed by normalization. Poisson frequency has $a=0$, $b=\lambda$ and $p_0=e^{-\lambda}$. For aggregate $S$ with severity probabilities $f_j$ for positive integer claims and no mass at zero, Panjer's recursion is $P(S=0)=p_0$ and $P(S=k)=\sum_{j=1}^k(a+bj/k)f_jP(S=k-j)$ for $k\ge1$. For Poisson frequency and two-point severity taking 1 with probability $f_1$ and 2 with probability $1-f_1$, this gives $P(S=0)=e^{-\lambda}$, $P(S=1)=\lambda f_1P(S=0)$ and $P(S=2)=(\lambda/2)f_1P(S=1)+\lambda(1-f_1)P(S=0)$. With $\lambda=2$ and $f_1=0.6$, the values are $P(S=0)=0.135335$, $P(S=1)=0.162402$ and $P(S=2)=0.205710$.

## Panjer recursion with negative binomial frequency

For negative binomial frequency with shape $r$ and probability parameter $p$, the $(a,b)$ parameters are $a=1-p$ and $b=(r-1)(1-p)$, with $p_0=p^r$. The Panjer recursion then applies with the same severity probabilities. With $r=2$, $p=0.5$ and severity probabilities $f_1=0.6$ and $f_2=0.4$, $a=0.5$, $b=0.5$ and $P(S=0)=0.25$. Then $P(S=1)=(a+b)f_1P(S=0)=(1.0)(0.6)(0.25)=0.15$, and $P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0.75)(0.6)(0.15)+(1.0)(0.4)(0.25)=0.0675+0.1=0.1675$.

## Panjer recursion with binomial frequency

Binomial frequency with $n$ trials and success probability $p$ belongs to the $(a,b,0)$ class with $a=-p/(1-p)$, $b=(n+1)p/(1-p)$ and $p_0=(1-p)^n$. With $n=4$, $p=0.3$ and $f_1=0.6$, $a=-0.428571$, $b=2.142857$ and $P(S=0)=0.7^4=0.2401$. Then $P(S=1)=(a+b)f_1P(S=0)=1.714286(0.6)(0.2401)=0.246960$, and $P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0.642857)(0.6)(0.246960)+(1.714286)(0.4)(0.2401)=0.095256+0.164640=0.259896$.

## Definition and notation

A frequency distribution on the nonnegative integers belongs to the $(a,b,0)$ class if there are constants $a,b$ such that $p_n=(a+b/n)p_{n-1}$ for $n\ge1$. The Panjer recursion for aggregate loss $S=\sum_{i=1}^N X_i$ with positive integer severities having probabilities $f_j$ is $P(S=0)=p_0$ and $P(S=k)=\sum_{j=1}^k(a+bj/k)f_jP(S=k-j)$ for $k\ge1$. Poisson frequency has $(a,b)=(0,\lambda)$ with $p_0=e^{-\lambda}$, negative binomial with shape $r$ and probability $p$ has $(a,b)=(1-p,(r-1)(1-p))$ with $p_0=p^r$, and binomial with parameters $(n,p)$ has $(a,b)=(-p/(1-p),(n+1)p/(1-p))$ with $p_0=(1-p)^n$.

## Assumptions and scope

- The frequency $N$ belongs to the $(a,b,0)$ class with nonnegative probabilities summing to one, and is independent of the severity distribution.
- Claim severities are positive integers so the recursion indexes discrete probabilities $f_j$; a mass at zero can be handled separately by splitting severity and zero-claim components.
- The severity probabilities $f_j$ for $j\ge1$ are known and sum to at most one when zero severity mass is excluded.
- The parameter $p$ for binomial and negative binomial must satisfy $0<p<1$, and $n$ in the binomial case must be a positive integer.

## Derivation

For aggregate sum $S$ and count $N$, the probability generating function satisfies $G_S(z)=G_N(\tilde F(z))$ where $\tilde F(z)=\sum_{j\ge1}f_jz^j$. A frequency in the $(a,b,0)$ class has probability generating function satisfying $(1-az)G_N'(z)=(a+b)G_N(z)$; differentiating the composition $G_S(z)=G_N(\tilde F(z))$ and equating coefficients of $z^{k-1}$ yields the Panjer recursion. Concretely, the recurrence $p_n=(a+b/n)p_{n-1}$ translates into the coefficient identity $kP(S=k)=\sum_{j=1}^k(a k+b j)f_jP(S=k-j)$, and dividing by $k$ gives the recursion. Setting $k=0$ gives $P(S=0)=P(N=0)$ because all positive severities contribute nothing to a zero sum.

## Worked example

Poisson example: $\lambda=2$, $f_1=0.6$, $f_2=0.4$. Then $P(S=0)=e^{-2}=0.135335$, $P(S=1)=2(0.6)(0.135335)=0.162402$, and $P(S=2)=(2/2)(0.6)(0.162402)+2(0.4)(0.135335)=0.205710$. Negative binomial example: $r=2$, $p=0.5$, $f_1=0.6$, so $a=1-p=0.5$, $b=(r-1)(1-p)=0.5$ and $P(S=0)=0.5^2=0.25$. Then $P(S=1)=(a+b)f_1P(S=0)=(1.0)(0.6)(0.25)=0.15$, and $P(S=2)=(a+b/2)f_1P(S=1)+(a+b)(1-f_1)P(S=0)=(0.75)(0.6)(0.15)+(1.0)(0.4)(0.25)=0.0675+0.1=0.1675$. Binomial example: $n=4$, $p=0.3$, $a=-0.428571$, $b=2.142857$, $P(S=0)=0.2401$ and $P(S=2)=0.259896$.

## Counterexample

Panjer recursion requires the frequency distribution to be in the $(a,b,0)$ class. If $N$ has a two-point distribution, for example $N=0$ with probability 0.5 and $N=5$ with probability 0.5, then no constants $a,b$ satisfy $p_n=(a+b/n)p_{n-1}$ for all $n\ge1$, and applying the Panjer formula with Poisson or binomial parameters produces wrong probabilities. Another failure is a severity distribution with a mass at zero: if $P(X=0)>0$, then $P(S=0)$ is not simply $P(N=0)$ and $f_0$ appears in the denominator $(1-af_0)$ of the recursion, so the zero-atom recursion must be modified. Finally, using the recursion for a non-$(a,b,0)$ frequency such as a logarithmic series distribution with unsupported parameters can yield negative probabilities.

## Common mistake

A common error is to use $a+b$ in place of $a+bj/k$ for all $j$ in the recursion, which ignores the $j/k$ term and gives wrong higher-order probabilities. Another mistake is to mix parameterizations of the negative binomial: with shape $r$ and probability $p$, $b=(r-1)(1-p)$, not $(r)(1-p)$ or $r(1-p)/p$. In the binomial case $a$ is negative, so learners who drop the minus sign compute $P(S=1)$ incorrectly; with $n=4$, $p=0.3$, $f_1=0.6$ the correct $P(S=1)$ is 0.246960. Finally, forgetting to normalize or forgetting that severity probabilities for $j\ge1$ may sum to less than one when zero claims are possible changes the boundary terms.

## Related concepts

This lesson builds on Poisson-gamma mixing and compound negative binomial. It provides the foundation for Aggregate stop-loss reinsurance and heavy tails.
