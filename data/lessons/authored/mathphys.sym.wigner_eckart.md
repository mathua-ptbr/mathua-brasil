# Spherical tensor operators and the Wigner-Eckart theorem

Calculating matrix elements $\langle j', m' | O | j, m \rangle$ of electromagnetic multipole operators (electric dipole, magnetic dipole, electric quadrupole) between atomic angular-momentum eigenstates would appear to require evaluating $(2j'+1)(2k+1)(2j+1)$ separate integrals. The Wigner-Eckart theorem reveals a profound simplification governed purely by $\mathrm{SU}(2)$ rotational symmetry: every matrix element of a rank-$k$ spherical tensor operator factorizes into a universal geometric Clebsch-Gordan coefficient — completely independent of radial wavefunctions and interaction physics — times a single reduced matrix element $\langle j' \| T^{(k)} \| j \rangle$ independent of all magnetic quantum numbers $m, q, m'$.

## Spherical tensor operators and Racah commutation rules

A collection of $2k+1$ operators $T^{(k)}_q$ ($q = -k, -k+1, \dots, k$, where $k \in \mathbb{Z}_{\ge 0}$) forms an **irreducible spherical tensor operator of rank $k$** if it transforms under $\mathrm{SU}(2)$ rotations $U(R)$ by the spin-$k$ Wigner $D$-matrix: $U(R) T^{(k)}_q U(R)^{-1} = \sum_{q'=-k}^k D^{(k)}_{q'q}(R)\,T^{(k)}_{q'}$. Infinitesimally, this is equivalent to Racah's commutation relations:
$$[J_3, T^{(k)}_q] = q\,T^{(k)}_q, \qquad [J_{\pm}, T^{(k)}_q] = \sqrt{k(k+1) - q(q \pm 1)}\,T^{(k)}_{q \pm 1}.$$
Scalars ($H, \mathbf{r}\cdot\mathbf{p}$) have rank $k = 0$ (1 component), vectors ($\mathbf{r}, \mathbf{J}$) have rank $k = 1$ (3 components: $T^{(1)}_{\pm 1} = \mp \frac{1}{\sqrt{2}}(V_x \pm i V_y)$, $T^{(1)}_0 = V_z$) and symmetric traceless quadrupole tensors have rank $k = 2$ (5 components).

## Factorization and Schur's lemma

For fixed initial spin $j$ and tensor rank $k$, the map $\Phi \colon D^{(k)} \otimes D^{(j)} \to \mathcal{H}$ sending $|k, q\rangle \otimes |\alpha, j, m\rangle \mapsto T^{(k)}_q |\alpha, j, m\rangle$ is an $\mathrm{SU}(2)$-equivariant intertwiner. Because the Clebsch-Gordan decomposition $D^{(k)} \otimes D^{(j)} \cong \bigoplus_{J = |j-k|}^{j+k} D^{(J)}$ is **multiplicity-free** (each spin $J$ appears at most once!), Schur's lemma forces the projection of $\Phi$ onto any target irreducible summand $|\alpha', j', m'\rangle$ to be a single scalar multiple of the canonical Clebsch-Gordan projection.

## Selection rules and matrix element ratios

Because $\langle j', m' | T^{(k)}_q | j, m \rangle = \langle j, m; k, q | j', m' \rangle \langle j' \| T^{(k)} \| j \rangle$ (normalization conventions sometimes divide by $\sqrt{2j'+1}$), the matrix element vanishes identically unless two **selection rules** hold:
1. Magnetic rule: $m' = m + q$;
2. Triangle inequality: $|j - k| \le j' \le j + k$ (with $j + k - j' \in \mathbb{Z}$).
Moreover, the ratio of any two allowed matrix elements within the same $(j', k, j)$ multiplet equals the ratio of their Clebsch-Gordan coefficients — yielding exact Lande $g$-factor and Zeeman line-intensity ratios without solving any radial differential equation.

## Definition

A **spherical tensor operator of rank $k$** ($k \in \mathbb{Z}_{\ge 0}$) is a set of $2k+1$ operators $\{T^{(k)}_q : q = -k, \dots, k\}$ on a Hilbert space carrying an $\mathrm{SU}(2)$ representation $U$ such that
$$[J_3, T^{(k)}_q] = q\,T^{(k)}_q, \qquad [J_{\pm}, T^{(k)}_q] = \sqrt{k(k+1) - q(q \pm 1)}\,T^{(k)}_{q \pm 1}$$
on a common invariant domain (in units $\hbar = 1$).

## Theorem

**Wigner-Eckart Theorem.** Let $\{T^{(k)}_q\}$ be a spherical tensor operator of rank $k$, and let $|\alpha, j, m\rangle$ and $|\alpha', j', m'\rangle$ be standard angular-momentum eigenstates (where $\alpha, \alpha'$ denote rotation-invariant quantum numbers). Then there exists a single complex scalar $\langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle$, independent of $m$, $q$ and $m'$, such that
$$\langle \alpha', j', m' | T^{(k)}_q | \alpha, j, m \rangle = \langle j, m;\, k, q \mid j', m' \rangle\,\langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle.$$

## Proof

Consider the auxiliary tensor product space $V = D^{(k)} \otimes D^{(j)}$ with standard product basis $|k, q\rangle \otimes |\alpha, j, m\rangle$, on which $\mathrm{SU}(2)$ acts via $J^{\mathrm{tot}}_a = J^{(k)}_a \otimes I + I \otimes J^{(j)}_a$. Define the linear map $\Psi \colon V \to \mathcal{H}$ by $\Psi(|k, q\rangle \otimes |\alpha, j, m\rangle) = T^{(k)}_q |\alpha, j, m\rangle$. Check $\mathrm{SU}(2)$-equivariance using Racah's commutator identity $J_a T^{(k)}_q = [J_a, T^{(k)}_q] + T^{(k)}_q J_a$:
$$J_a \Psi(|k, q\rangle \otimes |\alpha, j, m\rangle) = [J_a, T^{(k)}_q]|\alpha, j, m\rangle + T^{(k)}_q J_a |\alpha, j, m\rangle = \Psi\bigl((J^{(k)}_a \otimes I + I \otimes J^{(j)}_a)(|k, q\rangle \otimes |\alpha, j, m\rangle)\bigr).$$
Thus $\Psi$ intertwines the $\mathrm{SU}(2)$ actions. Now expand the domain in the coupled basis $|J, M\rangle_{\mathrm{c}} = \sum_{m, q} \langle j, m; k, q | J, M \rangle\, |k, q\rangle \otimes |\alpha, j, m\rangle$, where $J$ runs from $|j-k|$ to $j+k$ with multiplicity 1. For a fixed target multiplet $\mathcal{H}_{\alpha', j'} = \operatorname{span}\{|\alpha', j', m'\rangle\}$, let $P_{\alpha', j'}$ be the orthogonal projection onto $\mathcal{H}_{\alpha', j'}$ (which also intertwines $\mathrm{SU}(2)$). Then the composite $F = P_{\alpha', j'} \circ \Psi|_{D^{(J)}} \colon D^{(J)} \to \mathcal{H}_{\alpha', j'}$ is an intertwiner between irreducible $\mathrm{SU}(2)$ representations.

By Schur's lemma, $F = 0$ if $J \neq j'$; if $J = j'$ (which requires $|j-k| \le j' \le j+k$), $F$ is a scalar multiple $c\,I$ of the canonical basis identification $|j', m'\rangle_{\mathrm{c}} \mapsto |\alpha', j', m'\rangle$. Inverting the orthogonal Clebsch-Gordan change of basis gives $|k, q\rangle \otimes |\alpha, j, m\rangle = \sum_{J, M} \langle j, m; k, q | J, M \rangle |J, M\rangle_{\mathrm{c}}$. Applying $\langle \alpha', j', m' | \Psi(\cdot)$ retains only the $J = j', M = m'$ term, yielding $\langle \alpha', j', m' | T^{(k)}_q | \alpha, j, m \rangle = c\,\langle j, m; k, q | j', m' \rangle$ with $c = \langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle$ independent of $m, q, m'$.

## Worked example

Consider a rank-1 vector operator (the angular momentum $\mathbf{J}$ itself, with $T^{(1)}_0 = J_z$) acting inside a $j = 2$ multiplet ($j' = j = 2$). Using the standard Clebsch-Gordan coefficient $\langle j, m; 1, 0 | j, m \rangle = \frac{m}{\sqrt{j(j+1)}}$, the Wigner-Eckart theorem gives
$$m = \langle j, m | J_z | j, m \rangle = \frac{m}{\sqrt{j(j+1)}}\,\langle j \| J \| j \rangle \implies \langle j \| J \| j \rangle = \sqrt{j(j+1)}.$$
For $j = 2$, $\langle 2 \| J \| 2 \rangle = \sqrt{6}$. Now for any other vector operator $\mathbf{V}$ (such as magnetic moment $\boldsymbol{\mu}$), the **projection theorem** immediately gives $\langle j, m | V_z | j, m \rangle = \frac{\langle j \| V \| j \rangle}{\sqrt{j(j+1)}} m$: if $\langle 2, 2 | V_z | 2, 2 \rangle = 10$, then $\langle 2, 1 | V_z | 2, 1 \rangle = 5$ and $\langle 2, -2 | V_z | 2, -2 \rangle = -10$ with zero further integrals! For a rank-2 electric quadrupole transition from $j = 1$ to $j' = 4$, the triangle range is $[|1-2|, 1+2] = [1, 3]$, so $j' = 4$ is strictly forbidden ($\text{matrix element} = 0$).

## Counterexample

The single-scalar factorization fails for groups whose tensor product decompositions are **not multiplicity-free**, such as $\mathrm{SU}(3)$. In $\mathrm{SU}(3)$, the tensor product of two adjoint octets decomposes as $\mathbf{8} \otimes \mathbf{8} = \mathbf{1} \oplus \mathbf{8}_s \oplus \mathbf{8}_a \oplus \mathbf{10} \oplus \overline{\mathbf{10}} \oplus \mathbf{27}$, where the octet $\mathbf{8}$ appears with **multiplicity 2**! Consequently, matrix elements of an octet tensor operator between octet baryon states require *two* independent reduced matrix elements (the symmetric $D$ and antisymmetric $F$ couplings), not one. Likewise, dropping the irreducibility of $T^{(k)}$ (for example, mixing a rank-0 scalar and a rank-2 tensor into a raw Cartesian $3 \times 3$ tensor $A_{ij}$) breaks the selection rules.

### Common mistake

Students sometimes apply the Wigner-Eckart selection rule $j' = j$ to a rank-1 dipole transition between $j = 0$ and $j' = 0$. Because $|0 - 1| = 1 > 0$, the target $j' = 0$ lies strictly below the lower bound $|j - k| = 1$ and $0 \to 0$ is **forbidden** by the triangle inequality! Checking only $j' \le j + k$ while forgetting the lower bound $j' \ge |j - k|$ misses forbidden $0 \to 0$ dipole transitions.

## Related concepts

This lesson builds on SU(2) double cover of SO(3) and spinor representations and Addition of angular momentum and Clebsch-Gordan series. It governs spectroscopic selection rules across atomic, nuclear and particle physics.
