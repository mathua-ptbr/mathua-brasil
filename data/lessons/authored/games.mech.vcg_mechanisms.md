# Vickrey-Clarke-Groves mechanisms

The Vickrey-Clarke-Groves (VCG) mechanism generalizes the second-price auction to allocations with multiple bidders, items or public projects. It chooses the allocation that maximizes total reported welfare and charges each agent the externality its presence imposes on others. VCG is strategy-proof and chooses efficient allocations, though payments may have budget-balance limitations.

## Welfare-maximizing allocation

Suppose two bidders each receive one of two items. Bidder A values item 1 at $a_1$ and item 2 at $a_2$, while bidder B values item 1 at $b_1$ and item 2 at $b_2$. The two possible assignments have total welfare
$$a_1+b_2\quad\text{and}\quad a_2+b_1,$$
so the efficient welfare is $\max(a_1+b_2,\ a_2+b_1)$. For example with $a_1=40$, $a_2=15$, $b_1=20$ and $b_2=30$, the assignments yield 70 and 35, so A gets item 1 and B gets item 2 with total welfare 70. The VCG mechanism chooses such an allocation regardless of ownership.

## VCG payments as externalities

Each VCG bidder pays the welfare loss its presence imposes on others. In the two-item assignment above, if A receives item 1 and B receives item 2, then without A bidder B could take the better of the two items, earning $\max(b_1,b_2)$. With A present, B gets item 2 worth $b_2$. Therefore A's VCG payment is
$$p_A=\max(b_1,b_2)-b_2.$$
For example with $b_1=20$ and $b_2=30$, the payment is $\max(20,30)-30=0$; if instead $b_1=45$ and $b_2=30$, the payment is $45-30=15$. The payment depends only on how A's presence changes B's welfare, not on A's own report.

## Pivotal agents in public projects

For a public project with cost $C$, suppose agent $i$ values the project at $v_i$ while all other agents together value it at $s$. If the project fails without agent $i$ but passes with agent $i$, agent $i$ is pivotal. Without $i$ the others obtain zero net surplus; with $i$ the project's net surplus to others is $s-C$. The VCG payment of the pivotal agent is the resulting externality
$$p_i=C-s.$$
For example with project cost $C=200$, agent $i$'s value $v_i=80$ and others' total value $s=150$, the project passes because $80+150\ge200$, while without $i$ it would fail because $150<200$. Agent $i$ pays $200-150=50$, which is at most its value 80, so truthful participation is worthwhile.

## Definition

A Vickrey-Clarke-Groves mechanism for a set of agents $N$ with reported types and an outcome set $Y$ consists of an allocation rule
$$y^*(\hat\theta)=\arg\max_{y\in Y}\sum_{i\in N}v_i(y,\hat\theta_i)$$
and payment rules $p_i(\hat\theta)=h_i(\hat\theta_{-i})-\sum_{j\ne i}v_j(y^*(\hat\theta),\hat\theta_j)$, where $h_i$ is any function independent of agent $i$'s report. Each agent's payment equals the loss it imposes on others relative to the welfare others could achieve without it, up to the arbitrary constant $h_i(\hat\theta_{-i})$. Truthful reporting is a dominant strategy for every agent.

## Derivation

Agent $i$'s utility when the mechanism implements allocation $y^*(\hat\theta)$ is $v_i(y^*(\hat\theta),\theta_i)-p_i(\hat\theta)$. Substituting the payment rule gives
$$u_i=v_i(y^*(\hat\theta),\theta_i)+\sum_{j\ne i}v_j(y^*(\hat\theta),\hat\theta_j)-h_i(\hat\theta_{-i}).$$
The last term is independent of agent $i$'s own report because $h_i$ depends only on others' reports. The first two terms together equal total reported welfare at the chosen allocation, which the VCG allocation rule maximizes. Hence submitting the truthful type $\hat\theta_i=\theta_i$ maximizes agent $i$'s utility regardless of others' reports, establishing dominant-strategy incentive compatibility. For a single item the payment reduces to the highest competing bid; for a pivotal public-project agent it reduces to $C-s$.

## Worked example

Two items are assigned to two bidders. Bidder A reports values $(60,10)$ and bidder B reports $(20,40)$. Assignment A-item 1 plus B-item 2 gives total welfare $60+40=100$; the swap gives $10+20=30$. Thus A gets item 1 and B gets item 2. Without A, B's best option would be item 2 worth 40, which is also what B gets with A, so A's VCG payment is $40-40=0$. If B had reported $(50,40)$ instead, without A B would take item 1 worth 50 while with A B gets item 2 worth 40, so A's payment would be $50-40=10$.

## Counterexample

VCG payments need not balance the budget. In a public-project setting with two agents who each value a project at 60 and project cost 100, both are pivotal if removing either makes total value $60<100$. Each agent's VCG payment is $100-60=40$, so total payments are 80, less than the project cost 100, creating a deficit. Alternatively if the cost is 100 and others' values are such that payments exceed costs in other configurations, the mechanism can run a surplus. VCG guarantees efficiency and truthfulness, not budget balance.

### Common mistake

Students sometimes charge each bidder its own value or the cost share rather than the externality on others. The VCG payment is the welfare others lose because the bidder participates, not the bidder's private value or a proportional split of project cost.

## Related concepts

This lesson builds on Second-price Vickrey and ascending English auctions and Transferable-utility coalitional games. It provides the foundation for Myerson-Satterthwaite bilateral trade impossibility.
