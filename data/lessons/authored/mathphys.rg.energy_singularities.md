# Raychaudhuri equation, energy conditions and singularities

For decades after Schwarzschild's discovery, physicists wondered whether the central singularity at $r = 0$ was merely an artifact of perfect spherical symmetry that would vanish in any realistic asymmetric collapse. In 1965 Roger Penrose and later Stephen Hawking shattered that hope with the **singularity theorems**: using only the **Raychaudhuri equation** (which tracks how bundles of geodesics focus under curvature), a reasonable positivity requirement on matter (**energy conditions**) and a trapping condition (such as a trapped surface or expanding universe), they proved that **geodesic incompleteness** is an inevitable, generic feature of general relativity regardless of symmetry!

## Geodesic congruences and the Raychaudhuri equation

Consider a smooth congruence of affinely parameterized timelike geodesics with unit tangent $u^\mu$ ($u_\mu u^\mu = -1$, $\nabla_u u = 0$). Decompose the spatial velocity-gradient tensor $B_{\mu\nu} = \nabla_\nu u_\mu$ (orthogonal to $u^\mu$) into three irreducible pieces on the 3D orthogonal subspace $h_{\mu\nu} = g_{\mu\nu} + u_\mu u_\nu$:
$$B_{\mu\nu} = \frac{1}{3}\theta\,h_{\mu\nu} + \sigma_{\mu\nu} + \omega_{\mu\nu},$$
where **expansion** $\theta = \nabla_\mu u^\mu$ measures fractional volume growth, **shear** $\sigma_{\mu\nu} = B_{(\mu\nu)} - \frac{1}{3}\theta h_{\mu\nu}$ measures volume-preserving distortion ($\sigma_{\mu\nu}\sigma^{\mu\nu} \ge 0$) and **vorticity** $\omega_{\mu\nu} = B_{[\mu\nu]}$ measures twist ($\omega_{\mu\nu}\omega^{\mu\nu} \ge 0$). Differentiating $\theta$ along proper time $\tau$ produces the **timelike Raychaudhuri equation**:
$$\frac{d\theta}{d\tau} = -\frac{1}{3}\theta^2 - \sigma_{\mu\nu}\sigma^{\mu\nu} + \omega_{\mu\nu}\omega^{\mu\nu} - R_{\mu\nu}u^\mu u^\nu.$$
(For a null geodesic congruence in 4D with affine parameter $\lambda$, the coefficient $1/3$ changes to $1/2$ because the transverse screen space is 2-dimensional!)

## Energy conditions and gravitational focusing

To conclude that gravity is universally **attractive** ($R_{\mu\nu}u^\mu u^\nu \ge 0$), physics imposes local pointwise **energy conditions** on $T_{\mu\nu}$ (which via Einstein's equations translate directly to Ricci positivity):
- **Null Energy Condition (NEC)**: $T_{\mu\nu}k^\mu k^\nu \ge 0$ for all null $k^\mu$ (for a perfect fluid: $\rho + p \ge 0$), equivalent to $R_{\mu\nu}k^\mu k^\nu \ge 0$ (even with $\Lambda \neq 0$!).
- **Weak Energy Condition (WEC)**: $T_{\mu\nu}u^\mu u^\nu \ge 0$ for all timelike $u^\mu$ ($\rho \ge 0$ and $\rho + p \ge 0$).
- **Strong Energy Condition (SEC)**: $(T_{\mu\nu} - \frac{1}{2}T g_{\mu\nu})u^\mu u^\nu \ge 0$ ($\rho + p \ge 0$ and $\rho + 3p \ge 0$), equivalent for $\Lambda = 0$ to the timelike convergence condition $R_{\mu\nu}u^\mu u^\nu \ge 0$!
- **Dominant Energy Condition (DEC)**: WEC plus $-T^\mu{}_\nu u^\nu$ is future-directed causal ($\rho \ge |p|$).

## Caustic blow-up time and the Penrose-Hawking theorems

Whenever a timelike congruence is hypersurface-orthogonal (irrotational, $\omega_{\mu\nu} = 0$) and SEC holds ($R_{\mu\nu}u^\mu u^\nu \ge 0$), the Raychaudhuri equation simplifies to the Riccati inequality $\frac{d\theta}{d\tau} \le -\frac{1}{3}\theta^2$. If the bundle is initially converging ($\theta(0) = \theta_0 < 0$), integrating immediately forces $\theta(\tau) \to -\infty$ (a **caustic / conjugate point**) within finite proper time $\tau \le \frac{3}{|\theta_0|}$ (or affine parameter $\lambda \le \frac{2}{|\theta_0|}$ for null congruences)! Combining focusing with global hyperbolicity and a **closed trapped surface** (where BOTH outgoing and ingoing null congruences have $\theta_0 < 0$) yields Penrose's theorem: spacetime MUST be null-geodesically incomplete!

## Definition

For a hypersurface-orthogonal timelike geodesic congruence ($u_\mu u^\mu = -1$, $\omega_{\mu\nu} = 0$) in 4D spacetime with expansion $\theta = \nabla_\mu u^\mu$ and shear $\sigma_{\mu\nu}$, the **timelike convergence condition** is $R_{\mu\nu}u^\mu u^\nu \ge 0$ (equivalent to the **Strong Energy Condition** $\rho + 3p \ge 0$, $\rho + p \ge 0$ when $\Lambda = 0$). For a null geodesic congruence ($k_\mu k^\mu = 0$, $\omega_{\mu\nu} = 0$), the **null convergence condition** is $R_{\mu\nu}k^\mu k^\nu \ge 0$ (equivalent to the **Null Energy Condition** $\rho + p \ge 0$).

## Theorem

**Focusing Theorem (Raychaudhuri Bound).** Let $u^\mu$ be a hypersurface-orthogonal ($\omega_{\mu\nu} = 0$) timelike geodesic congruence in a 4D spacetime satisfying the timelike convergence condition $R_{\mu\nu}u^\mu u^\nu \ge 0$. If $\theta(0) = \theta_0 < 0$ along a geodesic $\gamma(\tau)$, then $\theta(\tau) \to -\infty$ within proper time
$$\tau_* \le \frac{3}{|\theta_0|}$$
(assuming the geodesic extends that far). For a hypersurface-orthogonal null congruence satisfying $R_{\mu\nu}k^\mu k^\nu \ge 0$ with $\theta(0) = \theta_0 < 0$, focusing occurs within affine parameter $\lambda_* \le \frac{2}{|\theta_0|}$.

## Proof

First derive the Raychaudhuri equation from the Ricci identity $(\nabla_\nu \nabla_\mu - \nabla_\mu \nabla_\nu)u^\rho = R^\rho{}_{\sigma\nu\mu} u^\sigma$. For $B_{\mu\nu} = \nabla_\nu u_\mu$, differentiate along $u^\sigma$:
$$u^\sigma \nabla_\sigma B_{\mu\nu} = u^\sigma \nabla_\sigma \nabla_\nu u_\mu = u^\sigma \nabla_\nu \nabla_\sigma u_\mu + R^\rho{}_{\mu\nu\sigma} u_\rho u^\sigma.$$
Rewrite $u^\sigma \nabla_\nu \nabla_\sigma u_\mu = \nabla_\nu(u^\sigma \nabla_\sigma u_\mu) - (\nabla_\nu u^\sigma)(\nabla_\sigma u_\mu) = 0 - B^\sigma{}_\nu B_{\mu\sigma}$ using the geodesic equation $u^\sigma \nabla_\sigma u_\mu = 0$. Contracting with $g^{\mu\nu}$ (using $g^{\mu\nu}B_{\mu\nu} = \theta$ and $g^{\mu\nu}R^\rho{}_{\mu\nu\sigma}u_\rho u^\sigma = -R_{\rho\sigma}u^\rho u^\sigma$) gives
$$\frac{d\theta}{d\tau} = -B^{\sigma\mu}B_{\mu\sigma} - R_{\mu\nu}u^\mu u^\nu.$$
Substitute the orthogonal decomposition $B_{\mu\nu} = \frac{1}{3}\theta h_{\mu\nu} + \sigma_{\mu\nu} + \omega_{\mu\nu}$ (where $h^{\mu\nu}h_{\mu\nu} = 3$, $\sigma_{\mu\nu}$ is symmetric traceless and $\omega_{\mu\nu}$ is antisymmetric): cross terms vanish and $B^{\sigma\mu}B_{\mu\sigma} = \frac{1}{3}\theta^2 + \sigma_{\mu\nu}\sigma^{\mu\nu} - \omega_{\mu\nu}\omega^{\mu\nu}$, yielding the exact Raychaudhuri equation!

Now impose $\omega_{\mu\nu} = 0$ and $R_{\mu\nu}u^\mu u^\nu \ge 0$. Since $\sigma_{\mu\nu}$ is purely spatial, $\sigma_{\mu\nu}\sigma^{\mu\nu} \ge 0$, so
$$\frac{d\theta}{d\tau} \le -\frac{1}{3}\theta^2.$$
For $\theta(0) = \theta_0 < 0$, $\theta(\tau)$ remains strictly negative, so dividing by $\theta^2 > 0$ gives $\frac{d}{d\tau}\!\left(\frac{1}{\theta}\right) = -\frac{1}{\theta^2}\frac{d\theta}{d\tau} \ge \frac{1}{3}$. Integrating from 0 to $\tau$ yields
$$\frac{1}{\theta(\tau)} \ge \frac{1}{\theta_0} + \frac{\tau}{3} = -\frac{1}{|\theta_0|} + \frac{\tau}{3}.$$
As $\tau$ approaches $\frac{3}{|\theta_0|}$, the right-hand side approaches 0 from below, forcing $\theta(\tau) \to -\infty$ at some $\tau_* \le \frac{3}{|\theta_0|}$! For null congruences, the screen space has dimension $n - 2 = 2$, replacing $\frac{1}{3}\theta^2$ by $\frac{1}{2}\theta^2$ and yielding $\lambda_* \le \frac{2}{|\theta_0|}$.

## Worked example

Test the four energy conditions on a cosmological fluid with $\rho = 10$ and $p = -4$ ($w = -0.4$), and compute a caustic bound:
- **NEC** ($\rho + p \ge 0$): $10 + (-4) = 6 \ge 0$ — **holds**.
- **WEC** ($\rho \ge 0$ and $\rho + p \ge 0$): $10 \ge 0$ and $6 \ge 0$ — **holds**.
- **DEC** ($\rho \ge |p|$): $10 \ge 4$ — **holds**.
- **SEC** ($\rho + 3p \ge 0$): $10 + 3(-4) = -2 < 0$ — **violated!** (Indeed, any dark-energy fluid with $w < -1/3$ violates SEC and causes cosmic acceleration rather than deceleration!)
For an irrotational dust congruence ($\rho = 10, p = 0$, SEC holds) starting with initial convergence $\theta_0 = -0.6\,\text{s}^{-1}$, the focusing theorem guarantees a caustic within proper time $\tau_* \le \frac{3}{0.6} = 5\,\text{s}$.

## Counterexample

Both **irrotationality ($\omega_{\mu\nu} = 0$)** and the **energy condition ($R_{\mu\nu}u^\mu u^\nu \ge 0$)** are indispensable for focusing and singularity formation! First, **de Sitter spacetime** (pure positive cosmological constant $\Lambda > 0$, equivalent to $p = -\rho < 0$) violates SEC ($\rho + 3p = -2\rho < 0$) and has $R_{\mu\nu}u^\mu u^\nu = -\Lambda < 0$: de Sitter spacetime is completely **geodesically complete** with zero singularities! Second, **Godel's rotating universe** satisfies WEC and SEC with dust plus negative $\Lambda$, yet its matter congruence has nonzero **vorticity** $\omega_{\mu\nu}\omega^{\mu\nu} > 0$, whose centrifugal repulsion balances gravitational attraction so Godel spacetime is geodesically complete and singularity-free!

### Common mistake

Students often interpret the Penrose-Hawking singularity theorems as proving that a **curvature invariant** (such as $R_{\mu\nu\rho\sigma}R^{\mu\nu\rho\sigma}$) blows up to infinity. Technically, the singularity theorems prove **geodesic incompleteness** (existence of a causal geodesic that terminates at finite affine parameter); while curvature blow-up is the physical mechanism in Schwarzschild and FLRW Big Bang singularities, geodesic incompleteness can also occur at a Cauchy horizon or conical/extendible boundary!

## Related concepts

This lesson builds on Stress-energy conservation and Einstein field equations and Comparison theorems and Bonnet-Myers. It is the foundation of global causal analysis and black-hole thermodynamics.
