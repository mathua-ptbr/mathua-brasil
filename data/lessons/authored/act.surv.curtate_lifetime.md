# Curtate future lifetime and life expectancy

Many life insurance contracts pay benefits only at the end of a policy year, so actuaries track completed years lived rather than exact continuous time. The curtate future lifetime $K_x$ is the integer part of $T_x$, and its geometric-like distribution under constant annual survival turns life-contingency sums into finite or infinite geometric series. Expectation and variance of $K_x$ are the backbone of whole-life and term insurance formulas.

## Curtate lifetime probability mass function

Let $K_x=\lfloor T_x\rfloor$ be the number of completed future years lived by a life aged $x$, so $K_x=k$ means death occurs between ages $x+k$ and $x+k+1$. The probability mass function is $\Pr(K_x=k)={}_k p_x\,q_{x+k}$ for $k=0,1,2,\dots$, obtained by surviving $k$ years and then dying in the next year. If annual survival is a constant $p$ independent of age, then $\Pr(K_x=k)=p^k(1-p)$ for $k\ge0$, the geometric distribution on the nonnegative integers. Its tail probability is $\Pr(K_x\ge k)=p^k$, matching ${}_k p_x$.

## Temporary curtate life expectancy as a survival sum

The curtate expectation of life is $e_x=\mathrm{E}[K_x]=\sum_{k=0}^\infty k\,p^k(1-p)=\sum_{k=1}^\infty p^k=p/(1-p)$ when $p$ is constant and $0\le p<1$. More generally, for any survival sequence one uses the survival-sum identity $e_x=\sum_{k=1}^\infty {}_k p_x$, which follows from summing $k\Pr(K=k)$ by parts. Over a finite horizon $n$, the temporary curtate expectation is $e_{x:\overline{n}|}=\sum_{k=1}^n {}_k p_x$; with constant survival this is the geometric sum $p(1-p^n)/(1-p)$. If a benefit is limited to $n$ years, truncating the sum at $n$ accounts for the probability of surviving past the term.

## Variance of the curtate lifetime

The second moment of a geometric curtate lifetime is $\mathrm{E}[K^2]=\sum_{k=0}^\infty k^2 p^k(1-p)=p(1+p)/(1-p)^2$, so the variance is $\mathrm{E}[K^2]-(\mathrm{E}[K])^2=p/(1-p)^2$. The variance grows sharply as $p$ approaches one because long tails become increasingly frequent while the mean $p/(1-p)$ also grows. For general nonconstant mortality, recursion gives $\mathrm{E}[K_x]=p_x(1+\mathrm{E}[K_{x+1}])$ and $\mathrm{E}[K_x^2]=p_x(1+2\mathrm{E}[K_{x+1}]+\mathrm{E}[K_{x+1}^2])$, which are useful when a life table supplies year-by-year survival probabilities.

## Definition and notation

For a life aged $x$, let $K_x=\lfloor T_x\rfloor$ be the curtate future lifetime, taking values in the nonnegative integers. Its probability mass function is $\Pr(K_x=k)={}_k p_x\,q_{x+k}$ for $k=0,1,2,\dots$, with $q_{x+k}>0$ at ages where death can occur. The curtate expectation is $e_x=\mathrm{E}[K_x]=\sum_{k=1}^\infty {}_k p_x$ (finite when life expectancy is finite), and the temporary curtate expectation over $n$ years is $e_{x:\overline{n}|}=\sum_{k=1}^n {}_k p_x$. Variance is defined only when $\mathrm{E}[K_x^2]$ is finite.

## Assumptions and scope

- The curtate variable assumes benefits and status changes occur at integer year boundaries, so fractional-year timing is ignored by $K_x$.
- For the geometric formulas, annual survival $p$ must be constant across years and satisfy $0\le p<1$; the case $p=1$ gives infinite expectation.
- Temporary sums require $n$ to be a nonnegative integer and truncate the survival sum after $n$ terms.
- Finite moments require the survival tail to decay fast enough; a geometric tail has finite moments of every order for $p<1$.

## Derivation

By definition, $K_x=k$ exactly when the life survives $k$ complete years and then dies before completing year $k+1$, so $\Pr(K_x=k)={}_k p_x\,q_{x+k}$. If $p$ is constant, ${}_k p_x=p^k$ and $q_{x+k}=1-p$, giving $\Pr(K_x=k)=p^k(1-p)$. For the mean, $\sum_{k=0}^\infty k p^k(1-p)=(1-p)\frac{p}{(1-p)^2}=p/(1-p)$ using the geometric derivative identity; alternatively $\mathrm{E}[K_x]=\sum_{k\ge1}\Pr(K_x\ge k)=\sum_{k\ge1}p^k=p/(1-p)$. The second moment uses $\sum k^2p^k(1-p)=p(1+p)/(1-p)^2$, and subtracting the squared mean leaves $p/(1-p)^2$. For the temporary sum, $\sum_{k=1}^n p^k=p(1-p^n)/(1-p)$ for $p\ne1$.

## Worked example

Let annual survival be constant at $p=0.90$ for a life aged 50. The probability that $K_{50}=3$ is $p^3(1-p)=0.9^3(0.1)=0.0729$. The curtate life expectancy is $e_{50}=0.9/0.1=9.0$ years, while the complete expectation under the same exponential-like geometric approximation would be larger by roughly half a year. The temporary curtate expectation over 10 years is $e_{50:\overline{10}|}=0.9(1-0.9^{10})/0.1=0.9(1-0.3486784401)/0.1=5.861894$ years. The variance is $\mathrm{Var}(K_{50})=0.9/(0.1)^2=90$, so the standard deviation is about 9.49 years.

## Counterexample

The geometric formulas fail when annual survival varies with age. Suppose a life aged 60 has survival 0.99 in the first year and 0.50 in the second, with death certain by the third. Then the true probabilities are $\Pr(K=0)=0.01$, $\Pr(K=1)=0.99(0.01)=0.0099$ and $\Pr(K=2)=0.99(0.50)=0.495$, so the mean is $0.0099+0.99=0.9999$ years. Using a geometric model fitted to the first-year survival $p=0.99$ would give mean 99 years, a gross overstatement because it ignores the sharp rise in second-year mortality. Another edge case is $p=1$, where $K_x$ has infinite mean and the formula $p/(1-p)$ divides by zero.

## Common mistake

A persistent mistake is to confuse $K_x$ with $T_x$ and use the complete expectation formula in place of the curtate sum, or to compute $\Pr(K=k)$ as $p^k$ instead of $p^k(1-p)$. The missing factor $1-p$ leaves a sequence summing to $1/(1-p)$ rather than one. A second error is to truncate a temporary annuity without adjusting the final payment: the sum $\sum_{k=1}^n p^k$ corresponds to payments contingent on survival through each of the $n$ years and is not equal to $n p^n$.

## Related concepts

This lesson builds on Future lifetime random variable and survival probabilities. It provides the foundation for Life tables and radix survivorship counts.
