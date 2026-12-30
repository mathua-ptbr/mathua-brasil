# High-temperature and cluster expansions

While Peierls contours control lattice models at low temperature ($\beta \gg 1$), the opposite high-temperature regime ($\beta \ll 1$) requires a complementary convergent expansion around the independent infinite-temperature state. Using the exact Ising identity $e^{\beta J \sigma_x \sigma_y} = \cosh(\beta J)(1 + \sigma_x\sigma_y\tanh(\beta J))$, the partition function converts into a gas of geometric **polymers** (connected subgraphs or closed Eulerian loops) whose weights vanish as $(\tanh\beta J)^{|E|}$. The **Kotecky-Preiss cluster expansion** takes the logarithm of this polymer partition function into an absolutely convergent series over connected clusters of overlapping polymers, proving analyticity of the free energy, uniqueness of the Gibbs state and exponential decay of correlations at high temperature!

## High-temperature graphical expansion of the Ising model

Consider the zero-field Ising model on a finite graph $G = (\Lambda, E)$ with coupling $J$. Since $\sigma_x\sigma_y \in \{-1, +1\}$, every bond Boltzmann factor expands exactly as
$$e^{\beta J \sigma_x \sigma_y} = \cosh(\beta J)\bigl(1 + t\,\sigma_x\sigma_y\bigr), \qquad t = \tanh(\beta J).$$
Multiplying over all edges $e \in E$ and expanding the product over edge subsets $A \subset E$ gives $Z_\Lambda = (\cosh\beta J)^{|E|}\sum_{A \subset E} t^{|A|} \sum_{\sigma \in \{\pm 1\}^\Lambda} \prod_{\{x, y\} \in A} \sigma_x\sigma_y$. Summing over $\sigma_x = \pm 1$ produces 2 if the degree $\deg_A(x)$ is **even** and 0 if $\deg_A(x)$ is **odd**! Thus only **Eulerian subgraphs** (collections of closed edge-disjoint loops where every vertex has even degree) survive:
$$Z_\Lambda = 2^{|\Lambda|}(\cosh\beta J)^{|E|}\sum_{A \subset E \text{ even}} t^{|A|}.$$
Similarly, the numerator of $\langle \sigma_u \sigma_v \rangle_\Lambda$ sums over subgraphs whose ONLY odd-degree vertices are $u$ and $v$ — immediately showing $\langle \sigma_u \sigma_v \rangle_\Lambda = O(t^{\operatorname{dist}(u, v)})$!

## Polymer models and Ursell functions

Abstracting both high-temperature loop gases and low-temperature Peierls contour gases produces a **polymer model**: a set of geometric objects (polymers) $\gamma \in \mathcal{P}$ with small weights $w(\gamma)$ and a symmetric incompatibility relation $\gamma \not\sim \gamma'$ (overlap). Its partition function is $\Xi_\Lambda = \sum_{\Gamma \text{ compatible}} \prod_{\gamma \in \Gamma} w(\gamma)$. Formally expanding $\ln \Xi_\Lambda$ yields the **cluster expansion** over ordered multisets (clusters) of polymers:
$$\ln \Xi_\Lambda = \sum_{n=1}^{\infty} \frac{1}{n!}\sum_{(\gamma_1, \dots, \gamma_n) \in \mathcal{P}^n} \phi^T(\gamma_1, \dots, \gamma_n)\prod_{i=1}^n w(\gamma_i),$$
where the **Ursell function** $\phi^T(\gamma_1, \dots, \gamma_n)$ vanishes unless the incompatibility graph on $\{\gamma_1, \dots, \gamma_n\}$ is **connected** (automatically canceling all volume-squared terms so $\ln\Xi_\Lambda$ is strictly extensive!).

## Kotecky-Preiss convergence criterion and exponential decay

Kotecky and Preiss (1986) established a clean sufficient condition for absolute convergence of the cluster expansion: if there exists a positive function $a(\gamma) > 0$ such that for every polymer $\gamma$, $\sum_{\gamma' \not\sim \gamma} |w(\gamma')|e^{a(\gamma')} \le a(\gamma)$, then $\ln \Xi_\Lambda$ converges absolutely and uniformly in $\Lambda$, proving analyticity of the pressure $\psi(\beta)$ and exponential decay of truncated correlations $|\langle \sigma_x; \sigma_y \rangle| \le C e^{-m|x-y|}$ at high temperature.

## Definition

A **polymer model** consists of a countable set of polymers $\mathcal{P}$, complex weights $w \colon \mathcal{P} \to \mathbb{C}$ and a reflexive symmetric **incompatibility relation** $\gamma \not\sim \gamma'$. For finite $\Lambda \subset \mathcal{P}$, the **polymer partition function** is
$$\Xi_\Lambda = 1 + \sum_{k=1}^{\infty}\frac{1}{k!}\sum_{\substack{(\gamma_1, \dots, \gamma_k) \in \Lambda^k \\ \gamma_i \sim \gamma_j\,(i \neq j)}} \prod_{i=1}^{k} w(\gamma_i).$$
The **Ursell function** of an $n$-tuple $(\gamma_1, \dots, \gamma_n)$ with incompatibility graph $G$ is $\phi^T(\gamma_1, \dots, \gamma_n) = \sum_{H \subset G \text{ spanning connected}} (-1)^{|E(H)|}$ (with $\phi^T(\gamma_1) = 1$ and 0 if $G$ is disconnected).

## Theorem

**Kotecky-Preiss Cluster Expansion Theorem.** Suppose there exists a function $a \colon \mathcal{P} \to (0, \infty)$ such that for every $\gamma \in \mathcal{P}$,
$$\sum_{\gamma' \not\sim \gamma} |w(\gamma')|\,e^{a(\gamma')} \le a(\gamma).$$
Then for every finite $\Lambda \subset \mathcal{P}$, $\Xi_\Lambda \neq 0$ and the cluster expansion
$$\ln \Xi_\Lambda = \sum_{n=1}^{\infty}\frac{1}{n!}\sum_{(\gamma_1, \dots, \gamma_n) \in \Lambda^n} \phi^T(\gamma_1, \dots, \gamma_n)\prod_{i=1}^{n} w(\gamma_i)$$
converges absolutely, with pinned-cluster tail bound $\sum_{n \ge 1}\frac{1}{n!}\sum_{\gamma_1 \not\sim \gamma_0, \dots} |\phi^T(\gamma_1, \dots, \gamma_n)|\prod |w(\gamma_i)| \le a(\gamma_0)$ uniformly in $\Lambda$.

## Proof

We prove the key structural identity (for $n = 2$ and general tree-graph bound) and the inductive Kotecky-Preiss pinning bound. First, for a single site or incompatible pair: if $\gamma_1 \not\sim \gamma_2$, the graph $G$ is a single edge with one connected spanning subgraph (the edge itself), so $\phi^T(\gamma_1, \gamma_2) = -1$. Checking $\ln(1 + w_1 + w_2) = (w_1 + w_2) - \frac{1}{2}(w_1 + w_2)^2 + \dots$: the $w_1 w_2$ coefficient is $\frac{1}{2!}\cdot 2\phi^T(\gamma_1, \gamma_2) = -1$, matching $\ln(1 + w_1 + w_2)$!

In general, let $G$ be the incompatibility graph on $\{1, \dots, n\}$. The **Penrose tree-graph inequality** bounds the alternating sum over all connected spanning subgraphs $H \subset G$ by a sum over spanning **trees** $T \subset G$:
$$|\phi^T(\gamma_1, \dots, \gamma_n)| \le \sum_{T \subset G \text{ spanning tree}} 1.$$
To prove the Kotecky-Preiss bound inductively on the number of polymers $|\Lambda|$, let $b(\gamma) \ge 0$ and define the pinned sum $S_\Lambda(\gamma_0) = \sum_{n=1}^{\infty}\frac{1}{n!}\sum_{\gamma_1, \dots, \gamma_n \in \Lambda} |\phi^T(\gamma_0, \gamma_1, \dots, \gamma_n)| \prod_{i=1}^n |w(\gamma_i)|$. Grouping spanning trees rooted at $\gamma_0$ by the children $\gamma_1, \dots, \gamma_k$ adjacent to $\gamma_0$ (all incompatible with $\gamma_0$) yields the recursive inequality
$$S_\Lambda(\gamma_0) \le \sum_{k=1}^{\infty}\frac{1}{k!}\left(\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|\bigl(1 + S_\Lambda(\gamma')\bigr)\right)^k = \exp\!\left(\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|\bigl(1 + S_\Lambda(\gamma')\bigr)\right) - 1.$$
By induction on the truncated series order $M$ (starting from $S^{(0)} = 0 \le e^{a(\gamma)} - 1$), substituting $1 + S^{(M)}(\gamma') \le e^{a(\gamma')}$ and applying the Kotecky-Preiss hypothesis $\sum_{\gamma' \not\sim \gamma_0} |w(\gamma')|e^{a(\gamma')} \le a(\gamma_0)$ immediately preserves $1 + S^{(M+1)}(\gamma_0) \le e^{a(\gamma_0)}$! Passing $M \to \infty$ proves absolute convergence and the uniform bound $S_\Lambda(\gamma_0) \le e^{a(\gamma_0)} - 1$, ensuring $\Xi_\Lambda = \exp(\ln\Xi_\Lambda) \neq 0$ and analyticity in $w$.

## Worked example

Consider the high-temperature expansion of the zero-field Ising model on a single $2 \times 2$ plaquette (a 4-cycle with $|\Lambda| = 4$ sites and $|E| = 4$ edges) with $t = \tanh(\beta J) = 0.5$. The only even-degree edge subsets of a 4-cycle are the empty set ($|A| = 0$, 1 subgraph) and the full 4-cycle ($|A| = 4$, 1 subgraph). Thus
$$Z_{\text{plaq}} = 2^4 (\cosh\beta J)^4 (1 + t^4) = 16(\cosh\beta J)^4 (1 + 0.0625) = 17(\cosh\beta J)^4.$$
For two opposite vertices $u, v$ on the 4-cycle (distance 2), the subgraphs with odd degree ONLY at $\{u, v\}$ are the two length-2 paths around the square, so the exact two-point correlation is
$$\langle \sigma_u \sigma_v \rangle = \frac{2t^2}{1 + t^4} = \frac{2(0.25)}{1.0625} = \frac{0.5}{1.0625} = \frac{8}{17} \approx 0.4706.$$
Checking the Kotecky-Preiss condition for hard-core monomer gas on $\mathbb{Z}^d$ (coordination $z = 2d$, each monomer incompatible with itself and $2d$ neighbors, total $2d+1$ conflicts) with fugacity $|w|$: choosing $a(\gamma) = a > 0$ requires $(2d+1)|w|e^a \le a$; optimizing at $a = 1$ yields the classic Dobrushin-Kotecky-Preiss analyticity radius $|w| \le \frac{1}{(2d+1)e}$.

## Counterexample

The cluster expansion converges **only inside its disk of analyticity** around $w = 0$ and diverges when approaching a Lee-Yang or hard-core phase-transition singularity! For a hard-core lattice gas on $\mathbb{Z}^2$ ($2d + 1 = 5$), the Kotecky-Preiss theorem proves convergence for $|w| \le \frac{1}{5e} \approx 0.0736$. At negative fugacity $w = -w_c \approx -0.1193$ (the Yang-Lee edge singularity on $\mathbb{Z}^2$), the partition function $\Xi_\Lambda(w)$ develops complex zeros pinching the real axis, so the cluster series for $\ln\Xi_\Lambda$ diverges even though the physical positive-fugacity phase transition occurs much higher around $w_{\mathrm{phys}} \approx 3.796$!

### Common mistake

Students often apply the high-temperature loop expansion $\sum_{A \text{ even}} t^{|A|}$ to an Ising model with a **nonzero magnetic field** $h \neq 0$ without adding vertex factors. When $h \neq 0$, $e^{\beta h\sigma_x} = \cosh(\beta h)(1 + \sigma_x\tanh(\beta h))$ permits **odd-degree** vertices weighted by $\tanh(\beta h)$ (monomers capping open paths), so non-Eulerian subgraphs survive!

## Related concepts

This lesson builds on Infinite-volume Gibbs states and DLR equations. It complements Peierls' low-temperature expansion and underpins constructive quantum field theory and rigorous perturbation theory.
