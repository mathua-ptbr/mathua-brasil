# Joint-life and last-survivor statuses

Policies covering two or more lives depend on the survival of a joint-life status or of the last survivor. A joint-life status is alive only while all lives are alive, whereas a last-survivor status remains alive until the last life dies. Under independence, joint survival probabilities multiply and joint-life insurance and annuity values follow from a single combined survival probability.

## Joint-life survival probability over t years

For two independent lives aged $x$ and $y$, the joint-life status $(xy)$ is alive at time $t$ only when both lives survive to $t$, so ${}_t p_{xy}={}_t p_x\,{}_t p_y$. If each life has constant annual survival $p_1$ and $p_2$, then ${}_t p_{xy}=(p_1p_2)^t$. Survival over $t$ years is $(p_1p_2)^t$; the probability that both are alive after $t=5$ years with $p_1=0.9$ and $p_2=0.8$ is $(0.72)^5=0.193492$. Independence is the key hypothesis: without it, the product ${}_t p_x{}_t p_y$ overstates or understates joint survival depending on positive or negative association of lifetimes.

## Joint-life annuity-due present value

A joint-life annuity-due pays one unit at the start of each year while both lives are alive, so its present value is $1+\sum_{k\ge1}v^k\mathbf{1}_{K_x\ge k,K_y\ge k}$. Taking expectations gives $\ddot a_{xy}=\sum_{k\ge0}v^k\,{}_k p_{xy}=\sum_{k\ge0}v^k(p_1p_2)^k=1/(1-p_1p_2v)$ under constant survival. With $p_1=0.9$, $p_2=0.8$, $i=0.05$ and $v=20/21$, $p_1p_2v=0.72(20/21)=0.685714$, so $\ddot a_{xy}=1/0.314286=3.181818$. Joint-life annuities are smaller than single-life annuities because both lives must remain alive for each payment.

## Last-survivor insurance present value

A last-survivor insurance pays one unit at the end of the year of the second death. Its present value can be derived from single-life insurance values by inclusion-exclusion: the second-death time is the maximum of the two death years, so $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$, where $A_{xy}^{\text{first}}$ is the insurance paid at the first death with present value based on $\min(K_x,K_y)$. For independent constant-survival lives, the first-death survival probability to year $k$ is $(p_1p_2)^k$, so $A_{xy}^{\text{first}}=q_j v/(1-p_jv)$ with $p_j=p_1p_2$ and $q_j=1-p_j$. With $p_1=0.9$, $p_2=0.8$, $i=0.05$, $A_x=2/3$, $A_y=0.8$ and $A_{xy}^{\text{first}}=0.848485$, giving $A_{\overline{xy}}=0.666667+0.800000-0.848485=0.618182$.

## Definition and notation

For two lives aged $x$ and $y$ with joint survival probabilities ${}_t p_{xy}=\Pr(T_x>t,T_y>t)$, the joint-life annuity-due is $\ddot a_{xy}=\sum_{k=0}^\infty v^k{}_k p_{xy}$, the first-death insurance is $A_{xy}^{\text{first}}=\sum_{k=0}^\infty v^{k+1}({}_k p_{xy}-{}_{k+1}p_{xy})$, and the last-survivor insurance is $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$. If the lives are independent, ${}_t p_{xy}={}_t p_x{}_t p_y$ and under constant annual survival $p_1,p_2$ the joint survival is $(p_1p_2)^t$. All definitions require finite moments and well-defined survival probabilities.

## Assumptions and scope

- The two lives are independent unless a shared frailty or common shock is explicitly modeled.
- Joint-life status exists while both lives are alive; last-survivor status exists while at least one life is alive.
- Benefits and annuities are paid at the stated discrete times and depend only on the status being alive at that time.
- Constant-survival closed forms use annual survival probabilities $p_1,p_2$ constant across years and a constant interest rate.

## Derivation

Independence gives ${}_t p_{xy}=\Pr(T_x>t,T_y>t)=\Pr(T_x>t)\Pr(T_y>t)={}_t p_x{}_t p_y$, and under constant survival this is $(p_1p_2)^t$. Summing $v^k(p_1p_2)^k$ over $k\ge0$ gives $\ddot a_{xy}=1/(1-p_1p_2v)$. For insurance, the first death occurs at the end of year $k+1$ exactly when both survive $k$ years and not both survive $k+1$ years, with probability ${}_k p_{xy}-{}_{k+1}p_{xy}=(p_1p_2)^k(1-p_1p_2)$. Discounting and summing yields $A_{xy}^{\text{first}}=(1-p_j)v/(1-p_jv)$ with $p_j=p_1p_2$. For the last survivor, the death benefit at the maximum of the two death times can be written as the sum of the two single-life benefits minus the first-death benefit by pointwise identity of indicators, giving $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$.

## Worked example

Take $p_1=0.9$, $p_2=0.8$, $i=0.05$ so $v=20/21=0.952381$ and $p_j=0.72$. The five-year joint survival probability is $(0.72)^5=0.193492$. The joint-life annuity-due is $\ddot a_{xy}=1/(1-0.72(20/21))=1/(1-0.685714)=3.181818$. Single-life values are $A_x=0.666667$ and $A_y=0.800000$, while the first-death insurance is $A_{xy}^{\text{first}}=(0.28)(0.952381)/(1-0.685714)=0.266667/0.314286=0.848485$. Hence the last-survivor insurance is $0.666667+0.800000-0.848485=0.618182$. As a check, the last-survivor value is smaller than the larger single-life value $A_y=0.8$ because it pays at the later of the two deaths, which is discounted more heavily.

## Counterexample

Independence is essential for multiplying survival probabilities. Suppose a common fatal accident kills both lives together with probability 0.1 and otherwise both survive with probability 0.9. Then each life has marginal survival probability 0.9, but joint survival is 0.9, not $0.9^2=0.81$. Using the product formula understates joint survival and overstates joint-life annuity values. Similarly, positive selection correlation, such as spouses sharing long-lived habits, makes joint survival exceed the product of marginals.

## Common mistake

A common mistake is to confuse the joint-life status $(xy)$ with the last-survivor status $(\overline{xy})$. The joint-life insurance pays at the first death, whereas the last-survivor insurance pays at the second death; writing $A_{xy}$ for the last-survivor value leads to using the wrong survival probabilities and the wrong expected timing. Another error is to multiply survival probabilities of dependent lives without justification, or to assume that if $p_1=0.9$ and $p_2=0.8$ the joint survival per year is $0.9+0.8-1=0.7$ (the probability at least one survives) instead of $0.9(0.8)=0.72$ for both surviving.

## Related concepts

This lesson builds on Whole-life insurance present value and The multiplication rule. It provides the foundation for Reversionary annuities and contingent insurances.
