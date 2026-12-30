# Food-web complexity and May's stability bound

Ecologists once expected more complex food webs with many species and strong links to be more stable. Robert May modeled large random communities with random interaction matrices and found the opposite tendency: stability becomes less likely as species richness, connectance or interaction strength increases. May's bound provides a simple local-stability heuristic comparing interaction strength times the square root of species times connectance to one.

## Model assumptions

Consider an $S$-species community linearized at equilibrium as $\dot{\mathbf{u}}=J\mathbf{u}$ where $J$ is a large $S\times S$ random matrix. Diagonal entries represent self-regulation and are set negative, for example $-1$, while off-diagonal entries are zero with probability $1-C$ and drawn independently from a distribution with variance $\sigma^2$ with probability $C$, where $C\in(0,1)$ is connectance. The classical May model sets the diagonal self-regulation to $-1$, assumes zero mean and independent entries and asks for the radius of eigenvalues in the complex plane as $S$ grows.

## May random matrix model of food webs

May modeled the community Jacobian as $J=-I+A$ where $A$ is a random matrix with each off-diagonal entry nonzero with probability $C$ and nonzero values of typical magnitude $\sigma$. Mean interaction strength is taken zero so that mutualistic or competitive bias does not dominate. The stability of the equilibrium requires every eigenvalue of $J$ to have negative real part. Because $J=-I+A$, stability is equivalent to every eigenvalue of $A$ lying inside the unit disk centered at zero. A symmetric random matrix with variance $\sigma^2$ has eigenvalues spread with radius of order $\sigma\sqrt{SC}$ by Wigner semicircle scaling. For non-symmetric matrices the Girko circular law gives a disk of eigenvalues of radius $\sigma\sqrt{SC}$ in the large-$S$ limit.

## Derivation

### Stability bound and critical interaction strength

May's criterion compares $\sigma\sqrt{SC}$ with the self-regulation strength, here one. The community is locally stable with high probability in the large-$S$ limit when $\sigma\sqrt{SC}<1$ and unstable when the inequality is reversed. Solving for the critical interaction strength gives $\sigma_c=\frac{1}{\sqrt{SC}}$. For fixed $S$ and $C$ the bound says that stronger average interactions make instability more likely. The result is asymptotic and probabilistic: an individual realization can be stable beyond the threshold or unstable below it, but the probability concentrates as $S$ grows. A complexity parameter $\mathcal{C}=\sigma\sqrt{SC}$ is used as a dimensionless diagnostic.

## Species richness and connectance trade-off

The stability condition can also be solved for the maximum number of species compatible with given $\sigma$ and $C$: $S_c=\frac{1}{\sigma^2 C}$. Doubling species richness halves the permitted interaction variance at fixed connectance, so larger random webs require weaker average interactions to retain local stability. Increasing connectance has the same destabilizing effect as increasing $S$, which is why May's result challenged the intuition that richer and more connected food webs are automatically more stable. The bound does not forbid complex stable webs; it says that complexity must be compensated by weak links, self-regulation or structured interaction patterns such as modularity and trophic hierarchy.

## Worked example

Take $S=100$, connectance $C=0.20$ and interaction strength $\sigma=0.30$. Then $SC=20$, $\sqrt{SC}=\sqrt{20}\approx 4.472$ and the May complexity parameter is $\sigma\sqrt{SC}=0.30\cdot 4.472\approx 1.342>1$. The random-matrix prediction is therefore instability. The critical interaction strength at this $S$ and $C$ is $\sigma_c=1/\sqrt{20}\approx 0.224$. To restore stability with $\sigma=0.30$ and $C=0.20$ one would need maximum richness $S_c=\frac{1}{0.3^2\cdot 0.2}=\frac{1}{0.018}\approx 55.56$ species, so the predicted threshold lies between 55 and 56 species.

## Counterexample and limitations

May's bound is a large-random-matrix approximation, not a theorem about every food web. Real communities often have non-random structure: strong self-regulation, weak feeding links, modular compartments and asymmetric trophic interactions that can stabilize webs above the random bound. The model also takes equilibrium interaction strengths constant and ignores nonlinear extinction, dispersal and environmental noise. Applying $\sigma_c=1/\sqrt{SC}$ to a small web with $S=2$ or a structured matrix can give misleading results because asymptotic random-matrix assumptions fail. Finally, connectance $C$ as a probability must lie between zero and one; plugging percentages such as 20 instead of 0.20 misplaces the threshold by orders of magnitude.

### Common mistake

Students often invert the inequality, claiming that larger $\sigma\sqrt{SC}$ means more stable because more interactions bind the community together. In May's result larger complexity parameter means more likely instability. Another error is to treat $S_c$ as an integer count with certainty; it is a continuous threshold from an asymptotic bound. Finally, they may use connectance as a percentage in $\sigma\sqrt{SC}$ without converting 20 percent to 0.20.

## Related concepts

This lesson builds on community Jacobian stability and linear algebra. It connects to food-web structure, biodiversity and the stability-complexity debate in ecology.
