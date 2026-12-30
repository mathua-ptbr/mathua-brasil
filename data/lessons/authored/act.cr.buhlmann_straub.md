# Buhlmann-Straub exposure-weighted credibility

Buhlmann-Straub credibility generalizes Buhlmann credibility to risks with unequal exposures or observations of different precisions. Each risk's experience is weighted by its exposure $m_i$, and the credibility factor becomes $Z_i=m_i/(m_i+k)$ with the same structural parameter $k=\mathrm{EPV}/\mathrm{VHM}$. This makes credibility applicable to groups of different sizes, such as policies with different years at risk or claims counts, and it underlies modern experience-rating systems.

## Exposure-weighted credibility factor

In the Buhlmann-Straub model, risk $i$ has exposure $m_i>0$ and sample mean $\bar X_i$ (for example total claims divided by exposure). Conditional on the risk parameter $\Theta_i$, the mean of the exposure-weighted average is $\mu(\Theta_i)$ and its variance is $v(\Theta_i)/m_i$. The credibility factor for risk $i$ is $Z_i=m_i/(m_i+k)$ with $k=\mathrm{EPV}/\mathrm{VHM}$. With exposure $m=4$ and $k=6$, $Z=4/(4+6)=0.4$; doubling exposure to $m=8$ raises $Z$ to $8/14=0.571429$ without changing $k$.

## Buhlmann-Straub credibility estimate

The Buhlmann-Straub credibility estimate is $Z_i\bar X_i+(1-Z_i)\mu$. With exposure $m=6$, $k=4$, observed mean $\bar X=1{,}500$ and collective mean $\mu=1{,}000$, the factor is $Z=6/10=0.6$ and the estimate is $0.6(1{,}500)+0.4(1{,}000)=900+400=1{,}300$. If the risk has larger exposure but the same observed mean, its estimate moves closer to $1{,}500$ because its own experience is more precise; if exposure is small, the collective mean dominates.

## Aggregated exposure credibility weight

Risk groups with the same structural $k$ can be combined by adding exposures. If group 1 has exposure $m_1=4$ and group 2 has exposure $m_2=6$, the combined exposure is $m_1+m_2=10$, so the credibility factor for the combined group is $(m_1+m_2)/(m_1+m_2+k)$. With $k=5$, this is $10/15=0.666667$. When groups have different underlying risk parameters, combining them is appropriate only if they are viewed as a single risk or if the combined mean is computed weighted by exposure and treated as one experience period. The structural parameter $k=\mathrm{EPV}/\mathrm{VHM}$ has the same meaning as in Buhlmann credibility, where $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ is expected process variance per unit of exposure and $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$ is the variance of hypothetical means. In experience rating, $m_i$ is often the number of claims or amount of exposure, and the estimate shrinks each risk's observed average toward the collective average by an amount controlled by $k$.

## Definition and notation

For risk $i$ with exposure $m_i>0$ and exposure-weighted sample mean $\bar X_i$, the Buhlmann-Straub credibility factor is $Z_i=m_i/(m_i+k)$ where $k=\mathrm{EPV}/\mathrm{VHM}$ with $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ and $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. The credibility estimate is $Z_i\bar X_i+(1-Z_i)\mu$, where $\mu=\mathrm{E}[\mu(\Theta)]$ is the collective mean. For a combined exposure $m_1+m_2$ of groups sharing the same risk parameter, the combined factor is $(m_1+m_2)/(m_1+m_2+k)$. Exposures must be positive and $\mathrm{VHM}>0$ for finite $k$.

## Assumptions and scope

- Conditional on the risk parameter $\Theta_i$, observations contributing to risk $i$'s average are independent with mean $\mu(\Theta_i)$ and variance $v(\Theta_i)$ per unit exposure.
- The exposure $m_i$ is proportional to the precision of the risk's observed average, so the effective variance of $\bar X_i$ is $v(\Theta_i)/m_i$.
- Risk parameters are exchangeable draws across the collective with finite second moments and $\mathrm{VHM}>0$.
- The structural parameter $k$ is common across risks in the comparison group; if $k$ differs across groups, credibility factors must use each group's appropriate $k$.

## Derivation

Consider the linear estimator $Z\bar X_i+(1-Z)\mu$ for risk $i$ with exposure $m_i$. Conditional on $\Theta_i$, $\mathrm{Var}(\bar X_i\mid\Theta_i)=v(\Theta_i)/m_i$. The mean squared error decomposes into $Z^2\mathrm{E}[v(\Theta_i)]/m_i+(1-Z)^2\mathrm{VHM}$ by the same argument as in Buhlmann credibility. Differentiating with respect to $Z$ gives $2Z\mathrm{EPV}/m_i-2(1-Z)\mathrm{VHM}=0$, so $Z(\mathrm{EPV}/m_i+\mathrm{VHM})=\mathrm{VHM}$, hence $Z=m_i\mathrm{VHM}/(m_i\mathrm{VHM}+\mathrm{EPV})=m_i/(m_i+\mathrm{EPV}/\mathrm{VHM})=m_i/(m_i+k)$. Combining exposures of groups with the same risk parameter adds exposures because conditional averages are precision-weighted, giving the combined factor $(m_1+m_2)/(m_1+m_2+k)$.

## Worked example

Take exposure $m=6$, structural parameter $k=4$, observed mean $\bar X=1{,}500$ and collective mean $\mu=1{,}000$. The credibility factor is $Z=6/(6+4)=0.6$, and the estimate is $0.6(1{,}500)+0.4(1{,}000)=900+400=1{,}300$. With exposure $m=4$ and $k=6$, $Z=4/(4+6)=0.4$. For two groups with exposures $m_1=4$ and $m_2=6$ and $k=5$, the combined exposure is 10 and the combined factor is $10/(10+5)=10/15=0.666667$. If $k$ is computed from $\mathrm{EPV}=300$ and $\mathrm{VHM}=150$, then $k=2$, and with $m=6$ the factor is $6/8=0.75$.

## Counterexample

If exposures $m_i$ are not proportional to precision, Buhlmann-Straub factors misweight the data. For example, suppose risk A has $m=100$ policies but its observed average is based on only one large claim while risk B has $m=10$ policies with stable experience; treating $m$ as precision overstates A's credibility. Another failure is applying the Buhlmann-Straub formula with a $k$ estimated under a different exposure unit: if $k$ is in policy-years but $m_i$ is in number of claims, units are inconsistent and $Z$ is meaningless. Finally, if $\mathrm{VHM}=0$, then $k$ is infinite and $Z=0$ for every finite exposure, so all credibility disappears.

## Common mistake

A common error is to use $Z=m/(m+k)$ but compute the observed mean as total claims without dividing by exposure; then the estimate mixes a claim count with a mean frequency and has the wrong scale. Another mistake is to average credibility factors across groups instead of using the factor based on each group's exposure. Learners also carry Buhlmann's unweighted sample mean $n$ into Buhlmann-Straub; there $n$ is replaced by exposure $m$, and for a risk with annual means of different exposures the correct overall mean weights each year by its exposure.

## Related concepts

This lesson builds on Buhlmann linear empirical Bayes credibility. It supports later risk aggregation and capital applications in the domain.
