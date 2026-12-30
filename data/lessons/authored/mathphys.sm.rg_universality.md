# RG fixed points, scaling dimensions and universality

One of the deepest discoveries of twentieth-century physics is **universality**: liquid-vapor critical points, uniaxial ferromagnets and binary alloy transitions share the exact same critical exponents ($\alpha, \beta, \gamma, \delta, \nu, \eta$) despite completely different microscopic atoms and interactions. Wilson's renormalization group explains universality geometrically: linearizing the smooth RG transformation $\mathcal{R}_b$ around an unstable critical fixed point $K^{*}$ splits coupling space into a tiny number of **relevant** unstable directions ($y_i > 0$, typically temperature and magnetic field) and infinitely many **irrelevant** stable directions ($y_i < 0$) that decay to zero under coarse graining! All microscopic models in the basin of attraction of the same fixed point share identical critical exponents, determined solely by the eigenvalues $b^{y_i}$ of the linearized RG Jacobian $D\mathcal{R}_b(K^{*})$.

## Linearized RG flow, eigenvalues and scaling dimensions

Near a critical fixed point $K^{*} = \mathcal{R}_b(K^{*})$ in coupling space, write $K = K^{*} + \delta K$ and linearize: $\delta K' = M_b\,\delta K + O(\|\delta K\|^2)$, where $M_b = D\mathcal{R}_b(K^{*})$. Because composing two RG rescalings obeys the semigroup law $M_{b_1 b_2} = M_{b_1} M_{b_2}$, the eigenvalues of $M_b$ take the power-law form $\lambda_i = b^{y_i}$, defining the **RG scaling exponents** $y_i = \frac{\ln \lambda_i}{\ln b}$ (scaling fields $u_i$ obey $u_i' = b^{y_i} u_i$). Eigenvectors classify into three types:
- **Relevant** ($y_i > 0$, $\lambda_i > 1$): perturbations grow under coarse graining and must be tuned to zero to reach criticality (e.g. reduced temperature $t$ with $y_t > 0$ and magnetic field $h$ with $y_h > 0$).
- **Irrelevant** ($y_i < 0$, $|\lambda_i| < 1$): perturbations shrink away under coarse graining, explaining why microscopic lattice details do not alter critical exponents!
- **Marginal** ($y_i = 0$, $\lambda_i = 1$): higher-order nonlinear terms decide stability and produce logarithmic corrections.

## Deriving critical exponents from y_t and y_h

At a standard Ising-like fixed point with two relevant scaling fields — thermal $t$ (exponent $y_t > 0$) and magnetic $h$ (exponent $y_h > 0$) — the singular part of the free energy density obeys the homogeneous scaling relation $f_s(t, h) = b^{-d} f_s(b^{y_t} t,\, b^{y_h} h)$, while the correlation length obeys $\xi(t, 0) = b\,\xi(b^{y_t} t, 0)$. Choosing the scale factor $b = |t|^{-1/y_t}$ immediately locks EVERY critical exponent in terms of $(d, y_t, y_h)$:
$$\nu = \frac{1}{y_t}, \qquad \alpha = 2 - \frac{d}{y_t}, \qquad \beta = \frac{d - y_h}{y_t}, \qquad \gamma = \frac{2y_h - d}{y_t}, \qquad \delta = \frac{y_h}{d - y_h}, \qquad \eta = 2 + d - 2y_h.$$

## Hyperscaling relations and universality classes

Because six critical exponents $(\alpha, \beta, \gamma, \delta, \nu, \eta)$ are all determined by just TWO numbers $(y_t, y_h)$ (plus spatial dimension $d$), they obey four exact **scaling and hyperscaling identities** across every model in the universality class:
- **Rushbrooke**: $\alpha + 2\beta + \gamma = 2$;
- **Widom**: $\gamma = \beta(\delta - 1)$;
- **Fisher**: $\gamma = \nu(2 - \eta)$;
- **Josephson (hyperscaling)**: $2 - \alpha = d\nu$ (valid below the upper critical dimension $d \le d_u = 4$ for Ising).

## Definition

Let $K^{*}$ be a fixed point of an RG map $\mathcal{R}_b$ ($b > 1$) in spatial dimension $d$, with linearized Jacobian $M_b = D\mathcal{R}_b(K^{*})$ having eigenvalues $\lambda_i = b^{y_i}$. The exponent $y_i = \frac{\ln|\lambda_i|}{\ln b}$ is the **RG eigenvalue** (scaling dimension of coupling $u_i$); the **operator scaling dimension** of the conjugate local field $\mathcal{O}_i$ is $\Delta_i = d - y_i$. A coupling is **relevant** if $y_i > 0$ ($\Delta_i < d$), **marginal** if $y_i = 0$ ($\Delta_i = d$) and **irrelevant** if $y_i < 0$ ($\Delta_i > d$).

## Theorem

**RG Scaling Laws Theorem.** Suppose the singular free-energy density $f_s(t, h)$ and correlation length $\xi(t, 0)$ satisfy the RG homogeneity relations
$$f_s(t, h) = b^{-d} f_s(b^{y_t} t,\, b^{y_h} h), \qquad \xi(t, 0) = b\,\xi(b^{y_t} t, 0)$$
for all $b > 0$ with $y_t > 0$ and $d/2 < y_h < d$, and that $f_s(\pm 1, 0)$, $\partial_h f_s(-1, 0)$, $\partial_h^2 f_s(1, 0)$, $f_s(0, 1)$ and $\xi(1, 0)$ are finite and nonzero. Then the critical exponents ($C \sim |t|^{-\alpha}$, $m \sim (-t)^{\beta}$, $\chi \sim |t|^{-\gamma}$, $m(0, h) \sim |h|^{1/\delta}$, $\xi \sim |t|^{-\nu}$) satisfy:
$$\nu = \frac{1}{y_t}, \quad \alpha = 2 - \frac{d}{y_t}, \quad \beta = \frac{d - y_h}{y_t}, \quad \gamma = \frac{2y_h - d}{y_t}, \quad \delta = \frac{y_h}{d - y_h},$$
and automatically obey Rushbrooke ($\alpha + 2\beta + \gamma = 2$), Widom ($\gamma = \beta(\delta - 1)$) and Josephson ($2 - \alpha = d\nu$).

## Proof

Set $h = 0$ and choose $b = |t|^{-1/y_t}$ so $b^{y_t}|t| = 1$. Substituting into $\xi(t, 0) = b\,\xi(b^{y_t}t, 0)$ gives $\xi(t, 0) = |t|^{-1/y_t}\xi(\operatorname{sgn}(t), 0)$, immediately proving $\nu = 1/y_t$. Substituting the same $b = |t|^{-1/y_t}$ into $f_s(t, 0) = b^{-d} f_s(b^{y_t}t, 0)$ gives $f_s(t, 0) = |t|^{d/y_t} f_s(\operatorname{sgn}(t), 0)$. Differentiating twice with respect to $t$ yields the specific heat $C \sim \partial_t^2 f_s \sim |t|^{d/y_t - 2}$, giving $-\alpha = d/y_t - 2$, i.e. $\alpha = 2 - d/y_t = 2 - d\nu$ (Josephson hyperscaling!).

Next differentiate $f_s(t, h) = b^{-d} f_s(b^{y_t}t, b^{y_h}h)$ once and twice with respect to $h$, then set $h = 0$:
$$m(t, 0) = -\frac{\partial f_s}{\partial h}(t, 0) = -b^{y_h - d} \partial_2 f_s(b^{y_t} t, 0), \qquad \chi(t, 0) = -\frac{\partial^2 f_s}{\partial h^2}(t, 0) = -b^{2y_h - d} \partial_2^2 f_s(b^{y_t} t, 0).$$
Choosing $b = |t|^{-1/y_t}$ gives $m \sim (-t)^{(d - y_h)/y_t}$ (so $\beta = (d - y_h)/y_t$) and $\chi \sim |t|^{-(2y_h - d)/y_t}$ (so $\gamma = (2y_h - d)/y_t$). At criticality $t = 0$, choose $b = |h|^{-1/y_h}$ in $m(0, h) = -b^{y_h - d}\partial_2 f_s(0, b^{y_h}h)$ to obtain $m(0, h) \sim |h|^{(d - y_h)/y_h}$, proving $1/\delta = (d - y_h)/y_h$, i.e. $\delta = y_h/(d - y_h)$.

Finally, verify Rushbrooke and Widom directly by algebra:
$$\alpha + 2\beta + \gamma = \left(2 - \frac{d}{y_t}\right) + \frac{2d - 2y_h}{y_t} + \frac{2y_h - d}{y_t} = 2,$$
$$\beta(\delta - 1) = \frac{d - y_h}{y_t}\left(\frac{y_h}{d - y_h} - 1\right) = \frac{2y_h - d}{y_t} = \gamma.$$

## Worked example

Consider the exact 2D Ising universality class ($d = 2$), whose exact Onsager/CFT RG eigenvalues are $y_t = 1$ and $y_h = 15/8 = 1.875$. Compute all six critical exponents:
- $\nu = 1/y_t = 1$;
- $\alpha = 2 - 2/1 = 0$ (logarithmic specific heat divergence);
- $\beta = (2 - 15/8)/1 = 1/8 = 0.125$;
- $\gamma = (30/8 - 2)/1 = 14/8 = 7/4 = 1.75$;
- $\delta = (15/8)/(1/8) = 15$;
- $\eta = 2 + 2 - 30/8 = 2/8 = 1/4 = 0.25$.
Check every scaling identity: Rushbrooke $0 + 2(0.125) + 1.75 = 2$, Widom $0.125(15 - 1) = 1.75 = \gamma$, Fisher $1(2 - 0.25) = 1.75 = \gamma$ and Josephson $2 - 0 = 2(1)$.

## Counterexample

The **Josephson hyperscaling law** $2 - \alpha = d\nu$ **breaks above the upper critical dimension** $d > d_u = 4$ for the $\phi^4$ Ising universality class! For $d = 5$, mean-field (Gaussian fixed point) exponents become exact: $\alpha = 0$, $\beta = 1/2$, $\gamma = 1$, $\delta = 3$, $\nu = 1/2$ and $\eta = 0$. Checking Josephson gives $2 - \alpha = 2 \neq 5(1/2) = 2.5 = d\nu$! Why did the theorem's hypothesis fail? Because the quartic coupling $u$ is a **dangerously irrelevant variable** ($y_u = 4 - d < 0$): even though $u \to 0$ under RG, $f_s(t, h, u) \sim u^{-1}$ is singular at $u = 0$, violating the assumption that $f_s(\pm 1, 0, u)$ remains finite and nonzero at the Gaussian fixed point $u^* = 0$!

### Common mistake

Students often plug $d > 4$ mean-field exponents into $2 - \alpha = d\nu$ and conclude that the RG framework fails above four dimensions, or confuse the coupling scaling exponent $y_i$ with the operator dimension $\Delta_i = d - y_i$. Always check whether $y_i > 0$ (equivalent to $\Delta_i < d$) for relevance; remember that Rushbrooke, Widom and Fisher still hold for ALL $d > 4$ ($0 + 2(1/2) + 1 = 2$) even when dangerously irrelevant variables violate hyperscaling.

## Related concepts

This lesson builds on Real-space renormalization group and coarse graining. It connects critical phenomena in statistical mechanics directly to conformal field theory and asymptotic freedom in quantum field theory.
