# Lenz's law and motional EMF

When a metal bar slides across a stationary magnetic field, no changing magnetic field exists anywhere in the laboratory frame—yet an electromotive force still drives current around the circuit! Here the magnetic Lorentz force $q(\mathbf{v}\times\mathbf{B})$ pushes conduction electrons directly along the moving rod, creating **motional EMF**. Remarkably, the resulting voltage equals $-d\Phi_B/dt$ with the exact same minus sign as transformer induction. Lenz's law explains why that minus sign is required by energy conservation: the induced current always creates a magnetic braking force opposing the motion, ensuring mechanical work done by an external agent matches electrical Joule heat dissipated in the circuit.

## Motional EMF across a conducting rod sliding on rails

A straight conducting bar of length $L$ sliding at speed $v$ perpendicular to both its own length and a uniform magnetic field $\mathbf{B}$ develops an open-circuit potential difference (motional EMF) between its ends:
$$\mathcal{E} = B L v.$$
More generally, for a wire segment moving at velocity $\mathbf{v}$ through $\mathbf{B}$, $\mathcal{E} = \int (\mathbf{v}\times\mathbf{B})\cdot d\mathbf{l}$. Using the right-hand rule, positive charges are pushed toward the $\mathbf{v}\times\mathbf{B}$ end, making that end the higher-potential terminal.

## Induced current, braking force and power balance

When the sliding rod closes a conducting rail loop of total resistance $R$, the motional EMF drives current $I = B L v / R$. The magnetic field then exerts a Laplace braking force on that current-carrying rod opposing its velocity:
$$F_{\text{brake}} = I L B = \frac{B^2 L^2 v}{R}.$$
To maintain constant speed $v$, an external puller must supply mechanical power $P_{\text{mech}} = F_{\text{brake}} v = B^2 L^2 v^2 / R$, which equals the electrical Joule heating rate $P_{\text{elec}} = I^2 R = \mathcal{E}^2 / R$ identically.

## AC generator peak EMF from a rotating coil

Rotating an $N$-turn planar coil of area $A$ at constant angular speed $\omega$ about an axis perpendicular to uniform field $\mathbf{B}$ varies flux sinusoidally as $\Phi_B(t) = B A \cos(\omega t)$. Differentiating gives a sinusoidal alternating EMF:
$$\mathcal{E}(t) = -N\frac{d\Phi_B}{dt} = N B A \omega \sin(\omega t), \qquad \mathcal{E}_{\max} = N B A \omega.$$

## Definition

Motional EMF is the work per unit charge performed by the magnetic force $\mathbf{f}_{\text{mag}} = \mathbf{v}\times\mathbf{B}$ along a moving conductor, $\mathcal{E} = \oint (\mathbf{v}\times\mathbf{B})\cdot d\mathbf{l}$, with SI unit volt ($\text{V} = \text{T}\cdot\text{m}^2/\text{s}$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-1}$). Braking force $F_{\text{brake}}$ has unit newton ($\text{N}$); angular velocity $\omega = 2\pi f$ has unit $\text{rad/s}$. Lenz's law sign convention: induced current produces an induced magnetic field opposing the *change* in flux $\Delta\Phi_B$ (not opposing $\mathbf{B}$ itself).

## Derivation

Consider a rectangular rail circuit of width $L$ in the $xy$-plane with uniform field $\mathbf{B} = B\hat{\mathbf{z}}$ pointing out of the page and a sliding bar at $x(t)$ moving at $\mathbf{v} = v\hat{\mathbf{x}}$. In the laboratory frame, charge $q$ inside the bar experiences magnetic force $\mathbf{F}_B = q(\mathbf{v}\times\mathbf{B}) = -q v B \hat{\mathbf{y}}$ pushing positive charge downward along the bar. Integrating force per unit charge from $y = L$ to $y = 0$ gives $\mathcal{E} = B L v$. Meanwhile, the enclosed flux is $\Phi_B(t) = B L x(t)$, so $-d\Phi_B/dt = -B L v$, matching magnitude and clockwise orientation (whose induced field points into the page, $-\hat{\mathbf{z}}$, opposing the increasing $+\hat{\mathbf{z}}$ flux). Finally, the downward current $I = B L v/R$ feels force $\mathbf{F} = I(-L\hat{\mathbf{y}})\times(B\hat{\mathbf{z}}) = -(B^2 L^2 v/R)\hat{\mathbf{x}}$, braking the rod.

## Worked example

A conducting rod of length $L = 0.50\text{ m}$ slides at constant speed $v = 4.0\text{ m/s}$ along frictionless horizontal rails connected through resistance $R = 2.0\,\Omega$ inside a vertical uniform magnetic field $B = 0.80\text{ T}$. Compute the induced EMF $\mathcal{E}$, induced current $I$, magnetic braking force $F_{\text{brake}}$ and mechanical power $P_{\text{mech}}$.

1. Motional EMF: $\mathcal{E} = B L v = (0.80\text{ T})(0.50\text{ m})(4.0\text{ m/s}) = 1.60\text{ V}$.
2. Induced current: $I = \mathcal{E}/R = 1.60\text{ V} / 2.0\,\Omega = 0.80\text{ A}$.
3. Magnetic braking force:
$$F_{\text{brake}} = I L B = (0.80\text{ A})(0.50\text{ m})(0.80\text{ T}) = 0.32\text{ N}.$$
4. Power check: $P_{\text{mech}} = F_{\text{brake}} v = (0.32\text{ N})(4.0\text{ m/s}) = 1.28\text{ W}$, matching $P_{\text{elec}} = I^2 R = (0.80)^2(2.0) = 1.28\text{ W}$.
Unit check: $\text{T}\cdot\text{m}\cdot(\text{m/s}) = (\text{V}\cdot\text{s/m}^2)\cdot\text{m}^2/\text{s} = \text{V}$.

## Limiting cases and validity

- **Open-circuit limit ($R \to \infty$):** $I \to 0$ and $F_{\text{brake}} \to 0$, so the rod coasts freely with zero magnetic drag while maintaining steady voltage $\mathcal{E} = B L v$ between its ends via static charge separation.
- **Zero-resistance superconducting limit ($R \to 0$):** Any attempt to change enclosed flux induces an opposing current that keeps total flux strictly constant ($\Phi_{\text{tot}} = \text{const}$, magnetic flux trapping).
- **Relativistic unity:** In the moving rod's rest frame, Lorentz transformation converts the lab's magnetic field into an electric field $\mathbf{E}' = \mathbf{v}\times\mathbf{B}$, unifying motional EMF and Faraday induction into one relativistic law.

### Common mistake

Thinking that Lenz's law makes the induced magnetic field always point *opposite* to the external field $\mathbf{B}$—when external flux is *decreasing*, the induced magnetic field points in the *same* direction as $\mathbf{B}$ to oppose the decrease! Also forgetting that $\mathbf{v}$, $\mathbf{L}$ and $\mathbf{B}$ must be mutually perpendicular for $\mathcal{E} = B L v$.

## Related concepts

This lesson builds on Faraday's law of electromagnetic induction and Magnetic Lorentz force and cyclotron motion. It explains electromagnetic braking, eddy-current dampers and electromechanical power generation.
