# Coherent reliability systems and structure functions

A reliability system combines component working states into a system working state. Coherent systems are those whose structure function is monotone: improving a component from failed to working cannot turn a working system into a failed one, a system of all failed components fails and a system of all working components works. Series and parallel configurations are the building blocks of coherent systems and their reliabilities combine under assumed independence.

## Definition and notation

Let components be indexed $i = 1, \dots, n$ with binary states $x_i \in \{0,1\}$, where $x_i = 1$ means component $i$ works and $x_i = 0$ means it fails. A system state is given by a Boolean structure function $\phi(x_1,\dots,x_n) \in \{0,1\}$. The system is coherent if $\phi$ is nondecreasing in each coordinate, $\phi(0,\dots,0) = 0$ and $\phi(1,\dots,1) = 1$. A minimal path set is a smallest set of components whose all working guarantees system working; a minimal cut set is a smallest set whose all failing guarantees system failure.

Series and parallel structure functions are
$$\phi_{\text{series}}(x) = \prod_{i=1}^{n} x_i, \qquad \phi_{\text{parallel}}(x) = 1 - \prod_{i=1}^{n}(1 - x_i).$$
When components are independent with working probabilities $p_i$, system reliability is
$$R_{\text{series}} = \prod_{i=1}^{n} p_i, \qquad R_{\text{parallel}} = 1 - \prod_{i=1}^{n}(1-p_i).$$
For a two-branch series-parallel system where branch 1 has components 1 and 2 in series and branch 2 has component 3, reliability is
$$R = 1 - (1 - p_1 p_2)(1 - p_3).$$
In percent, a reliability probability $R$ corresponds to $100R$ percent.

## Assumptions and derivation

Reliability formulas for combined systems assume component states are independent random variables, each component has a fixed working probability over the mission period and component failures are binary and permanent within the period. Coherence assumes monotonicity and boundary conditions on the structure function; it does not by itself imply independence or identical component probabilities.

For a series system, the system works if and only if every component works and by independence the joint probability is the product of individual probabilities. Its minimal cut sets are the singletons: any one component failing suffices to fail the system. Its only minimal path set is all $n$ components.

For a parallel system, the system fails if and only if every component fails. Independence gives failure probability $\prod_i(1-p_i)$, so reliability is one minus that product. Minimal path sets are singletons because any one working component suffices and the minimal cut set is all components.

For the series-parallel configuration, branch 1 works with probability $p_1 p_2$ by series multiplication. The two branches operate in parallel, so failure requires branch 1 to fail and branch 2 to fail; independence of all components gives failure probability $(1-p_1p_2)(1-p_3)$ and reliability one minus failure probability. Minimal path sets are $\{1,2\}$ and $\{3\}$; minimal cut sets are $\{3\}$ combined with any one of $\{1\}$ or $\{2\}$, giving $\{1,3\}$ and $\{2,3\}$. Computing reliability by inclusion-exclusion of minimal cuts yields the same result.

## Algorithm and worked example

Identify the system logic as a monotone Boolean function, reduce it to minimal path sets or minimal cut sets, then compute probability under independence using products for series and one minus products for parallel. For a small tree of series and parallel blocks, simplify bottom-up block by block; each block's reliability becomes the effective component probability at its parent. Check boundary cases: a block with no path fails, a parallel block with any perfectly reliable component is perfectly reliable.

Worked example. A series system has three independent components with reliabilities 90, 80 and 70 percent. Its system reliability is
$$R = 0.90 \times 0.80 \times 0.70 = 0.504 = 50.40 \text{ percent}.$$

A parallel system has three independent components with reliabilities 50, 40 and 30 percent. Its failure probability is $0.50 \times 0.60 \times 0.70 = 0.21$, so system reliability is
$$R = 1 - 0.21 = 0.79 = 79.00 \text{ percent}.$$

For a two-branch series-parallel system, let $p_1 = 80$ percent and $p_2 = 90$ percent be components in series on branch 1 and let $p_3 = 60$ percent be the single component on branch 2. Branch 1 reliability is $0.80 \times 0.90 = 0.72$. Then
$$R = 1 - (1 - 0.72)(1 - 0.60) = 1 - 0.28 \times 0.40 = 1 - 0.112 = 0.888 = 88.80 \text{ percent}.$$

## Counterexample

Independence is essential to multiplying component reliabilities in series. Suppose two components each have reliability 0.90 but fail together due to a shared power supply so their states are perfectly correlated. Then the series system works only when both work, which occurs with probability 0.90, not $0.90^2 = 0.81$. Positive dependence increases series reliability relative to the independence product while reducing parallel reliability because common-cause failure defeats redundancy.

A second counterexample is a nonmonotone structure function such as a system that works only if exactly one of two components works (an exclusive-or configuration). It fails if both work, so improving one component from working to failed can turn a working system into a failed one; coherence fails and series-parallel reliability algebra does not apply.

## Common mistakes

Students frequently multiply failure probabilities for a parallel system instead of multiplying them for failure and then subtracting from one. For two components with reliabilities 0.9 and 0.9, parallel reliability is $1 - 0.1 \times 0.1 = 0.99$, not $0.1 \times 0.1 = 0.01$ or $0.9 \times 0.9 = 0.81$.

Another mistake applies independence formulas to components with shared environment or common-cause failures. A third confuses a minimal path set with a minimal cut set; path sets are sufficient for success while cut sets are sufficient for failure. When combining branch reliabilities, students sometimes average reliabilities of parallel branches instead of computing $1 - \prod(1-R_i)$.

## Related concepts

Coherent systems theory underpins series and parallel reliability and $k$-out-of-$n$ systems. Birnbaum importance differentiates system reliability with respect to component reliability and fault trees combine OR and AND gates corresponding to parallel and series failure logic.
