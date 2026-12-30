# Reversionary annuities and contingent insurances

Contingent insurances and reversionary annuities make benefits depend on the order of death between two lives. A reversionary annuity pays one life only after another life has died, while a contingent insurance pays a benefit on one life's death only if another life is still alive. These contracts have simple expressions in terms of single-life and joint-life values under independence, and their event probabilities clarify the role of discounting.

## Reversionary annuity-due present value

A reversionary annuity-due of one unit per year is payable to a life aged $y$ only after the death of another independent life aged $x$. Its present value can be expressed as the single-life annuity-due for $y$ minus the joint-life annuity-due for the two lives: $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$. Intuitively, paying an annuity to $y$ while both are alive plus paying it after $x$ dies would pay $y$ for life, so subtracting the joint-life annuity leaves only the period after $x$'s death. Under constant annual survival $p_x,p_y$ and interest $i$, this is $1/(1-p_yv)-1/(1-p_xp_yv)$. With $p_x=0.9$, $p_y=0.8$, $i=0.05$, $\ddot a_y=4.2$, $\ddot a_{xy}=3.181818$ and $\ddot a_{y|\bar x}=1.018182$.

## Contingent insurance while y survives

A contingent insurance pays one unit at the end of the year in which life $x$ dies provided life $y$ is alive at that time. For independent lives with death probabilities per year, condition on $x$ dying in year $k+1$ while $y$ survives through the end of that year: $\Pr(K_x=k,K_y\ge k+1)={}_k p_x q_{x+k}\,{}_{k+1}p_y$. If both annual survival probabilities are constant, $p_x$ and $p_y$, this is $p_x^k q_x p_y^{k+1}$. Discounting and summing gives $q_x p_y v/(1-p_xp_yv)$. With $p_x=0.9$, $p_y=0.8$, $i=0.05$, $q_x=0.1$, $v=20/21$, the numerator is $0.1(0.8)(20/21)=0.076190$ and the denominator is $1-0.72(20/21)=0.314286$, giving 0.242424.

## Contingent event probability before discounting

Removing the discount factor gives the probability of the underlying contingent event. The probability that $x$ dies during a policy year and $y$ survives to the end of that year is $\sum_{k\ge0}p_x^k q_x p_y^{k+1}=q_x p_y/(1-p_xp_y)$. With $p_x=0.9$, $p_y=0.8$, this is $0.08/(1-0.72)=0.285714$. This probability is larger than the discounted contingent insurance value 0.242424 because the death can occur in future years; the ratio is not simply $v$. The formula also highlights that the event requires $x$ to die first with $y$ still alive, so ties are resolved by the convention that $y$ must survive to the end of the year of $x$'s death.

## Definition and notation

For two independent lives aged $x$ and $y$, the reversionary annuity-due payable to $y$ after the death of $x$ is $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$ where $\ddot a_y$ and $\ddot a_{xy}$ use the same interest and mortality assumptions. A contingent insurance on $x$'s death while $y$ survives pays one unit at the end of the year, with actuarial present value $A_{x|y}^{\text{cont}}=\sum_{k=0}^\infty v^{k+1}p_x^k q_x p_y^{k+1}$ under constant annual survival. The corresponding event probability drops the discount factor $v^{k+1}$. All expressions assume independence and $p_x,p_y<1$ for the geometric sums.

## Assumptions and scope

- The two lives are independent, so the event of one dying does not change the other's survival probability.
- Benefit payment timing is discrete: annuities-due at the start of each year and insurance at the end of the year of death.
- The reversionary annuity starts only after the death of $x$; no payments occur earlier even if $y$ is alive.
- Constant-survival closed forms require the annual survivals $p_x,p_y$ to be constant across years and interest to be constant.

## Derivation

Let $Y_y$ be the present value of a unit annuity-due to $y$ for life and $Y_{xy}$ be the present value of a unit joint-life annuity-due paying while both are alive. Then $Y_y=Y_{xy}+Y_{y|\bar x}$ because the payments to $y$ after $x$'s death are disjoint from the joint payments. Taking expectations gives $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$. For the contingent insurance, condition on the year $k+1$ of $x$'s death and require $y$ to survive to its end: the probability is $p_x^k q_x p_y^{k+1}$ under constant survivals, so summing $v^{k+1}$ times this geometric sequence in $p_xp_yv$ yields $q_xp_yv/(1-p_xp_yv)$. Dropping $v^{k+1}$ and summing leaves $q_xp_y/(1-p_xp_y)$.

## Worked example

Use $p_x=0.9$, $p_y=0.8$ and $i=0.05$ so $v=20/21=0.952381$. Then $\ddot a_y=1/(1-0.8v)=1/(1-16/21)=21/5=4.2$ and $\ddot a_{xy}=1/(1-0.72v)=1/(1-0.685714)=3.181818$. The reversionary annuity-due is $4.2-3.181818=1.018182$. For the contingent insurance on $x$'s death while $y$ is alive, $q_xp_yv=(0.1)(0.8)(0.952381)=0.076190$ and $1-p_xp_yv=0.314286$, giving 0.242424. The undiscounted contingent event probability is $q_xp_y/(1-p_xp_y)=0.08/0.28=0.285714$. The ratio $0.242424/0.285714=0.848485$ is the present value factor implicit in the timing distribution.

## Counterexample

If the lives are not independent, the subtraction $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$ still holds because it is an identity about cash flows on the same joint distribution, but computing $\ddot a_{xy}$ from the product of marginal survival probabilities fails. For example, if the lives are positively correlated through a shared hazard, the true joint survival is higher than the product, so $\ddot a_{xy}$ is larger and the reversionary annuity is smaller than the independence formula suggests. Another failure is to interpret the contingent event probability as the probability that $x$ dies before $y$ in continuous time; in discrete time ties where both die in the same year are handled differently, and the formula $q_xp_y/(1-p_xp_y)$ counts only cases where $y$ survives to the end of the year of $x$'s death.

## Common mistake

A common error is to compute the reversionary annuity as $\ddot a_x-\ddot a_{xy}$ instead of $\ddot a_y-\ddot a_{xy}$. The first expression pays after $y$'s death to $x$, which is a different contract; the beneficiary's survival probability must match the annuity symbol $y$. Another mistake is to omit the extra survival factor $p_y$ in the contingent insurance numerator, writing $q_xv/(1-p_xp_yv)$; that pays on $x$'s death regardless of whether $y$ is alive, so it is not contingent. Finally, using the undiscounted probability as if it were an actuarial present value ignores the timing of the death benefit.

## Related concepts

This lesson builds on Joint-life and last-survivor statuses. It supports later risk aggregation and capital applications in the domain.
