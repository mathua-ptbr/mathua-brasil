# Common random numbers and antithetic variates

Variance reduction techniques improve simulation precision without increasing sample size. Common random numbers (CRN) use the same underlying random draws across alternative system scenarios so that differences between scenarios have lower variance when responses are positively correlated. Antithetic variates deliberately pair each uniform draw $U$ with $1-U$ to induce negative correlation between paired responses and reduce variance of their average. Both techniques rely on statistical correlation structure and can be analyzed through covariances.

## Definition and notation

Let $X$ and $Y$ be two response variables from paired simulation runs, each with variance $v$ and correlation $\rho$. The variance of the difference is
$$\operatorname{Var}(X - Y) = \operatorname{Var}(X) + \operatorname{Var}(Y) - 2\operatorname{Cov}(X,Y) = 2v(1 - \rho).$$
When $\rho > 0$, CRN reduces the variance of the estimated difference relative to independent runs where $\rho = 0$ and variance is $2v$. It does not by itself reduce variance of each individual response.

For antithetic variates, a pair consists of $X_1 = f(U)$ and $X_2 = f(1-U)$ with variance $v$ each and negative correlation $\rho < 0$. Let $r = -\rho \in (0,1)$ be the correlation magnitude, so $\rho = -r$. The variance of the pair average $\bar X_{\text{pair}} = (X_1+X_2)/2$ is
$$\operatorname{Var}(\bar X_{\text{pair}}) = \frac{2v + 2\rho v}{4} = \frac{v(1-\rho)}{2} = \frac{v(1-r)}{2}.$$
If the correlation magnitude is stated in percent as $m$, then $r = m/100$ and the pair-average variance is $v(1 - m/100)/2$.

For $N$ independent antithetic pairs, the sample mean over all $2N$ outcomes has variance $v(1-r)/(2N)$ and standard error
$$\mathrm{SE} = \sqrt{\frac{v(1-r)}{2N}}.$$

## Assumptions and derivation

CRN assumes the same random numbers can be coupled consistently across scenarios so that the response functions of uniform inputs are monotone in compatible directions or otherwise positively correlated. It assumes paired runs use identical experimental conditions except for the factor being compared. CRN provides an unbiased estimate of the difference regardless of correlation, but correlation controls variance. Antithetic variates assume the response $f(U)$ is a monotone function of $U$, because then $f(U)$ and $f(1-U)$ are negatively correlated for many common response functions. If the response is symmetric or nonmonotone, antithetic correlation may be zero or positive.

The difference variance identity follows from bilinearity of covariance and equal variances $v$. More generally $\operatorname{Var}(aX+bY)$ expands as $a^2v + b^2v + 2ab\rho v$. For $a=1,b=-1$, this is $2v(1-\rho)$, minimized when $\rho$ is near one. Common random numbers couple $X$ and $Y$ through the same uniforms, so monotone responses to the same uniforms produce positive correlation and reduce difference variance. This is why CRN is used to compare alternative designs or policies rather than to estimate a single level.

For antithetic variates, the pair average has variance $(v+v+2\rho v)/4 = v(1+\rho)/2$. When the response is increasing in $U$, $f(U)$ and $f(1-U)$ move oppositely as $U$ varies, so $\rho < 0$ and $1+\rho < 1$, reducing variance relative to averaging two independent draws whose variance would be $v/2$. Averaging $N$ independent pairs divides the pair-average variance by $N$, giving $v(1+\rho)/(2N)$. If $r = -\rho$, then $1+\rho = 1-r$, matching the standard form $v(1-r)/(2N)$. If the response is nonmonotone or symmetric around $1/2$, $f(U)$ and $f(1-U)$ can be equal or positively correlated and no variance reduction occurs.

## Algorithm and worked example

For CRN, couple simulations by using the same stream of uniforms for corresponding events or time periods in both systems, compute response $X$ in scenario A and $Y$ in scenario B for each replication, then estimate mean difference and its variance from paired differences $D_k = X_k - Y_k$. For antithetic variates, for each replication draw $U$, evaluate $X_1 = f(U)$ and $X_2 = f(1-U)$ or equivalently generate one uniform and feed its complement in the second run, form the pair average and average over $N$ independent pairs. Estimate standard error from pair averages.

Worked example. For antithetic pair averages, suppose each outcome has variance $v = 100$ and the pair correlation is $\rho = -0.60$ (so correlation magnitude 0.60). The variance of the pair average is
$$\operatorname{Var}(\bar X_{\text{pair}}) = \frac{v(1-r)}{2} = \frac{100(1 - 0.60)}{2} = \frac{40}{2} = 20.00.$$
This is below the independent-average variance $v/2 = 50$, showing variance reduction.

For CRN difference variance, suppose each response has variance $v = 50$ and positive correlation from shared random numbers is $\rho = 0.80$. The variance of $X - Y$ is
$$\operatorname{Var}(X - Y) = 2v(1-\rho) = 2 \times 50 \times (1 - 0.80) = 100 \times 0.20 = 20.00.$$
Independent runs with $\rho = 0$ would have difference variance 100.

For standard error with $N = 25$ independent antithetic pairs, $v = 100$ and $r = 0.60$ correlation magnitude, pair-average variance is $100(1-0.60)/2 = 20$ and standard error of the mean of 25 pairs is
$$\mathrm{SE} = \sqrt{\frac{v(1-r)}{2N}} = \sqrt{\frac{100 \times 0.40}{50}} = \sqrt{0.80} \approx 0.8944.$$

## Counterexample

Antithetic variates can fail to reduce variance when the response function is not monotone. Consider estimating $E[U(1-U)] = 1/6$ with $f(U) = U(1-U)$. Since $f(1-U) = (1-U)U = f(U)$, the antithetic pair is identical, correlation is $+1$ rather than negative and the pair average has variance equal to the single-outcome variance, no improvement. In general, for symmetric responses around $1/2$, antithetic pairing gives perfect positive correlation and cannot reduce variance; for some nonmonotone functions it can even increase variance relative to independent sampling.

A second counterexample is using CRN when the two scenario responses are negatively correlated in the random inputs. Suppose comparing two systems where an increase in a common random draw increases output in system A but decreases output in system B. Then CRN induces negative correlation between $X$ and $Y$ and difference variance $2v(1-\rho) > 2v$, which is worse than independent sampling. CRN should be used when monotone directions agree and paired analysis should verify the sign of correlation.

## Common mistakes

Students often write the antithetic pair-average variance as $v(1+\rho)/2$ with $\rho$ taken as a positive correlation magnitude rather than the actual negative correlation coefficient. If correlation is stated as 0.60 negative, then $\rho = -0.60$ and $1+\rho = 0.40$. Using $1+0.60 = 1.60$ incorrectly suggests variance increase.

Another mistake uses CRN to estimate each scenario separately and assumes each individual estimator has variance reduced; CRN reduces variance of differences, not necessarily marginal means. In antithetic sampling, students pair $U$ with itself or forget independence across pairs, underestimating standard error. Finally, dividing by $N$ when there are $2N$ total observations but only $N$ independent pairs is a subtle bookkeeping error; when pair averages are treated as the $N$ independent units, variance divides by $N$ after computing pair-average variance.

## Related concepts

Common random numbers and antithetic variates are variance-reduction methods built on covariance identities and inverse-transform sampling. They connect to control variates and stratified sampling as other variance-reduction techniques in Monte Carlo simulation and they require careful output analysis to estimate standard errors correctly.
