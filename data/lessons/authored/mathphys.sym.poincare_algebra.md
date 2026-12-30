# Poincare group, Casimir invariants and Lie algebra

Full relativistic symmetry combines Lorentz transformations with spacetime translations into the ten-dimensional **Poincare group** $\mathrm{ISO}^{+}(1, 3) = \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ (and its universal double cover $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$). Every elementary relativistic quantum system transforms under an irreducible unitary representation of $\widetilde{\mathcal{P}}$. By Schur's lemma, the two polynomial Casimir operators of the Poincare Lie algebra — squared four-momentum $P^2$ and squared Pauli-Lubanski pseudovector $W^2$ — act as constants on every irreducible representation, giving the exact group-theoretic origin of **mass** and **spin**.

## Semidirect product and the ten Poincare generators

An element $(a, \Lambda) \in \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ acts on Minkowski spacetime by $x \mapsto \Lambda x + a$, with group multiplication $(a_1, \Lambda_1)(a_2, \Lambda_2) = (a_1 + \Lambda_1 a_2,\, \Lambda_1\Lambda_2)$. Its ten-dimensional Lie algebra $\mathfrak{iso}(1, 3)$ is spanned by four translation generators $P_\mu$ ($\mu = 0, 1, 2, 3$) and six antisymmetric Lorentz generators $M_{\mu\nu} = -M_{\nu\mu}$ (encoding rotations $J_i = \frac{1}{2}\varepsilon_{ijk}M_{jk}$ and boosts $K_i = M_{0i}$). The structure relations (signature $(+, -, -, -)$, $\hbar = c = 1$) are:
$$[P_\mu, P_\nu] = 0, \qquad [M_{\mu\nu}, P_\rho] = i(\eta_{\nu\rho}P_\mu - \eta_{\mu\rho}P_\nu),$$
$$[M_{\mu\nu}, M_{\rho\sigma}] = i(\eta_{\nu\rho}M_{\mu\sigma} - \eta_{\mu\rho}M_{\nu\sigma} - \eta_{\nu\sigma}M_{\mu\rho} + \eta_{\mu\sigma}M_{\nu\rho}).$$

## Pauli-Lubanski pseudovector and the two Casimir operators

Because translations do not commute with Lorentz transformations, neither $J^2$ nor $M_{\mu\nu}M^{\mu\nu}$ commutes with $P_\rho$. Instead, define the **Pauli-Lubanski four-vector**
$$W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma} M_{\nu\rho} P_\sigma \qquad (\varepsilon^{0123} = +1).$$
It satisfies $W_\mu P^\mu = 0$, $[W_\mu, P_\nu] = 0$ and $[W_\mu, W_\nu] = -i\varepsilon_{\mu\nu\rho\sigma} W^\rho P^\sigma$. Therefore the two Lorentz scalars
$$C_1 = P_\mu P^\mu = (P^0)^2 - \mathbf{P}^2, \qquad C_2 = W_\mu W^\mu$$
commute with all ten generators $P_\mu$ and $M_{\mu\nu}$: they are the two independent **Casimir invariants** of the Poincare algebra.

## Mass and spin from Casimir eigenvalues

On an irreducible unitary representation with timelike momentum $P^2 = m^2 > 0$, go to the rest frame where $p^\mu = (m, 0, 0, 0)$. There $W^0 = 0$ and $W^i = m J^i$ (up to overall sign convention), so $W_\mu W^\mu = -\mathbf{W}^2 = -m^2 \mathbf{J}^2 = -m^2 s(s+1)$. Thus mass $m = \sqrt{C_1}$ and spin $s$ (from $-C_2/m^2 = s(s+1)$) are literally the two eigenvalues of the Poincare Casimir invariants!

## Definition

The **restricted Poincare group** is the semidirect product $\mathcal{P}_+^\uparrow = \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ with product $(a_1, \Lambda_1)(a_2, \Lambda_2) = (a_1 + \Lambda_1 a_2, \Lambda_1 \Lambda_2)$ and Lie algebra $\mathfrak{iso}(1, 3)$ spanned by $\{P_\mu, M_{\mu\nu}\}$. The **Pauli-Lubanski vector** is $W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma} M_{\nu\rho} P_\sigma$; the **Poincare Casimir invariants** are $C_1 = P_\mu P^\mu$ and $C_2 = W_\mu W^\mu$ in the universal enveloping algebra $\mathcal{U}(\mathfrak{iso}(1, 3))$.

## Theorem

**Invariance of the Poincare Casimirs.** Both $C_1 = P_\mu P^\mu$ and $C_2 = W_\mu W^\mu$ belong to the center of $\mathcal{U}(\mathfrak{iso}(1, 3))$, i.e., $[C_k, P_\alpha] = 0$ and $[C_k, M_{\alpha\beta}] = 0$ for $k = 1, 2$ and all $\alpha, \beta$. On any massive irreducible unitary representation with $P^2 = m^2 > 0$ and spin $s \in \frac{1}{2}\mathbb{Z}_{\ge 0}$,
$$C_1 = m^2 I, \qquad C_2 = -m^2 s(s + 1) I.$$

## Proof

First verify $C_1 = P_\mu P^\mu$: clearly $[P_\mu P^\mu, P_\alpha] = 0$ because $[P_\mu, P_\alpha] = 0$. For $M_{\alpha\beta}$, use the derivation rule $[M_{\alpha\beta}, P_\mu P^\mu] = [M_{\alpha\beta}, P_\mu]P^\mu + P_\mu[M_{\alpha\beta}, P^\mu]$:
$$[M_{\alpha\beta}, P_\mu]P^\mu = i(\eta_{\beta\mu}P_\alpha - \eta_{\alpha\mu}P_\beta)P^\mu = i(P_\alpha P_\beta - P_\beta P_\alpha) = 0$$
since $P_\alpha$ and $P_\beta$ commute. Thus $C_1$ is central.

Next check $W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma}M_{\nu\rho}P_\sigma$. Computing $[W^\mu, P_\alpha]$ gives
$$[W^\mu, P_\alpha] = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma}[M_{\nu\rho}, P_\alpha]P_\sigma = -\frac{i}{2}\varepsilon^{\mu\nu\rho\sigma}(\eta_{\rho\alpha}P_\nu - \eta_{\nu\alpha}P_\rho)P_\sigma = -i\varepsilon^{\mu\nu\rho\sigma}\eta_{\rho\alpha}P_\nu P_\sigma = 0$$
because $\varepsilon^{\mu\nu\rho\sigma}$ is antisymmetric in $(\nu, \sigma)$ while $P_\nu P_\sigma$ is symmetric! Therefore $[W_\mu W^\mu, P_\alpha] = 0$. Furthermore, because $W^\mu$ is constructed from tensors $M_{\nu\rho}, P_\sigma$ and the $\mathrm{SO}^{+}(1, 3)$-invariant Levi-Civita tensor $\varepsilon^{\mu\nu\rho\sigma}$, it transforms as a Lorentz four-vector: $[M_{\alpha\beta}, W_\mu] = i(\eta_{\beta\mu}W_\alpha - \eta_{\alpha\mu}W_\beta)$. Hence
$$[M_{\alpha\beta}, W_\mu W^\mu] = [M_{\alpha\beta}, W_\mu]W^\mu + W_\mu[M_{\alpha\beta}, W^\mu] = i(W_\alpha W_\beta - W_\beta W_\alpha) + i(W_\beta W_\alpha - W_\alpha W_\beta) = 0$$
by exact cancellation even though $W_\alpha$ and $W_\beta$ do not commute! Finally, in the rest frame $p = (m, 0, 0, 0)$ we get $W^0 = 0$ and $W^i = -\frac{1}{2}\varepsilon^{ijk0}M_{jk}m = m J^i$, so $C_2 = (W^0)^2 - \mathbf{W}^2 = -m^2 \mathbf{J}^2 = -m^2 s(s+1)$.

## Worked example

A massive relativistic particle has rest mass $m = 4$ (in natural units $\hbar = c = 1$) and spin $s = 3/2$. Compute both Poincare Casimir eigenvalues:
$$C_1 = m^2 = 4^2 = 16,$$
$$C_2 = -m^2 s(s + 1) = -16 \cdot \frac{3}{2}\cdot\frac{5}{2} = -16 \cdot \frac{15}{4} = -60.$$
Check the orthogonality identity $W_\mu P^\mu = 0$ in a boosted frame where $p^\mu = (5, 0, 0, 3)$ (confirming $p^2 = 25 - 9 = 16 = m^2$): for helicity $\lambda = +3/2$, the longitudinal spin four-vector is $W^\mu = \lambda(3, 0, 0, 5) = (9/2, 0, 0, 15/2)$, satisfying $W\cdot p = (9/2)(5) - (15/2)(3) = 45/2 - 45/2 = 0$.

## Counterexample

For a **massless** particle ($m = 0$, $p^\mu = (\omega, 0, 0, \omega)$ with $\omega > 0$), both Casimir invariants vanish identically: $C_1 = p^2 = 0$ and (for finite-spin discrete helicity representations where $W^\mu = \lambda P^\mu$) $C_2 = W^2 = \lambda^2 P^2 = 0$. Thus $C_1$ and $C_2$ alone do **not** distinguish a photon (helicity $\pm 1$) from a graviton (helicity $\pm 2$) or a Weyl neutrino (helicity $-1/2$)! Instead, on the null orbit $P^2 = 0$, the proportionality constant $\lambda$ in $W^\mu = \lambda P^\mu$ (helicity) is the Lorentz-invariant quantum number classifying massless particles.

### Common mistake

Students often try to treat $\mathbf{J}^2 = J_1^2 + J_2^2 + J_3^2$ as a Lorentz- or Poincare-invariant spin operator. Under Lorentz boosts, orbital and spin angular momenta mix because $[K_i, J_j] = i\varepsilon_{ijk}K_k \neq 0$ and $[M_{0i}, P_j] \neq 0$; only the covariant Pauli-Lubanski scalar $W_\mu W^\mu$ commutes with all boosts and translations.

## Related concepts

This lesson builds on Lorentz group structure and SL(2,C) cover and Lie algebras and Lie bracket. It provides the foundation for Induced representations and Wigner's particle classification.
