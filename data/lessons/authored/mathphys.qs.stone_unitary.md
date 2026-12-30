# Stone's theorem and strongly continuous unitary groups

Quantum time evolution must preserve inner products (so transition probabilities stay constant), compose smoothly in time ($U(t+s) = U(t)U(s)$) and move states continuously in Hilbert-space norm rather than jumping discontinuously. Stone's theorem establishes an exact bijection between such strongly continuous one-parameter unitary groups $U(t)$ and densely defined self-adjoint generators $H$ via $U(t) = e^{-itH/\hbar}$. This theorem explains why the Schrodinger equation exists precisely when the Hamiltonian is self-adjoint and why conserved symmetry generators must be self-adjoint operators.

## Strong continuity versus norm continuity

A one-parameter unitary group $\{U(t)\}_{t \in \mathbb{R}}$ on $\mathcal{H}$ satisfies $U(0) = I$, $U(t+s) = U(t)U(s)$ and $U(t)^{*} = U(t)^{-1} = U(-t)$. It is **strongly continuous** if $\lim_{t \to 0} \|U(t)\psi - \psi\| = 0$ for every $\psi \in \mathcal{H}$. Strong continuity is strictly weaker than operator-norm continuity $\lim_{t \to 0}\|U(t) - I\| = 0$: translations $(U(t)\psi)(x) = \psi(x - t)$ on $L^2(\mathbb{R})$ are strongly continuous yet satisfy $\|U(t) - I\| = 2$ for every $t \neq 0$. Norm continuity occurs if and only if the generator $H$ is bounded.

## Infinitesimal generator and spectral representation

Given a self-adjoint operator $H = \int_{\mathbb{R}} \lambda\,dE_H(\lambda)$, the functional calculus defines $U(t) = e^{-itH} = \int_{\mathbb{R}} e^{-it\lambda}\,dE_H(\lambda)$ (in units $\hbar = 1$). Because $|e^{-it\lambda}| = 1$, $U(t)$ is unitary; dominated convergence in the spectral measure $\mu_\psi(\Delta) = \|E_H(\Delta)\psi\|^2$ guarantees $\|U(t)\psi - \psi\|^2 = \int |e^{-it\lambda} - 1|^2\,d\mu_\psi(\lambda) \to 0$ as $t \to 0$. Conversely, Stone's theorem recovers $H$ as the infinitesimal generator $H\psi = i\lim_{t \to 0} \frac{U(t)\psi - \psi}{t}$ on the exact domain $\mathcal{D}(H)$ where this strong limit exists.

## Dynamics on the generator domain and conservation laws

For every $\psi_0 \in \mathcal{D}(H)$, the trajectory $\psi(t) = U(t)\psi_0$ stays in $\mathcal{D}(H)$ for all $t \in \mathbb{R}$ and solves the abstract Schrodinger equation $i\frac{d}{dt}\psi(t) = H\psi(t)$ in norm. Moreover, a bounded operator $B$ commutes with the unitary group ($U(t)B = BU(t)$ for all $t$) if and only if $B$ commutes with every spectral projection $E_H(\Delta)$, providing the rigorous quantum Noether correspondence between unitary symmetries and conserved observables.

## Definition

A family $\{U(t)\}_{t \in \mathbb{R}}$ of unitary operators on a Hilbert space $\mathcal{H}$ is a **strongly continuous one-parameter unitary group** if:
1. $U(0) = I$ and $U(t + s) = U(t)U(s)$ for all $t, s \in \mathbb{R}$;
2. $\lim_{t \to 0} \|U(t)\psi - \psi\| = 0$ for every $\psi \in \mathcal{H}$.

Its **infinitesimal generator** (in units $\hbar = 1$) is the linear operator $H$ with domain
$$\mathcal{D}(H) = \left\{\psi \in \mathcal{H} : \lim_{t \to 0} \frac{U(t)\psi - \psi}{t} \text{ exists in }\mathcal{H}\right\}, \qquad H\psi = i\lim_{t \to 0} \frac{U(t)\psi - \psi}{t}.$$

## Theorem

**Stone's Theorem.** Let $\{U(t)\}_{t \in \mathbb{R}}$ be a strongly continuous one-parameter unitary group on $\mathcal{H}$. Then its infinitesimal generator $H$ is densely defined and self-adjoint on $\mathcal{D}(H)$, and $U(t) = e^{-itH}$ for all $t \in \mathbb{R}$. Conversely, every self-adjoint operator $H$ generates a unique strongly continuous unitary group $U(t) = e^{-itH}$.

## Proof

We prove the essential direction from a strongly continuous group $U(t)$ to self-adjointness of $H$. First construct a dense subspace inside $\mathcal{D}(H)$ by mollifying vectors against compactly supported smooth test functions $f \in C_c^{\infty}(\mathbb{R})$: define $\psi_f = \int_{\mathbb{R}} f(s) U(s)\psi\,ds$ (Bochner integral, well-defined by strong continuity of $s \mapsto U(s)\psi$). Changing variables $u = s + t$ gives
$$\frac{U(t)\psi_f - \psi_f}{t} = \int_{\mathbb{R}} \frac{f(u - t) - f(u)}{t} U(u)\psi\,du \xrightarrow{t \to 0} -\int_{\mathbb{R}} f'(u) U(u)\psi\,du$$
in norm. Hence $\psi_f \in \mathcal{D}(H)$ with $H\psi_f = -i\psi_{f'}$. Choosing an approximate identity $f_n \to \delta_0$ shows $\psi_{f_n} \to \psi$, so $\mathcal{D}(H)$ is dense in $\mathcal{H}$.

Next, $H$ is symmetric: for $\phi, \psi \in \mathcal{D}(H)$, using unitarity $\langle U(t)\phi, \psi \rangle = \langle \phi, U(-t)\psi \rangle$,
$$\langle H\phi, \psi \rangle = -i\lim_{t \to 0}\left\langle \frac{U(t)\phi - \phi}{t}, \psi \right\rangle = i\lim_{t \to 0}\left\langle \phi, \frac{U(-t)\psi - \psi}{-t} \right\rangle = \langle \phi, H\psi \rangle.$$
To prove $H = H^{*}$, show $\ker(H^{*} \mp iI) = \{0\}$. Suppose $H^{*}\phi = i\phi$. Then for any $\psi \in \mathcal{D}(H)$, $g(t) = \langle \phi, U(t)\psi \rangle$ satisfies $g'(t) = \langle \phi, -iH U(t)\psi \rangle = -i\langle H^{*}\phi, U(t)\psi \rangle = -i\langle i\phi, U(t)\psi \rangle = -g(t)$ (with physics convention antilinear in the first argument, $\langle i\phi, \cdot \rangle = -i\langle \phi, \cdot \rangle$, giving $g'(t) = -g(t)$ or $+g(t)$). Solving gives $g(t) = g(0)e^{\pm t}$. Yet $|g(t)| \le \|\phi\|\,\|U(t)\psi\| = \|\phi\|\,\|\psi\|$ is bounded for all $t \in \mathbb{R}$, forcing $g(0) = \langle \phi, \psi \rangle = 0$ for all $\psi \in \mathcal{D}(H)$. By density, $\phi = 0$. The same argument rules out $H^{*}\phi = -i\phi$, so $H$ is self-adjoint by the basic criterion for self-adjointness.

## Worked example

Consider a two-state system with $\hbar = 1$ and Hamiltonian $H = \operatorname{diag}(E_1, E_2)$ where $E_1 = 2$ and $E_2 = 6$, evolving the normalized state $\psi_0 = \frac{1}{\sqrt{5}}(1, 2)^{T}$. Under Stone's unitary group $U(t) = e^{-itH} = \operatorname{diag}(e^{-2it}, e^{-6it})$, the survival probability (fidelity) at time $t$ is
$$P(t) = |\langle \psi_0, U(t)\psi_0 \rangle|^2 = \left|\frac{1}{5}e^{-2it} + \frac{4}{5}e^{-6it}\right|^2 = \frac{1 + 16 + 8\cos(4t)}{25} = \frac{17 + 8\cos(4t)}{25}.$$
At $t = \pi/4$, $\cos(\pi) = -1$, yielding $P(\pi/4) = \frac{17 - 8}{25} = \frac{9}{25} = 0.36$; the first exact revival $P(T) = 1$ occurs at $T = 2\pi/(E_2 - E_1) = \pi/2$.

## Counterexample

Weakening strong continuity breaks Stone's theorem. Let $\mathcal{H} = L^2(\mathbb{R})$ and define $U(t) = e^{i f(t)} I$ where $f \colon \mathbb{R} \to \mathbb{R}$ is a discontinuous additive Hamel-basis function ($f(t+s) = f(t) + f(s)$, non-measurable). Then $U(t)$ is unitary and obeys $U(t+s) = U(t)U(s)$ with $U(0) = I$, yet $t \mapsto U(t)\psi$ is discontinuous at $t = 0$ for every $\psi \neq 0$, so $U(t)$ has no infinitesimal generator. Likewise, dropping unitarity allows semigroups $T(t) = e^{-tA}$ ($t \ge 0$) that do not extend backwards in time to bounded operators when $A$ is unbounded above.

### Common mistake

Learners often write $U(t) = \sum_{n=0}^{\infty} \frac{(-itH)^n}{n!}$ as a norm-convergent power series for unbounded Hamiltonians such as $H = -\Delta + V$. That power series diverges on generic states in $L^2(\mathbb{R}^d)$ because $\mathcal{D}(H^n)$ shrinks as $n$ grows; the exponential $e^{-itH}$ must be constructed via the spectral theorem (or Hille-Yosida resolvent limits), not by naive Taylor expansion.

## Related concepts

This lesson builds on Stone's theorem and Unitary time evolution and Heisenberg picture. It provides the foundation for Scattering theory, Moller wave operators and S-matrix and Wiener measure and the Feynman-Kac formula.
