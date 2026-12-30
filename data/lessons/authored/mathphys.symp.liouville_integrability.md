# Liouville-Arnold integrability and invariant tori

Most Hamiltonian systems with two or more degrees of freedom exhibit chaotic trajectories that wander across an energy surface. Liouville-Arnold integrability characterizes the opposite regime of completely regular motion: when a $2n$-dimensional symplectic system admits $n$ functionally independent conserved quantities in pairwise involution, its compact connected regular level sets are necessarily $n$-dimensional tori $T^n$ on which the dynamics reduces to quasi-periodic linear winding. This theorem explains why the Kepler problem, rigid-body tops and Toda lattices can be solved by quadratures.

## Integrals in involution and functional independence

A smooth function $F \in C^{\infty}(M)$ is a **first integral** of $H$ when $\{F, H\} = 0$. A collection $F = (F_1, \dots, F_n)$ with $F_1 = H$ is **in involution** if $\{F_i, F_j\} = 0$ for all $1 \le i, j \le n$ and **functionally independent** on a dense open set if the differentials $dF_1, \dots, dF_n$ are linearly independent there. At any regular point of $F$, the level set $M_c = F^{-1}(c)$ is an $n$-dimensional smooth submanifold whose tangent space $\bigcap_{i=1}^n \ker dF_i$ contains all $n$ Hamiltonian vector fields $X_{F_1}, \dots, X_{F_n}$. Because $\omega(X_{F_i}, X_{F_j}) = \{F_i, F_j\} = 0$, the level set $M_c$ is a Lagrangian submanifold.

## Commuting Hamiltonian flows and the R^n action

Because $[X_{F_i}, X_{F_j}] = -X_{\{F_i, F_j\}} = 0$, the $n$ vector fields $X_{F_1}, \dots, X_{F_n}$ pairwise commute and form a global frame for $TM_c$. When a connected component $M_c^0$ of $M_c$ is compact, every vector field tangent to $M_c^0$ is complete, so their flows $\phi_{t_1}^1, \dots, \phi_{t_n}^n$ compose into a smooth transitive action $\Phi \colon \mathbb{R}^n \times M_c^0 \to M_c^0$ defined by $\Phi(t_1, \dots, t_n, x) = (\phi_{t_1}^1 \circ \dots \circ \phi_{t_n}^n)(x)$.

## Period lattice and diffeomorphism to T^n

Fix a basepoint $x_0 \in M_c^0$. Because $X_{F_1}, \dots, X_{F_n}$ are linearly independent everywhere on $M_c^0$, the orbit map $t \mapsto \Phi(t, x_0)$ is a local diffeomorphism from $\mathbb{R}^n$ onto $M_c^0$, so its stabilizer $\Gamma = \{t \in \mathbb{R}^n : \Phi(t, x_0) = x_0\}$ is a discrete subgroup of $\mathbb{R}^n$. Every discrete subgroup of $\mathbb{R}^n$ is isomorphic to $\mathbb{Z}^k$ for some $0 \le k \le n$, yielding $M_c^0 \cong \mathbb{R}^n/\Gamma \cong T^k \times \mathbb{R}^{n-k}$. Compactness of $M_c^0$ forces $k = n$, proving $M_c^0 \cong T^n$ with linear flow $\dot{\varphi} = \omega(c)$ in the induced angle coordinates.

## Definition

A Hamiltonian system $(M^{2n}, \omega, H)$ is **completely integrable** (in the sense of Liouville) if there exist $n$ smooth functions $F_1, \dots, F_n \in C^{\infty}(M)$ such that:
1. $\{F_i, F_j\} = 0$ for all $1 \le i, j \le n$ (pairwise involution),
2. $H = \tilde{H}(F_1, \dots, F_n)$ (typically $F_1 = H$), and
3. $dF_1 \wedge \dots \wedge dF_n \neq 0$ on a dense open subset of $M$.

## Theorem

**Liouville-Arnold Theorem.** Let $(M^{2n}, \omega, H)$ be completely integrable with integrals $F = (F_1, \dots, F_n)$ and let $c \in \mathbb{R}^n$ be a regular value of $F$. If a connected component $M_c^0$ of $F^{-1}(c)$ is compact, then:
1. $M_c^0$ is a Lagrangian submanifold diffeomorphic to the $n$-torus $T^n = (\mathbb{R}/2\pi\mathbb{Z})^n$;
2. There exist angle coordinates $(\varphi_1, \dots, \varphi_n)$ on $M_c^0$ in which the flow of $H$ is conditionally periodic, $\varphi_i(t) = \varphi_i(0) + \omega_i(c)\,t \pmod{2\pi}$.

## Proof

Since $c$ is a regular value of $F \colon M \to \mathbb{R}^n$, the implicit function theorem implies $M_c^0$ is a smooth embedded submanifold of dimension $2n - n = n$. For any $1 \le i, j \le n$, $dF_i(X_{F_j}) = \{F_i, F_j\} = 0$, so each $X_{F_j}$ is tangent to $M_c^0$. Because $dF_1, \dots, dF_n$ are linearly independent at every $x \in M_c^0$ and $\omega$ is nondegenerate, $X_{F_1}(x), \dots, X_{F_n}(x)$ form a basis of $T_x M_c^0$. Moreover $\omega(X_{F_i}, X_{F_j}) = \{F_i, F_j\} = 0$, proving $M_c^0$ is Lagrangian.

Next, $[X_{F_i}, X_{F_j}] = -X_{\{F_i, F_j\}} = 0$, so the vector fields pairwise commute. Compactness of $M_c^0$ ensures each $X_{F_j}$ is complete on $M_c^0$, giving a smooth $\mathbb{R}^n$-action $\Phi(t, x) = (\phi_{t_1}^1 \circ \dots \circ \phi_{t_n}^n)(x)$. Since $X_{F_1}, \dots, X_{F_n}$ span $T_x M_c^0$, every orbit is open in $M_c^0$; by connectedness, there is a single orbit, so the action is transitive. Fix $x_0 \in M_c^0$ and let $\Gamma = \{t \in \mathbb{R}^n : \Phi(t, x_0) = x_0\}$. Because $d(\Phi(\cdot, x_0))_0$ is an isomorphism, $\Gamma$ is discrete in $\mathbb{R}^n$, so $\Gamma = \mathbb{Z} e_1 \oplus \dots \oplus \mathbb{Z} e_k$ for linearly independent vectors $e_1, \dots, e_k \in \mathbb{R}^n$. Thus $M_c^0 \cong \mathbb{R}^n/\Gamma \cong T^k \times \mathbb{R}^{n-k}$. Compactness of $M_c^0$ requires $k = n$, so choosing linear coordinates $\varphi \in (\mathbb{R}/2\pi\mathbb{Z})^n$ matching the lattice basis $e_1, \dots, e_n$ renders each $X_{F_j}$ constant, hence $\dot{\varphi} = \omega(c)$.

## Worked example

Consider two uncoupled harmonic oscillators in $\mathbb{R}^4$ with $\omega = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ and Hamiltonian $H = F_1 + F_2$ where $F_1 = \frac{1}{2}(p_1^2 + \omega_1^2 (q^1)^2)$ and $F_2 = \frac{1}{2}(p_2^2 + \omega_2^2 (q^2)^2)$ with $\omega_1 = 3$ and $\omega_2 = 5$. Since $F_1$ depends only on $(q^1, p_1)$ and $F_2$ only on $(q^2, p_2)$, $\{F_1, F_2\} = 0$. For regular values $c_1 = 18$ and $c_2 = 50$, the level set $F^{-1}(18, 50)$ is the product of two ellipses:
$$\frac{p_1^2}{36} + \frac{(q^1)^2}{4} = 1, \qquad \frac{p_2^2}{100} + \frac{(q^2)^2}{4} = 1,$$
which is a compact two-torus $T^2 \subset \mathbb{R}^4$. Its frequencies are $(\omega_1, \omega_2) = (3, 5)$, so the trajectory closes after period $T = 2\pi$ (winding 3 times around the first circle and 5 times around the second). If $\omega_2 = \sqrt{2}$, the frequency ratio is irrational and every orbit is dense on $T^2$.

## Counterexample

Both compactness of $M_c^0$ and involution $\{F_i, F_j\} = 0$ are essential. First, for a free particle on $\mathbb{R}^2$ ($2n = 4$) with $F_1 = p_1$ and $F_2 = p_2$, $\{F_1, F_2\} = 0$ and $dF_1 \wedge dF_2 \neq 0$, yet the level set $p_1 = c_1, p_2 = c_2$ is the noncompact plane $\mathbb{R}^2$, not a torus $T^2$. Second, for a spherical rotor in $\mathbb{R}^6$ ($n = 3$), the three angular momentum components $(L_x, L_y, L_z)$ are conserved and functionally independent on generic orbits, yet $\{L_x, L_y\} = L_z \neq 0$; they fail involution and must be replaced by $(H, L^2, L_z)$ to construct invariant three-tori.

### Common mistake

A frequent mistake is to count non-commuting conserved quantities toward Liouville integrability, such as claiming that $(L_x, L_y, L_z)$ already supply three integrals in involution for a central-force problem in $\mathbb{R}^3$. Because $\{L_x, L_y\} = L_z \neq 0$, their Hamiltonian vector fields do not commute and generate an $\mathrm{SO}(3)$ action rather than an abelian $\mathbb{R}^3$ action.

## Related concepts

This lesson builds on Poisson brackets and Poisson manifolds and Frobenius theorem and distributions. It provides the foundation for Action-angle coordinates and adiabatic invariants.
