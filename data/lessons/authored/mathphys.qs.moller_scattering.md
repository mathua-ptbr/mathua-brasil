# Scattering theory, Moller wave operators and S-matrix

In collision experiments, particles move essentially freely in the distant past ($t \to -\infty$), interact briefly inside the range of a potential $V$ and emerge as free particles in the distant future ($t \to +\infty$). Mathematical scattering theory makes this asymptotic picture exact by comparing the interacting unitary group $e^{-itH}$ with the free group $e^{-itH_0}$ through the Moller wave operators $\Omega_{\pm}$. Their product $S = \Omega_+^{*}\Omega_-$ defines the scattering operator ($S$-matrix), whose unitarity encodes probability conservation and whose eigenvalues yield measurable phase shifts and cross sections.

## Moller wave operators and intertwining

Let $H_0 = -\Delta$ and $H = H_0 + V$ be self-adjoint on $\mathcal{H} = L^2(\mathbb{R}^d)$. A state $\psi \in \mathcal{H}$ is asymptotically free as $t \to \pm\infty$ if there exists $\phi_\pm \in \mathcal{H}$ with $\|e^{-itH}\psi - e^{-itH_0}\phi_\pm\| \to 0$. Unitarity of $e^{itH}$ rewrites this as $\psi = \lim_{t \to \pm\infty} e^{itH}e^{-itH_0}\phi_\pm$. Thus the **Moller wave operators** are defined by the strong limits
$$\Omega_{\pm}(H, H_0) = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH} e^{-itH_0} P_{\mathrm{ac}}(H_0)$$
(physics convention: $\Omega_+$ maps incoming asymptotic states at $t \to -\infty$ to interacting states at $t = 0$, while $\Omega_-$ maps outgoing states at $t \to +\infty$; some math texts reverse the subscript sign). Whenever these limits exist, $\Omega_{\pm}$ are partial isometries satisfying the intertwining relation $e^{-isH}\Omega_{\pm} = \Omega_{\pm}e^{-isH_0}$, so $H$ restricted to $\operatorname{Ran}(\Omega_{\pm})$ is unitarily equivalent to $H_0$ on $\mathcal{H}_{\mathrm{ac}}(H_0)$.

## Cook's method and short-range existence

How fast must $V(x)$ decay at infinity for $\Omega_{\pm}$ to exist? By Cook's criterion, differentiating $W(t)\phi = e^{itH}e^{-itH_0}\phi$ gives $\frac{d}{dt}W(t)\phi = ie^{itH}Ve^{-itH_0}\phi$, so $\int_{\pm T}^{\pm\infty} \|Ve^{-itH_0}\phi\|\,dt < \infty$ on a dense set implies convergence in norm. Because free wavepackets disperse as $\|e^{-itH_0}\phi\|_\infty = O(|t|^{-d/2})$ and travel ballistically at distance $|x| \sim |t|$, short-range potentials decaying as $|V(x)| \le C(1 + |x|)^{-1-\varepsilon}$ ($\varepsilon > 0$) satisfy Cook's condition. Long-range Coulomb potentials $V(x) \sim r^{-1}$ violate it and require modified Dollard wave operators with a logarithmic phase correction.

## Asymptotic completeness, S-matrix unitarity and phase shifts

The wave operators are **asymptotically complete** when $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-) = \mathcal{H}_{\mathrm{ac}}(H)$ and $\sigma_{\mathrm{sc}}(H) = \emptyset$: every non-bound state scatters both forward and backward in time. Under asymptotic completeness, the **scattering operator** $S = \Omega_{-}^{*}\Omega_{+}$ (mapping incoming to outgoing states) is **unitary** on $\mathcal{H}_{\mathrm{ac}}(H_0)$ and commutes with $H_0$. In a central potential, $S$ diagonalizes in angular-momentum partial waves $\ell$ as $S_\ell(k) = e^{2i\delta_\ell(k)}$, where $\delta_\ell(k) \in \mathbb{R}$ is the phase shift; the optical theorem relates total cross section to $\operatorname{Im} f(0)$.

## Definition

Let $H_0$ and $H$ be self-adjoint operators on $\mathcal{H}$ with absolutely continuous projection $P_{\mathrm{ac}}(H_0)$. The **Moller wave operators** (when the strong limits exist) are
$$\Omega_{\pm} = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH}e^{-itH_0}P_{\mathrm{ac}}(H_0).$$
They are **asymptotically complete** if $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-) = \mathcal{H}_{\mathrm{ac}}(H) = \mathcal{H}_{\mathrm{pp}}(H)^{\perp}$. The **scattering operator** ($S$-matrix) is $S = \Omega_{-}^{*}\Omega_{+}$.

## Theorem

**Isometry, Intertwining and Unitarity of $S$.** Suppose $\Omega_{+}$ and $\Omega_{-}$ exist on $\mathcal{H}_{\mathrm{ac}}(H_0) = \mathcal{H}$. Then:
1. $\Omega_{\pm}$ are isometries ($\Omega_{\pm}^{*}\Omega_{\pm} = I$) with $\operatorname{Ran}(\Omega_{\pm}) \subset \mathcal{H}_{\mathrm{pp}}(H)^{\perp}$;
2. $e^{-isH}\Omega_{\pm} = \Omega_{\pm}e^{-isH_0}$ for all $s \in \mathbb{R}$;
3. The $S$-matrix $S = \Omega_{-}^{*}\Omega_{+}$ is unitary on $\mathcal{H}$ if and only if $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-)$.

## Proof

For (1), unitarity of $e^{itH}e^{-itH_0}$ gives $\|e^{itH}e^{-itH_0}\phi\| = \|\phi\|$ for every $t$; taking $t \to \mp\infty$ preserves the norm, so $\|\Omega_{\pm}\phi\| = \|\phi\|$ and $\Omega_{\pm}^{*}\Omega_{\pm} = I$. If $H\chi = E\chi$ is a bound state, then $\langle \chi, \Omega_{\pm}\phi \rangle = \lim_{t \to \mp\infty} e^{-iEt}\langle \chi, e^{-itH_0}\phi \rangle = 0$ by the Riemann-Lebesgue lemma (since $\phi \in \mathcal{H}_{\mathrm{ac}}(H_0)$), so $\operatorname{Ran}(\Omega_{\pm}) \perp \mathcal{H}_{\mathrm{pp}}(H)$.

For (2), for any $s \in \mathbb{R}$ and $\phi \in \mathcal{H}$,
$$e^{-isH}\Omega_{\pm}\phi = \lim_{t \to \mp\infty} e^{i(t-s)H}e^{-i(t-s)H_0}e^{-isH_0}\phi = \Omega_{\pm}e^{-isH_0}\phi.$$

For (3), note that $P_{\pm} = \Omega_{\pm}\Omega_{\pm}^{*}$ are the orthogonal projections onto $\operatorname{Ran}(\Omega_{\pm})$. Then
$$S^{*}S = \Omega_{+}^{*}\Omega_{-}\Omega_{-}^{*}\Omega_{+} = \Omega_{+}^{*}P_{-}\Omega_{+}, \qquad SS^{*} = \Omega_{-}^{*}\Omega_{+}\Omega_{+}^{*}\Omega_{-} = \Omega_{-}^{*}P_{+}\Omega_{-}.$$
If $\operatorname{Ran}(\Omega_+) = \operatorname{Ran}(\Omega_-)$, then $P_{-} = P_{+}$ acts as the identity on $\operatorname{Ran}(\Omega_+)$, giving $S^{*}S = \Omega_{+}^{*}\Omega_{+} = I$ and $SS^{*} = \Omega_{-}^{*}\Omega_{-} = I$, so $S$ is unitary. Conversely, if $S^{*}S = I$, then $\|\Omega_{-}^{*}\Omega_{+}\phi\| = \|\Omega_{+}\phi\|$ for all $\phi$, meaning $P_{-}\Omega_{+}\phi = \Omega_{+}\phi$, so $\operatorname{Ran}(\Omega_+) \subset \operatorname{Ran}(\Omega_-)$; $SS^{*} = I$ gives the reverse inclusion.

## Worked example

Consider one-dimensional scattering off a symmetric barrier with $2 \times 2$ energy-shell $S$-matrix
$$S(k) = \begin{pmatrix} r & t \\ t & r \end{pmatrix}, \qquad t = \frac{3}{5}e^{i\phi}, \quad r = \frac{4i}{5}e^{i\phi}.$$
Verify unitarity directly:
$$|t|^2 + |r|^2 = \frac{9}{25} + \frac{16}{25} = 1, \qquad r^{*}\,t + t^{*}\,r = \left(-\frac{4i}{5}\right)\left(\frac{3}{5}\right) + \left(\frac{3}{5}\right)\left(\frac{4i}{5}\right) = 0.$$
Thus $S^{*}S = I_2$: the transmission probability $T = |t|^2 = 0.36$ and reflection probability $R = |r|^2 = 0.64$ sum to 1. In 3D $s$-wave scattering ($\ell = 0$) at wavenumber $k = 2$ with phase shift $\delta_0 = \pi/6$, the partial-wave cross section is $\sigma_0 = \frac{4\pi}{k^2}\sin^2\delta_0 = \frac{4\pi}{4}\cdot\frac{1}{4} = \frac{\pi}{4}$.

## Counterexample

For the long-range Coulomb potential $V(x) = -Z/|x|$ in $\mathbb{R}^3$, ordinary Moller wave operators $\Omega_{\pm} = \operatorname*{s-lim}_{t \to \mp\infty} e^{itH}e^{-itH_0}$ **do not exist** on any nonzero vector $\phi \in L^2(\mathbb{R}^3)$ (Dollard, 1964). Along a classical trajectory $x(t) \approx 2pt$, the integrated potential phase $\int^t V(2ps)\,ds \sim \frac{-Z}{2|p|}\ln|t|$ diverges logarithmically as $|t| \to \infty$, so $e^{itH}e^{-itH_0}\phi$ oscillates without a strong limit. One must replace $e^{-itH_0}$ by the Dollard modified evolution $e^{-itH_0 - i\operatorname{sgn}(t)\frac{Z}{2|P|}\ln(2|t|P^2)}$ to restore convergence.

### Common mistake

Students sometimes confuse **existence** of $\Omega_{\pm}$ with **asymptotic completeness** and claim that if $\Omega_{\pm}$ exist then $S = \Omega_{-}^{*}\Omega_{+}$ is automatically unitary. Existence only guarantees $\Omega_{\pm}$ are isometries, so $\|S\phi\| \le \|\phi\|$; if $\operatorname{Ran}(\Omega_+) \neq \operatorname{Ran}(\Omega_-)$ (for instance, in a multi-channel system with capture channels omitted), $S$ is merely a contraction and fails unitarity.

## Related concepts

This lesson builds on Stone's theorem and strongly continuous unitary groups and One-dimensional scattering and transfer matrices. It connects spectral theory directly to collision observables in quantum mechanics and quantum field theory.
