# Elastic instability and Euler column buckling

A slender elastic column loaded in compression can lose stability before the material reaches its yield stress. At a critical load the straight equilibrium branch bifurcates to a bent shape, and the Euler formula predicts this load from bending stiffness and effective length. Buckling is an elastic instability governed by a fourth-order eigenvalue problem rather than a strength failure, so it depends strongly on end conditions, cross-section shape and length.

## Pinned-pinned Euler critical load

For an ideal pinned-pinned column of length $L$, the Euler critical load is
$$P_{\mathrm{cr}} = \frac{\pi^2 EI}{L^2}.$$
With $E = 200\text{ GPa}$, $I = 100\text{ cm}^4 = 1.00\times10^{-6}\text{ m}^4$ and $L = 2.0\text{ m}$,
$$P_{\mathrm{cr}} = \frac{\pi^2(200\times10^9)(1.00\times10^{-6})}{(2.0)^2} = 4.93\times10^5\text{ N} = 493.48\text{ kN}.$$
The load is inversely proportional to the square of length, so doubling the column length reduces the critical load to one quarter. The derivation assumes small pre-buckling deformation, linear elasticity and ideal pin supports.

## Effective length and end conditions

Real columns have end conditions that change the buckled shape and effective length $KL$. Fixed-free, pinned-pinned, fixed-pinned and fixed-fixed columns have effective length factors $K = 2.0$, 1.0, 0.70 and 0.50 respectively in ideal Euler theory. The critical load scales as
$$P_{\mathrm{cr}} = \frac{\pi^2 EI}{(KL)^2}.$$
For the same steel column with $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ and $L = 2\text{ m}$, a fixed-free column has $K = 2.0$ and carries $493.48/4 = 123.37\text{ kN}$, while a fixed-fixed column with $K = 0.5$ carries four times the pinned value, $1973.9\text{ kN}$. Support rotational restraint therefore strongly increases buckling capacity.

## Slenderness ratio and critical stress

For a solid circular column of radius $R$, the radius of gyration satisfies $r_g^2 = I/A = R^2/4$, so $r_g = R/2$. Dividing the Euler load by cross-sectional area $A$ gives the critical buckling stress
$$\sigma_{\mathrm{cr}} = \frac{\pi^2 E}{(L/r_g)^2} = \frac{\pi^2 E r_g^2}{L^2}.$$
With $E = 200\text{ GPa}$, $R = 20\text{ mm}$ and $L = 2.0\text{ m}$, $r_g = 0.010\text{ m}$ and
$$\sigma_{\mathrm{cr}} = \frac{\pi^2(200\times10^9)(0.010)^2}{(2.0)^2} = 49.35\text{ MPa}.$$
A larger slenderness ratio $L/r_g$ lowers the critical stress; if the critical stress exceeds the material yield strength, the column yields before elastic buckling and the Euler formula no longer applies.

## Definitions and governing equations

Consider a straight pin-ended column of flexural rigidity $EI$ and length $L$ compressed by axial load $P$. Let $v(x)$ be a small lateral deflection from the straight state. The bending moment at section $x$ due to the axial load acting through the eccentricity $v$ is $M(x) = -Pv(x)$ in the sign convention for positive curvature, and Euler-Bernoulli bending gives $EI\,v'' = M = -Pv$. Rearranged, $v'' + (P/(EI))v = 0$ with boundary conditions $v(0) = v(L) = 0$ for pinned ends. The general solution is $v = A\sin(kx) + B\cos(kx)$ with $k^2 = P/(EI)$. The boundary at $x = 0$ forces $B = 0$; at $x = L$, $A\sin(kL) = 0$. A nontrivial buckled mode $A \ne 0$ requires $kL = n\pi$ for positive integer $n$. The smallest load corresponds to $n = 1$, giving $P_{\mathrm{cr}} = \pi^2 EI/L^2$. For other end conditions the boundary conditions change the effective length $KL$ of the half-wave: clamped-clamped has inflection points at $L/4$ and $3L/4$ giving an effective length of $L/2$; clamped-free behaves as a pinned-pinned column of length $2L$; clamped-pinned has an effective length near $0.7L$ from the transcendental eigenvalue equation $\tan(kL) = kL$. The slenderness ratio $\lambda_s = L/r_g$ with $r_g^2 = I/A$ collects geometry into the critical stress $\sigma_{\mathrm{cr}} = \pi^2 E/\lambda_s^2$.

## Derivation

Substitute $v(x)$ into the fourth-order beam equation $EI\,v'''' + P v'' = 0$, which follows by differentiating the moment relation twice and using $V = -Pv'$ from axial force projection. Assume $v = e^{mx}$, giving $m^2(EI m^2 + P) = 0$. The four roots are $m = 0$ (double) and $m = \pm i\sqrt{P/(EI)}$, so $v = C_1 + C_2 x + C_3\sin(kx) + C_4\cos(kx)$ with $k = \sqrt{P/(EI)}$. Applying pinned-pinned conditions $v(0) = v''(0) = 0$ and $v(L) = v''(L) = 0$ eliminates $C_1$, $C_4$ and the linear term up to rigid translation, leaving $C_3\sin(kL) = 0$. The lowest nonzero $k$ is $\pi/L$, yielding $P_{\mathrm{cr}} = \pi^2EI/L^2$ and buckled shape $v \propto \sin(\pi x/L)$. For a solid circular section, $I = \pi R^4/4$ and $A = \pi R^2$, so $r_g^2 = I/A = R^2/4$. Substituting into $P_{\mathrm{cr}}/A$ gives $\pi^2 E R^2/(4L^2)$, which is $\pi^2E r_g^2/L^2$.

## Worked example

A steel column with $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ and length $2\text{ m}$ is pinned at both ends. Find its critical load, its critical load with fixed-free ends, and the critical stress for a solid circular column of radius $20\text{ mm}$ and length $2\text{ m}$.
1. Flexural rigidity: $I = 100\times10^{-8} = 1.00\times10^{-6}\text{ m}^4$, $EI = 2.00\times10^5\text{ N m}^2$.
2. Pinned critical load: $P_{cr} = \pi^2 EI/L^2 = \pi^2(2.00\times10^5)/4 = 493.48\text{ kN}$.
3. Fixed-free with $K = 2$: $P_{cr} = 493.48/4 = 123.37\text{ kN}$.
4. Circular column radius of gyration: $r_g = R/2 = 0.010\text{ m}$.
5. Critical stress: $\sigma_{cr} = \pi^2(200\times10^9)(0.010)^2/(2.0)^2 = 49.35\text{ MPa}$.
If the yield strength were 35 MPa, this column would yield before reaching the elastic critical stress.

## Counterexample

A short stubby column with length equal to its diameter is predicted by Euler's formula to have an enormous critical stress, several gigapascals, far above the material strength. In reality the stub yields or crushes at its compressive yield stress, so the Euler formula does not describe its failure mode; elastic buckling applies only to slender columns with stress below yield. Another counterexample is a column with initial imperfection or load eccentricity: it deflects from the start and fails by an amplification of bending response rather than by a sharp bifurcation at $P_{\mathrm{cr}}$. Ignoring imperfections overstates the safe load near the Euler value.

## Common mistake

Using the diameter where radius belongs in $I = \pi R^4/4$ of a circular column error by a factor of sixteen in the critical load. Forgetting the square in $(KL)^2$ or using the effective length factor as a multiplier on load rather than on length also corrupts the result. Finally, applying the pinned-pinned formula to a fixed-free column without the factor $K = 2$ overestimates its buckling capacity by a factor of four.

## Related concepts

This lesson builds on Euler-Bernoulli beam bending and Boundary-value eigenvalue problems. It provides the foundation for column design curves, inelastic buckling and structural stability analysis.
