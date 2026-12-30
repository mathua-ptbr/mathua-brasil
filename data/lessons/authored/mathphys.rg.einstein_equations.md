# Stress-energy conservation and Einstein field equations

How does matter dictate the curvature of spacetime? In Newtonian gravity, Poisson's equation $\nabla^2\Phi = 4\pi G\rho$ links the second derivative of the potential to mass density. In general relativity, the source of gravity is the symmetric **stress-energy tensor** $T_{\mu\nu}$, which obeys local covariant conservation $\nabla^\mu T_{\mu\nu} = 0$. Because the Ricci tensor $R_{\mu\nu}$ is NOT automatically divergence-free, Einstein combined $R_{\mu\nu}$ with the Ricci scalar $R$ into the unique divergence-free geometric tensor — the **Einstein tensor** $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$ — producing the field equations $G_{\mu\nu} + \Lambda g_{\mu\nu} = 8\pi G T_{\mu\nu}$ (with $c = 1$), derivable directly from the Einstein-Hilbert action!

## Stress-energy tensor and local conservation nabla^mu T_{mu nu} = 0

In Lorentzian signature $(-, +, +, +)$ with $c = 1$, the symmetric stress-energy tensor $T_{\mu\nu} = T_{\nu\mu}$ measures the flux of $\mu$-momentum across a surface of constant $x^\nu$. For a **perfect fluid** with rest-frame energy density $\rho$, isotropic pressure $p$ and four-velocity $u^\mu$ ($u_\mu u^\mu = -1$),
$$T_{\mu\nu} = (\rho + p)u_\mu u_\nu + p g_{\mu\nu}, \qquad T = g^{\mu\nu}T_{\mu\nu} = -\rho + 3p.$$
Notice that for radiation/electromagnetism ($p = \rho/3$), the trace $T = -\rho + 3(\rho/3) = 0$ vanishes identically! Local conservation of energy and momentum takes the covariant form $\nabla^\mu T_{\mu\nu} = 0$, which reduces to the relativistic Euler equations and continuity equation in curved spacetime.

## Contracted Bianchi identity and the Einstein tensor

Why could Einstein NOT write $R_{\mu\nu} = 8\pi G T_{\mu\nu}$? Because the **contracted second Bianchi identity** proves $\nabla^\mu R_{\mu\nu} = \frac{1}{2}\nabla_\nu R$, so $R_{\mu\nu}$ is not divergence-free unless $R$ is constant! Subtracting $\frac{1}{2}R g_{\mu\nu}$ cancels the gradient exactly: $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$ satisfies $\nabla^\mu G_{\mu\nu} = 0$ **identically** on every pseudo-Riemannian manifold! Taking the trace of the Einstein equation $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ ($\kappa = 8\pi G/c^4$) in $n$ spacetime dimensions gives $(1 - \frac{n}{2})R + n\Lambda = \kappa T$; in $n = 4$ dimensions, this yields the trace-reversed form $R = 4\Lambda - \kappa T$ and $R_{\mu\nu} = \Lambda g_{\mu\nu} + \kappa\bigl(T_{\mu\nu} - \frac{1}{2}T g_{\mu\nu}\bigr)$!

## Einstein-Hilbert action and Lovelock uniqueness

Varying the **Einstein-Hilbert action** $S_{\mathrm{EH}}[g] = \frac{1}{16\pi G}\int_M (R - 2\Lambda)\sqrt{-g}\,d^4 x + S_{\mathrm{matter}}[g, \psi]$ with respect to the inverse metric $g^{\mu\nu}$ yields $\delta S_{\mathrm{EH}} = \frac{1}{16\pi G}\int (G_{\mu\nu} + \Lambda g_{\mu\nu} - 8\pi G T_{\mu\nu})\delta g^{\mu\nu}\sqrt{-g}\,d^4 x$ (where $T_{\mu\nu} = -\frac{2}{\sqrt{-g}}\frac{\delta S_{\mathrm{matter}}}{\delta g^{\mu\nu}}$); diffeomorphism invariance of $S_{\mathrm{matter}}$ automatically implies $\nabla^\mu T_{\mu\nu} = 0$! In $n = 4$ dimensions, Lovelock's theorem guarantees that $G_{\mu\nu} + \Lambda g_{\mu\nu}$ is the **unique** symmetric divergence-free tensor constructed from $g_{\mu\nu}$ and its first two derivatives.

## Definition

On an $n$-dimensional Lorentzian manifold $(M, g)$ ($n \ge 3$) with signature $(-, +, \dots, +)$, Ricci tensor $R_{\mu\nu} = R^\alpha{}_{\mu\alpha\nu}$ and scalar curvature $R = g^{\mu\nu}R_{\mu\nu}$, the **Einstein tensor** is $G_{\mu\nu} = R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu}$. In $n = 4$ dimensions (with $c = 1$), the **Einstein field equations** with cosmological constant $\Lambda$ and stress-energy tensor $T_{\mu\nu}$ are
$$G_{\mu\nu} + \Lambda g_{\mu\nu} = 8\pi G\,T_{\mu\nu}.$$

## Theorem

**Contracted Bianchi Identity and Trace-Reversed Einstein Equations.** Let $(M, g)$ be a smooth $n$-dimensional Lorentzian manifold ($n \ge 3$).
1. $\nabla^\mu G_{\mu\nu} = 0$ identically; hence $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ implies local stress-energy conservation $\nabla^\mu T_{\mu\nu} = 0$.
2. In $n$ dimensions, $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ is algebraically equivalent to
$$R_{\mu\nu} = \frac{2\Lambda}{n - 2}g_{\mu\nu} + \kappa\left(T_{\mu\nu} - \frac{1}{n - 2}T g_{\mu\nu}\right), \qquad R = \frac{2n\Lambda - 2\kappa T}{n - 2}.$$

## Proof

For (1), start from the second Bianchi identity for the Riemann tensor:
$$\nabla_\lambda R_{\rho\sigma\mu\nu} + \nabla_\mu R_{\rho\sigma\nu\lambda} + \nabla_\nu R_{\rho\sigma\lambda\mu} = 0.$$
Contract with $g^{\rho\mu}$ using metric compatibility ($\nabla g = 0$) and antisymmetry $R_{\rho\sigma\nu\lambda} = -R_{\rho\sigma\lambda\nu}$:
$$\nabla_\lambda R_{\sigma\nu} - \nabla_\nu R_{\sigma\lambda} + \nabla^\rho R_{\rho\sigma\nu\lambda} = 0.$$
Now contract with $g^{\sigma\nu}$: the first term gives $\nabla_\lambda R$, the second gives $-\nabla^\nu R_{\nu\lambda}$ and the third gives $\nabla^\rho(-R_{\rho\lambda}) = -\nabla^\rho R_{\rho\lambda}$ (using $R_{\rho\sigma\nu\lambda}g^{\sigma\nu} = -R_{\rho\sigma\lambda\nu}g^{\sigma\nu} = -R_{\rho\lambda}$). Combining all three terms gives
$$\nabla_\lambda R - 2\nabla^\mu R_{\mu\lambda} = 0 \implies \nabla^\mu\!\left(R_{\mu\lambda} - \frac{1}{2}R g_{\mu\lambda}\right) = \nabla^\mu G_{\mu\lambda} = 0.$$
Since $\nabla^\mu(\Lambda g_{\mu\nu}) = 0$, taking $\nabla^\mu$ of $G_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ immediately forces $\nabla^\mu T_{\mu\nu} = 0$.

For (2), contract $R_{\mu\nu} - \frac{1}{2}R g_{\mu\nu} + \Lambda g_{\mu\nu} = \kappa T_{\mu\nu}$ with $g^{\mu\nu}$ using $g^{\mu\nu}g_{\mu\nu} = n$:
$$R - \frac{n}{2}R + n\Lambda = \kappa T \implies \left(1 - \frac{n}{2}\right)R = \kappa T - n\Lambda \implies R = \frac{2n\Lambda - 2\kappa T}{n - 2}.$$
Substituting this expression for $R$ back into $R_{\mu\nu} = \frac{1}{2}R g_{\mu\nu} - \Lambda g_{\mu\nu} + \kappa T_{\mu\nu}$ yields
$$R_{\mu\nu} = \frac{n\Lambda - \kappa T - (n-2)\Lambda}{n - 2}g_{\mu\nu} + \kappa T_{\mu\nu} = \frac{2\Lambda}{n - 2}g_{\mu\nu} + \kappa\left(T_{\mu\nu} - \frac{1}{n - 2}T g_{\mu\nu}\right).$$

## Worked example

Consider a 4-dimensional cosmological perfect fluid ($c = 1$, $8\pi G = 1$, $\Lambda = 0$) with energy density $\rho = 12$ and pressure $p = 2$ (equation of state $p = w\rho$ with $w = 1/6$). Compute the stress-energy trace $T$, the Ricci scalar $R$ and the rest-frame component $R_{00}$ (where $u^\mu = (1, 0, 0, 0)$ and $g_{00} = -1$):
- $T = -\rho + 3p = -12 + 6 = -6$.
- In $n = 4$ with $\Lambda = 0$ and $\kappa = 1$, $R = -T = +6$.
- Since $T_{00} = (\rho + p)(-1)^2 + p(-1) = \rho = 12$, the trace-reversed equation gives
$$R_{00} = T_{00} - \frac{1}{2}T g_{00} = 12 - \frac{1}{2}(-6)(-1) = 12 - 3 = 9 = \frac{1}{2}(\rho + 3p).$$
Notice that pressure contributes $3p$ alongside $\rho$ as an active source of gravitational attraction ($R_{00} = 4\pi G(\rho + 3p)$ in full units)!

## Counterexample

The dimension hypothesis **$n \ge 3$** in Theorem (2) is strictly required! In $n = 2$ spacetime dimensions, the Riemann tensor has only ONE independent component, so $R_{\mu\nu} = \frac{1}{2}R g_{\mu\nu}$ identically on EVERY 2D Lorentzian manifold! Consequently the Einstein tensor vanishes identically ($G_{\mu\nu} \equiv 0$): $2 - 2 = 0$ divides by zero in $R = \frac{2n\Lambda - 2\kappa T}{n-2}$, the Einstein-Hilbert action $\int R\sqrt{-g}\,d^2x = 4\pi\chi(M)$ is purely topological (Gauss-Bonnet theorem) and standard Einstein gravity has NO propagating dynamics in $n = 2$! Even in $n = 3$, the Weyl tensor vanishes identically, so vacuum ($T_{\mu\nu} = 0, \Lambda = 0$) forces completely flat spacetime with no gravitational waves; $n = 4$ is the lowest dimension admitting vacuum gravitational radiation!

### Common mistake

Students frequently assume that vacuum ($T_{\mu\nu} = 0, \Lambda = 0$) implies flat spacetime ($R^\mu{}_{\nu\rho\sigma} = 0$). In $n = 4$ dimensions, $T_{\mu\nu} = 0$ forces ONLY the Ricci tensor to vanish ($R_{\mu\nu} = 0$, 10 equations), leaving the 10 independent components of the traceless **Weyl curvature tensor** $C_{\mu\nu\rho\sigma}$ completely free — which carry the tidal field of a Schwarzschild black hole and propagating gravitational waves!

## Related concepts

This lesson builds on Spacetime geodesics, proper time and geodesic deviation, Bianchi identities and Ricci curvature. It provides the foundation for Schwarzschild spacetime, event horizon and Birkhoff theorem and Raychaudhuri equation, energy conditions and singularities.
