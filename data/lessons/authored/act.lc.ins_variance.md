# Variance of insurance present value and rule of moments

The actuarial present value of insurance is a random variable because the timing of death is uncertain, so pricing and capital assessment require its variance as well as its mean. The rule of moments computes higher moments of a discounted benefit by evaluating the same insurance function at a modified discount factor. For whole-life and term insurance this converts variance calculations into two evaluations of a geometric series.

## Second moment of whole-life insurance present value

For a unit whole-life benefit $Z=v^{K_x+1}$, the second moment is $\mathrm{E}[Z^2]=\mathrm{E}[(v^2)^{K_x+1}]$. Replacing $v$ by $v^2$ in the whole-life formula is the rule of moments: $\mathrm{E}[Z^2]=qv^2/(1-pv^2)$ under constant survival $p$, provided $p v^2<1$. Equivalently, the second moment equals the whole-life insurance value evaluated at the adjusted interest rate $i^{(2)}=(1+i)^2-1$ because $(1+i^{(2)})^{-1}=v^2$. With $p=0.9$, $i=0.05$, $v=20/21$, $v^2=0.907029$ and $\mathrm{E}[Z^2]=40/81=0.493827$.

## Variance of whole-life insurance present value

The variance is the second moment minus the square of the mean: $\operatorname{Var}(Z)=\mathrm{E}[Z^2]-(\mathrm{E}[Z])^2$. With $p=0.9$ and $i=0.05$, $A_x=qv/(1-pv)=2/3$ and $\mathrm{E}[Z^2]=40/81$, so $\operatorname{Var}(Z)=40/81-4/9=40/81-36/81=4/81=0.049383$. Equivalently the variance is $0.493827-(0.666667)^2=0.493827-0.444444=0.049383$. The calculation shows that the second moment is larger than the squared mean, as required for a positive variance, and the standard deviation is $\sqrt{4/81}=2/9=0.222222$.

## Variance of term insurance with benefit scaling

For a benefit of $B$, the present value is $BZ$, so the variance scales by $B^2$ rather than $B$. For an $n$-year term insurance, $Z=v^{K_x+1}\mathbf{1}_{K_x<n}$, the first moment is $E_1=qv(1-(pv)^n)/(1-pv)$ and the second moment is $E_2=qv^2(1-(pv^2)^n)/(1-pv^2)$. Hence $\operatorname{Var}(BZ)=B^2(E_2-E_1^2)$; with $B=1{,}000$, $p=0.9$, $i=0.05$ and whole-life values the variance is $1{,}000^2(4/81)=49{,}382.72$. Note that the survival factor in the second term is $p v^2$, not $p^2v^2$, because expectation of $Z^2$ keeps the probability distribution while squaring the discount factor.

## Definition and notation

For an insurance present value random variable $Z$ with finite second moment, the variance is $\operatorname{Var}(Z)=\mathrm{E}[Z^2]-(\mathrm{E}[Z])^2$. The rule of moments states that for any integer $r\ge1$, $\mathrm{E}[Z^r]$ is obtained by evaluating the same insurance present value formula with discount factor $v^r=(1+i)^{-r}$ in place of $v$. For a benefit $B$, $\operatorname{Var}(BZ)=B^2\operatorname{Var}(Z)$. The variance is defined only when both first and second moments are finite.

## Assumptions and scope

- Interest rates are deterministic, so discounting is the only source of financial randomness and mortality is the sole random event.
- Mortality probabilities are unchanged when applying the rule of moments; only the discount factor is raised to $r$.
- The second moment requires $p v^2<1$ for the geometric sum to converge, which holds when $|v|<1$ and $0\le p<1$.
- Benefit amount and timing are fixed by the contract and do not depend on the interest rate path.

## Derivation

For whole life $Z=v^{K_x+1}$, squaring gives $Z^2=(v^2)^{K_x+1}$. Taking expectations conditional on $K_x=k$ and summing yields $\mathrm{E}[Z^2]=\sum_{k\ge0}(v^2)^{k+1}{}_k p_x q_{x+k}$. Under constant survival this geometric series is $qv^2/(1-pv^2)$. Subtracting $(qv/(1-pv))^2$ gives the variance. For term insurance the same argument restricts the sum to $k=0,\dots,n-1$, producing $qv^2(1-(pv^2)^n)/(1-pv^2)$. Multiplying $Z$ by $B$ multiplies the square by $B^2$, so variance scales by $B^2$.

## Worked example

Use $p=0.9$ and $i=0.05$. The discount factor is $v=20/21=0.952381$, and the mean is $A_x=qv/(1-pv)=2/3$. For the second moment, $v^2=400/441=0.907029$ and $pv^2=0.816327$, so $1-pv^2=0.183673=9/49$. Thus $\mathrm{E}[Z^2]=(0.1)(0.907029)/(0.183673)=40/81=0.493827$. The variance is $40/81-4/9=4/81=0.049383$. If the face amount is $B=1{,}000$, the variance of the benefit present value is $1{,}000^2(4/81)=49{,}382.72$ and the standard deviation is about 222.22.

## Counterexample

A common misuse is to compute the second moment by squaring the mortality probabilities as well as the discount factor, using $p^2v^2$ in the denominator or $q^2$ in the numerator. That would compute the expectation of a different random variable and gives the wrong variance. For example with $p=0.9$, $i=0.05$, replacing $p v^2$ by $p^2 v^2=0.734694$ gives a second moment of $0.090703/0.265306=0.341875$ instead of 0.493827. Another failure occurs if the benefit timing depends on interest rates, such as a variable-rate contract; then $Z$ is not simply $Bv^{K+1}$ and the rule of moments with a single deterministic $v$ does not apply.

## Common mistake

A frequent error is to forget to square the benefit when converting from a unit variance to a face amount, using $B\operatorname{Var}(Z)$ instead of $B^2\operatorname{Var}(Z)$. Another is to confuse the variance of the present value with the variance of the curtate lifetime; $\operatorname{Var}(v^{K+1})$ is not $v^2\operatorname{Var}(K)$ because the discount function is nonlinear. Finally, subtracting $(\mathrm{E}[Z])^2$ from $\mathrm{E}[Z^2]$ must use the unrounded mean, not a rounded display value, to avoid artificial negative or inflated variance.

## Related concepts

This lesson builds on Term, pure endowment and endowment insurances and Variance. It provides the foundation for Future loss-at-issue random variable.
