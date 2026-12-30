# Birnbaum importance and fault-tree analysis

Birnbaum importance measures how much system reliability changes when one component's reliability changes while all other component reliabilities are held fixed. It is the partial derivative of system reliability with respect to a component reliability and equals the probability that the component is pivotal: system works if the component works and fails if it fails. Importance guides fault-tree diagnosis, maintenance priorities and redundancy allocation.

## Definition and notation

For a coherent system with component reliabilities $p_1, \dots, p_n$ and system reliability $R(p_1, \dots, p_n)$, the Birnbaum importance of component $i$ is
$$I_B(i) = \frac{\partial R}{\partial p_i} = R(p_i = 1) - R(p_i = 0).$$
The equality to the difference follows because reliability is multilinear in each $p_i$ when component states are independent and binary: fixing other component states, $R$ is affine in $p_i$.

For a series system, the system works only if component $i$ works and all other components work, so
$$I_B(i) = \prod_{j \ne i} p_j.$$
For a parallel system, component $i$ is pivotal only when all other components fail, so
$$I_B(i) = \prod_{j \ne i} (1 - p_j).$$
For a 2-out-of-3 voting system with identical component reliability $p$, system reliability is
$$R(p) = 3p^2 - 2p^3, \qquad \frac{\partial R}{\partial p_i} = 6p(1-p).$$
The fault-tree dual uses OR gates for parallel failure logic and AND gates for series failure logic. If a top event is the union of independent basic failure events with probabilities $q_j = 1-p_j$, top-event probability can be computed by inclusion-exclusion or by fault-tree reduction.

## Assumptions and derivation

Birnbaum importance assumes a coherent system with independent binary components, fixed mission time and component reliabilities $p_i$ that can be perturbed while others stay fixed. It assumes the system structure function does not change when a component reliability changes. It does not assume components are identical unless a formula uses a common $p$. In a fault tree, gates are assumed to represent Boolean logic on independent basic events unless common-cause dependencies are explicitly modeled.

Because $R(p)$ is multilinear in each coordinate under independence, write it as $R(p) = p_i R_i(1) + (1-p_i) R_i(0)$ where $R_i(1)$ is system reliability with component $i$ forced working and other components random and $R_i(0)$ is reliability with component $i$ forced failed. Differentiating with respect to $p_i$ yields $I_B(i) = R_i(1) - R_i(0)$. This is also the probability that the component is critical, meaning other components are in a configuration where flipping component $i$ flips system state.

For a series system, forcing component $i$ failed forces system failure so $R_i(0)=0$ while forcing it working leaves reliability of the remaining series components $\prod_{j \ne i}p_j$, giving the product formula. For a parallel system, forcing component $i$ working makes system work so $R_i(1)=1$, while forcing it failed leaves system working only if another component works with probability $1 - \prod_{j \ne i}(1-p_j)$, so difference equals $\prod_{j \ne i}(1-p_j)$. For 2-out-of-3, reliability $3p^2-2p^3$ comes from exactly two or three working components; differentiating gives $6p-6p^2 = 6p(1-p)$, which attains maximum 1.5 at $p=0.5$.

## Algorithm and worked example

For a structure function, either differentiate the reliability polynomial or force component $i$ working and failed and subtract the two reliabilities. For fault-tree analysis, translate OR gates to unions and AND gates to intersections, compute minimal cut sets, then evaluate probability by inclusion-exclusion or disjoint decomposition. Rank components by $I_B$ to prioritize reliability improvements; the component with larger importance yields greater systemic reliability gain per unit increase in its reliability.

Worked example. In a three-component series system, suppose the other two components have reliabilities 90 and 80 percent. The Birnbaum importance of the remaining component is
<!-- verify: I_B is defined by the surrounding importance formula; manual arithmetic gives 0.72 -->
$$I_B = \frac{90}{100} \times \frac{80}{100} = 0.7200.$$
Increasing that component's reliability by 0.01 increases system reliability by about 0.0072.

In a three-component parallel system with the other two reliabilities 90 and 80 percent, their failure probabilities are 0.10 and 0.20, so
<!-- verify: I_B is defined by the surrounding importance formula; manual arithmetic gives 0.02 -->
$$I_B = 0.10 \times 0.20 = 0.0200.$$
In a parallel system a component matters most when others are unreliable.

For a 2-out-of-3 system with component reliability $p = 70$ percent,
$$I_B = 6p(1-p) = 6 \times 0.70 \times 0.30 = 1.2600.$$
Importance can exceed one: at $p = 0.5$ the value is 1.5, so Birnbaum importance is a sensitivity derivative rather than a probability bounded by one.

## Counterexample

Treating Birnbaum importance as a probability constrained to $[0,1]$ leads to error for redundant systems. At $p=0.5$ in a 2-out-of-3 voting system, the derivative is 1.5. A small increase $\Delta p$ in component probability increases system reliability by approximately $1.5\Delta p$, which is possible because one component improvement can flip system state in multiple combinations of other components.

A second counterexample is comparing importance across components when reliabilities depend on the same improvement budget but system reliability is not multilinear because components are dependent. With common-cause failures, forcing one component working may also give information about others; the difference $R(1)-R(0)$ and partial derivative formula no longer captures causal sensitivity and structural importance alone can mislead maintenance decisions.

## Common mistakes

Students often confuse Birnbaum importance with the component's own reliability $p_i$ or with criticality probability including the component's failure probability. Birnbaum importance is the conditional pivot probability $R(1)-R(0)$ holding other reliabilities fixed, while the probability the component is critical and actually fails also multiplies by $(1-p_i)$.

Another mistake reverses series and parallel formulas, assigning product of reliabilities to parallel systems. In series, increasing a component matters in proportion to the reliability of others; in parallel it matters in proportion to the failure probability of others. Students also treat importance as ranking components independently of the system state; importance changes as component reliabilities change because it depends on other $p_j$.

## Related concepts

Birnbaum importance builds on coherent structure functions and differentiates series, parallel and $k$-out-of-$n$ reliability polynomials. It connects to fault-tree analysis through minimal cut sets and to maintenance prioritization and redundancy allocation in reliability engineering.
