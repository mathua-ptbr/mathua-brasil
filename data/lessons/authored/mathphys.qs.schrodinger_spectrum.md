# Discrete and essential spectrum of Schrodinger operators

An atomic Hamiltonian $H = -\Delta + V(x)$ on $L^2(\mathbb{R}^d)$ displays two sharply different physical regimes: bound states trapped near the nucleus at negative quantized energies, and scattering states that escape to spatial infinity across a continuum of positive energies. Spectral theory formalizes this dichotomy by partitioning the spectrum $\sigma(H)$ into the **discrete spectrum** $\sigma_{\mathrm{disc}}(H)$ (isolated eigenvalues of finite multiplicity) and the **essential spectrum** $\sigma_{\mathrm{ess}}(H)$ (the stable complement invariant under relatively compact perturbations). Weyl's essential spectrum theorem explains why short-range and Coulomb potentials leave $\sigma_{\mathrm{ess}}(-\Delta + V) = [0, \infty)$ intact while creating negative bound states below zero.

## Partitioning the spectrum via Weyl sequences

For a self-adjoint operator $H$, a real number $\lambda$ lies in $\sigma(H)$ if and only if there exists a normalized **Weyl sequence** $\{\psi_n\} \subset \mathcal{D}(H)$ ($\|\psi_n\| = 1$) such that $\|(H - \lambda I)\psi_n\| \to 0$. The point $\lambda$ belongs to the **essential spectrum** $\sigma_{\mathrm{ess}}(H)$ if and only if there exists a *singular* Weyl sequence — one converging weakly to zero ($\psi_n \rightharpoonup 0$), which prevents the states from staying localized in any finite-dimensional eigenspace. The complement $\sigma_{\mathrm{disc}}(H) = \sigma(H) \setminus \sigma_{\mathrm{ess}}(H)$ consists precisely of isolated eigenvalues of finite geometric multiplicity.

## Weyl's theorem and relatively compact potentials

A symmetric operator $V$ is **$H_0$-compact** if $V(H_0 - zI)^{-1}$ is a compact operator for some (hence every) $z \in \rho(H_0)$. Weyl's theorem proves that adding any $H_0$-compact perturbation leaves the essential spectrum unchanged: $\sigma_{\mathrm{ess}}(H_0 + V) = \sigma_{\mathrm{ess}}(H_0)$. For $H_0 = -\Delta$ on $L^2(\mathbb{R}^d)$, Fourier transformation identifies $\sigma_{\mathrm{ess}}(-\Delta) = [0, \infty)$. Any decaying potential $V \in L^2(\mathbb{R}^3) + L^{\infty}_0(\mathbb{R}^3)$ (where $L^{\infty}_0$ vanishes at infinity), including the Coulomb potential $-Z/|x|$, is $(-\Delta)$-compact, guaranteeing $\sigma_{\mathrm{ess}}(-\Delta + V) = [0, \infty)$.

## Confining potentials and purely discrete spectrum

Conversely, when $V(x) \to +\infty$ as $|x| \to \infty$ (such as the harmonic oscillator $V(x) = \omega^2|x|^2$), the resolvent $(-\Delta + V + cI)^{-1}$ is compact by the Rellich-Kondrachov theorem. Consequently $\sigma_{\mathrm{ess}}(H) = \emptyset$: the entire spectrum consists of isolated finite-multiplicity eigenvalues $\lambda_1 \le \lambda_2 \le \dots \to +\infty$ and no particle can escape to infinity.

## Definition

Let $H$ be a self-adjoint operator on a Hilbert space $\mathcal{H}$ with spectral measure $E_H$.
1. The **discrete spectrum** $\sigma_{\mathrm{disc}}(H)$ is the set of $\lambda \in \sigma(H)$ that are isolated points of $\sigma(H)$ with finite-dimensional eigenspace $\dim \operatorname{Ran} E_H(\{\lambda\}) < \infty$.
2. The **essential spectrum** is $\sigma_{\mathrm{ess}}(H) = \sigma(H) \setminus \sigma_{\mathrm{disc}}(H)$, comprising all accumulation points of $\sigma(H)$, all continuous spectrum and all eigenvalues of infinite multiplicity.

## Theorem

**Weyl's Essential Spectrum Theorem.** Let $H_0$ and $H$ be self-adjoint operators on $\mathcal{H}$. If the resolvent difference $(H - zI)^{-1} - (H_0 - zI)^{-1}$ is compact for some $z \in \rho(H) \cap \rho(H_0)$ (in particular, if $H = H_0 + V$ where $V$ is $H_0$-compact), then
$$\sigma_{\mathrm{ess}}(H) = \sigma_{\mathrm{ess}}(H_0).$$

## Proof

We use Weyl's criterion: $\lambda \in \sigma_{\mathrm{ess}}(A)$ if and only if there exists a sequence $\psi_n \in \mathcal{D}(A)$ with $\|\psi_n\| = 1$, $\psi_n \rightharpoonup 0$ weakly and $\|(A - \lambda I)\psi_n\| \to 0$. Fix $z = i$ and let $R_0 = (H_0 - iI)^{-1}$, $R = (H - iI)^{-1}$, so $K = R - R_0$ is compact.

Take any $\lambda \in \sigma_{\mathrm{ess}}(H_0)$ and let $\{\psi_n\} \subset \mathcal{D}(H_0)$ be a singular Weyl sequence for $H_0$ at $\lambda$: $\|\psi_n\| = 1$, $\psi_n \rightharpoonup 0$ and $\|(H_0 - \lambda I)\psi_n\| \to 0$. Apply $R_0$ to $(H_0 - \lambda I)\psi_n = (H_0 - iI)\psi_n + (i - \lambda)\psi_n$:
$$\bigl(R_0 - (\lambda - i)^{-1}I\bigr)\psi_n = -(\lambda - i)^{-1} R_0 (H_0 - \lambda I)\psi_n \to 0 \quad \text{in norm}.$$
Now set $\phi_n = (\lambda - i) R \psi_n \in \mathcal{D}(H)$. Since $K = R - R_0$ is compact and $\psi_n \rightharpoonup 0$, we have $\|K\psi_n\| \to 0$. Therefore
$$\phi_n - \psi_n = (\lambda - i)(R - R_0)\psi_n + (\lambda - i)\bigl(R_0 - (\lambda - i)^{-1}I\bigr)\psi_n \to 0 \quad \text{in norm}.$$
Consequently $\|\phi_n\| \to 1$ and $\phi_n \rightharpoonup 0$. Furthermore,
$$(H - \lambda I)\phi_n = (\lambda - i)(H - iI + (i - \lambda)I)R\psi_n = (\lambda - i)\bigl(\psi_n - (\lambda - i)R\psi_n\bigr) = (\lambda - i)(\psi_n - \phi_n) \to 0.$$
Normalizing $\tilde{\phi}_n = \phi_n/\|\phi_n\|$ produces a singular Weyl sequence for $H$ at $\lambda$, proving $\sigma_{\mathrm{ess}}(H_0) \subset \sigma_{\mathrm{ess}}(H)$. Reversing the roles of $H_0$ and $H$ yields $\sigma_{\mathrm{ess}}(H) = \sigma_{\mathrm{ess}}(H_0)$.

## Worked example

Consider the hydrogen-like Schrodinger operator $H = -\frac{1}{2}\Delta - \frac{Z}{|x|}$ on $L^2(\mathbb{R}^3)$ (atomic units $\hbar = m = e = 1$) with $Z = 3$. Since $-3/|x| \in L^2(\mathbb{R}^3) + L^{\infty}_0(\mathbb{R}^3)$ is $(-\frac{1}{2}\Delta)$-compact, Weyl's theorem gives $\sigma_{\mathrm{ess}}(H) = [0, \infty)$. Below the threshold 0, the discrete spectrum consists of the Bohr eigenvalues
$$E_n = -\frac{Z^2}{2n^2} = -\frac{9}{2n^2}, \qquad n = 1, 2, 3, \dots,$$
with multiplicity $n^2$ (ignoring spin). For $n = 1$, $E_1 = -4.5$ (multiplicity 1); for $n = 2$, $E_2 = -1.125$ (multiplicity 4); for $n = 3$, $E_3 = -0.5$ (multiplicity 9). Notice that $E_n \to 0$, so $0 \in \sigma_{\mathrm{ess}}(H)$ is an accumulation point of $\sigma_{\mathrm{disc}}(H)$.

## Counterexample

If the potential does not decay at infinity, $V$ is no longer $(-\Delta)$-compact and $\sigma_{\mathrm{ess}}(H)$ shifts or disappears. First, adding a nonzero constant $V(x) \equiv V_0 = 5$ shifts the essential spectrum to $[5, \infty) \neq [0, \infty)$ because $V_0(-\Delta + I)^{-1}$ is not compact on $\mathbb{R}^d$. Second, for a harmonic oscillator $H = -\frac{d^2}{dx^2} + x^2$ on $L^2(\mathbb{R})$, $V(x) = x^2 \to +\infty$ produces $\sigma_{\mathrm{ess}}(H) = \emptyset$ and discrete spectrum $\{2k + 1 : k \ge 0\}$, completely erasing the continuum $[0, \infty)$ of $-\frac{d^2}{dx^2}$.

### Common mistake

Learners often conflate $\sigma_{\mathrm{ess}}(H)$ with the continuous spectrum $\sigma_{\mathrm{cont}}(H)$ and assume an eigenvalue can never belong to the essential spectrum. An eigenvalue of infinite multiplicity (such as a Landau level $\hbar\omega_c(n + 1/2)$ in a uniform magnetic field) or an eigenvalue embedded inside a continuum (such as a Wigner-von Neumann bound state) belongs to $\sigma_{\mathrm{ess}}(H)$, not $\sigma_{\mathrm{disc}}(H)$.

## Related concepts

This lesson builds on Relative boundedness and the Kato-Rellich theorem and Essential spectrum. It provides the foundation for Courant-Fischer min-max principle for eigenvalues.
