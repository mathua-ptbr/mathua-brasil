# Hattendorff's theorem and annual loss orthogonality

Hattendorff's theorem states that the annual allocated loss random variables of a life insurance policy are pairwise uncorrelated when reserves and premiums are set on a net premium basis. Consequently the variance of the total loss at issue equals the sum of the annual loss variances, with no covariance terms. The theorem simplifies reserve variability, risk-based capital and multi-year loss analysis.

## Variance of loss over two years by Hattendorff

Partition the total loss at issue into one-year components. For a policy in force at duration $k$, the annual loss is $D_k=(B-V_{k+1})(q_{x+k}-I_k)$, where $I_k$ indicates death during year $k$. Conditional on survival to $k$, $D_k$ has mean zero and variance $q_{x+k}(1-q_{x+k})(B-V_{k+1})^2$. For a two-year term policy with face $B$, death probabilities $q_0,q_1$, reserves $V_1$ after year one and $V_2=0$ after year two, Hattendorff gives $\operatorname{Var}(L_0)=v^2q_0(1-q_0)(B-V_1)^2+v^4p_0q_1(1-q_1)B^2$ with $p_0=1-q_0$.

## Orthogonality and total variance of annual losses

Hattendorff orthogonality says the annual allocated losses are pairwise uncorrelated, so the variance of their sum is the sum of their variances. If three annual loss components have variances $1{,}200.50$, 800.25 and 400.10, the total variance is $1{,}200.50+800.25+400.10=2{,}400.85$, with no cross-year covariance terms. In the two-year example with $B=100{,}000$, $q_0=0.05$, $q_1=0.06$, $V_1=1{,}000$ and $i=0.05$, the first-year term is $v^2(0.05)(0.95)(99{,}000)^2=422{,}265{,}306$ and the second-year term is $v^4(0.95)(0.06)(0.94)(100{,}000)^2=440{,}803{,}986$, summing to $863{,}069{,}292$.

## Conditional one-year loss variance

Conditional on being alive at the start of a policy year, the annual loss variance is $v^2q(1-q)(B-V)^2$, where $B$ is the face amount, $V$ is the reserve held at the end of the year, $q$ is the one-year death probability and $i$ is the interest rate. With $B=100{,}000$, $V=2{,}000$, $q=0.02$ and $i=0.05$, $v=20/21$ and the variance is $(20/21)^2(0.02)(0.98)(98{,}000)^2=170{,}737{,}778$. Notice it is the end-of-year reserve $V$, not the starting reserve, that determines the net amount at risk during the year. Hattendorff uses these conditional variances additively across years when they are discounted to issue and weighted by survival probabilities.

## Definition and notation

Hattendorff's theorem states that under net premium reserves and the associated net premium, the annual allocated loss random variables $\Lambda_k$ (discounted to issue) satisfy $\operatorname{Cov}(\Lambda_j,\Lambda_k)=0$ for $j\ne k$. Therefore $\operatorname{Var}(L_0)=\sum_k\operatorname{Var}(\Lambda_k)$. For a two-year term policy the formula is $\operatorname{Var}(L_0)=v^2q_0(1-q_0)(B-V_1)^2+v^4p_0q_1(1-q_1)B^2$. For one policy year the conditional variance is $v^2q(1-q)(B-V)^2$. The theorem requires the reserve recursion to hold with net premiums and $\mathrm{E}[\Lambda_k]=0$.

## Assumptions and scope

- Reserves and premiums satisfy the net premium recursion with the same mortality and interest assumptions used to define the annual losses.
- The annual loss for year $k$ is defined conditional on survival to the start of that year and uses the reserve at the following duration.
- Mortality is a binary death indicator with probability $q_{x+k}$ in each policy year, conditional on survival to the year start.
- Benefit $B$ and reserve $V_{k+1}$ are fixed for the year, so the only randomness in the year's loss is whether death occurs.

## Derivation

Condition on survival to duration $k$ and let $I_k$ be the indicator of death during year $k$, so $\mathrm{E}[I_k\mid\text{alive at }k]=q_{x+k}$ and $\operatorname{Var}(I_k\mid\text{alive at }k)=q_{x+k}(1-q_{x+k})$. The year-$k$ loss is $D_k=v(B-V_{k+1})(I_k-q_{x+k})$ measured in time-$k$ values, with mean zero conditional on being alive. For $j<k$, the tower property gives $\mathrm{E}[D_jD_k]=\mathrm{E}[D_j\mathrm{E}[D_k\mid\text{information at }k]]=0$ because $\mathrm{E}[D_k\mid\text{alive at }k]=0$, and the same argument gives zero covariance. Discounting to issue multiplies $D_k$ by $v^k$ and survival to $k$ has probability ${}_k p_x$, producing the factor $v^{2(k+1)}{}_kp_x q_{x+k}(1-q_{x+k})(B-V_{k+1})^2$. Summing over $k$ and using the pairwise zero covariance gives the total variance.

## Worked example

Take a two-year term policy with $B=100{,}000$, $q_0=0.05$, $q_1=0.06$, $V_1=1{,}000$, $V_2=0$ and $i=0.05$, so $v=20/21=0.952381$. The first-year variance term is $v^2(0.05)(0.95)(99{,}000)^2=0.907029(0.0475)(9{,}801{,}000{,}000)=422{,}265{,}306$. The second-year term is $v^4(0.95)(0.06)(0.94)(100{,}000)^2=0.822702(0.05358)(10^{10})=440{,}803{,}986$. Their sum is approximately $863{,}069{,}292$. For the one-year example with $q=0.02$, $B=100{,}000$ and $V=2{,}000$, $v^2(0.02)(0.98)(98{,}000)^2=170{,}737{,}778$, and adding three uncorrelated annual variances $1{,}200.50+800.25+400.10$ gives $2{,}400.85$.

## Counterexample

Hattendorff's orthogonality depends critically on the reserve recursion and the net premium. If reserves are not set so that the conditional expected annual loss is zero, the mean of $D_k$ conditional on survival is nonzero and cross-year covariances appear. For example, suppose a reserve $V_1$ is chosen arbitrarily rather than from the recursion; then the year-one loss has nonzero conditional mean, and its product with the year-two loss no longer vanishes under the tower property. Similarly, if the policy has lapses that depend on past investment returns, the annual losses are conditionally correlated through the shared economic environment and the simple sum-of-variances formula fails.

## Common mistake

A common error is to add standard deviations rather than variances, or to include cross terms from actuarial present values that are already discounted inconsistently. Another mistake is to forget the survival factor ${}_k p_x$ and discount power $v^{2(k+1)}$ in multi-year formulas; for year two, the variance must be multiplied by the probability of surviving year one and by the square of the two-year discount factor. Learners also often compute $(B-V)^2$ using the reserve at the start of the year instead of $V_{k+1}$ at the end; the net amount at risk over the year depends on the reserve held at the end.

## Related concepts

This lesson builds on Recursive reserve relations and net amount at risk and Variance and covariance of random variables. It supports later risk aggregation and capital applications in the domain.
