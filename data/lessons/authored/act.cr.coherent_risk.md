# Artzner axioms and coherent risk measures

A coherent risk measure satisfies four axioms that capture basic requirements for risk capital: monotonicity, translation invariance, positive homogeneity and subadditivity. These axioms ensure that larger losses require more capital, adding a deterministic amount increases capital by that amount, scaling a position scales capital, and combining risks does not increase required capital beyond the sum of separate capitals. Expected shortfall is the canonical coherent risk measure, while Value-at-Risk fails subadditivity.

## Translation invariance and scaling

Translation invariance says that adding a deterministic loss $c$ to a position shifts its risk measure by exactly $c$: $\rho(X+c)=\rho(X)+c$. Positive homogeneity says scaling a position by $a\ge0$ scales the risk measure by $a$: $\rho(aX)=a\rho(X)$. Combining the two gives $\rho(aX+c)=a\rho(X)+c$. With $\rho(X)=10{,}000$, scale $a=1.5$ and deterministic shift $c=-2{,}000$, the risk measure of $Y=1.5X-2{,}000$ is $1.5(10{,}000)-2{,}000=15{,}000-2{,}000=13{,}000$. These two axioms make risk capital homogeneous in units and responsive to certain cash flows.

## Subadditivity and diversification benefit

Subadditivity requires $\rho(X+Y)\le\rho(X)+\rho(Y)$ for all loss variables $X,Y$. The difference $\rho(X)+\rho(Y)-\rho(X+Y)$ is the diversification benefit: it measures how much capital is saved by pooling two risks into one portfolio. With individual capitals $\rho_1=10{,}000$ and $\rho_2=12{,}000$ and combined capital $\rho_{12}=18{,}000$, the diversification benefit is $10{,}000+12{,}000-18{,}000=4{,}000$. If the combined capital exceeded the sum, the inequality would be violated and the measure would penalize diversification, as Value-at-Risk can do for discontinuous or skewed risks.

## Convex combinations of coherent risk measures

Coherent risk measures are closed under convex combinations: if $\rho_1$ and $\rho_2$ are coherent and $w\in[0,1]$, then $\rho=w\rho_1+(1-w)\rho_2$ is coherent. All four axioms are linear inequalities preserved by nonnegative weighting. With $r_1=10{,}000$, $r_2=15{,}000$ and weight $w=0.40$, the combined measure value is $0.40(10{,}000)+0.60(15{,}000)=4{,}000+9{,}000=13{,}000$. Monotonicity also makes the measure sensitive to pointwise ordering: if $X\le Y$ surely, then $\rho(X)\le\rho(Y)$, so increasing a loss cannot reduce required capital.

## Definition and notation

A risk measure $\rho$ on a space of loss variables is coherent if it satisfies four axioms: monotonicity ($X\le Y$ implies $\rho(X)\le\rho(Y)$), translation invariance ($\rho(X+c)=\rho(X)+c$ for deterministic $c$), positive homogeneity ($\rho(aX)=a\rho(X)$ for $a\ge0$), and subadditivity ($\rho(X+Y)\le\rho(X)+\rho(Y)$). The combination of translation invariance and positive homogeneity gives $\rho(aX+c)=a\rho(X)+c$. The diversification benefit for two risks is $\rho(X)+\rho(Y)-\rho(X+Y)\ge0$. A convex combination $w\rho_1+(1-w)\rho_2$ of coherent measures with $w\in[0,1]$ is again coherent.

## Assumptions and scope

- Loss variables $X,Y$ belong to a common vector space of integrable random variables on which the risk measure is finite and real-valued.
- The constants $a\ge0$ and $c\in\mathbb{R}$ are deterministic, not random, for homogeneity and translation invariance.
- The four Artzner axioms are required to define coherence; translation invariance and positive homogeneity are often combined into one affine axiom.
- Subadditivity requires joint evaluation on the same probability space so that the joint distribution of $X+Y$ is well defined.

## Derivation

The affine formula follows immediately from two axioms: applying positive homogeneity to $aX$ gives $\rho(aX)=a\rho(X)$, then applying translation invariance with constant $c$ gives $\rho(aX+c)=a\rho(X)+c$. Subadditivity rearranges to $\rho(X)+\rho(Y)-\rho(X+Y)\ge0$, which defines the diversification benefit. For convex combinations, let $\rho=w\rho_1+(1-w)\rho_2$ with $w\in[0,1]$. Monotonicity holds because $w\ge0$ and $1-w\ge0$; translation invariance gives $w(\rho_1(X)+c)+(1-w)(\rho_2(X)+c)=\rho(X)+c$; positive homogeneity gives $w a\rho_1(X)+(1-w)a\rho_2(X)=a\rho(X)$; and subadditivity follows from $w(\rho_1(X)+\rho_1(Y))+(1-w)(\rho_2(X)+\rho_2(Y))\ge w\rho_1(X+Y)+(1-w)\rho_2(X+Y)$.

## Worked example

Translation and scaling: let $\rho(X)=10{,}000$, $a=1.5$ and $c=-2{,}000$. Then $\rho(aX+c)=a\rho(X)+c=1.5(10{,}000)-2{,}000=13{,}000$. Subadditivity: if $\rho(X)=10{,}000$, $\rho(Y)=12{,}000$ and $\rho(X+Y)=18{,}000$, the diversification benefit is $10{,}000+12{,}000-18{,}000=4{,}000$, consistent with $\rho(X+Y)\le\rho(X)+\rho(Y)$. Convex combination: with $r_1=10{,}000$, $r_2=15{,}000$ and $w=0.40$, $0.40(10{,}000)+0.60(15{,}000)=13{,}000$. As a check, $w=1$ returns $10{,}000$ and $w=0$ returns $15{,}000$, so the combination stays within the range of the two measures.

## Counterexample

Value-at-Risk is not coherent because it fails subadditivity. Take two independent risky positions that each lose 100 with probability 0.05 and zero otherwise. At $\alpha=0.95$, each position has $\operatorname{VaR}_{0.95}=0$, while the combined loss is positive with probability $1-0.95^2=0.0975>0.05$, so $\operatorname{VaR}_{0.95}(X+Y)=100>0+0$. Subadditivity fails. Another failure is to claim that any positively homogeneous translation-invariant measure is coherent; the standard deviation $\sigma(X)$ satisfies positive homogeneity but not translation invariance $\sigma(X+c)=\sigma(X)\ne\sigma(X)+c$, and maximum loss can fail translation invariance at the boundary if not defined on all real shifts.

## Common mistake

A common error is to omit the nonnegativity restriction $a\ge0$ in positive homogeneity; for $a<0$, scaling a loss by a negative number reverses its sign and is not a coherent diversification operation. Another mistake is to treat the diversification benefit as $\rho(X+Y)-\rho(X)-\rho(Y)$ without the sign, reporting a negative benefit under subadditivity. In convex combinations, learners sometimes write weights that sum to something other than one or allow negative weights; convex weight $w\in[0,1]$ requires both nonnegative weights summing to one. Finally, translation invariance uses a deterministic constant $c$, not a random variable.

## Related concepts

This lesson builds on Tail Value-at-Risk and expected shortfall. It supports later risk aggregation and capital applications in the domain.
