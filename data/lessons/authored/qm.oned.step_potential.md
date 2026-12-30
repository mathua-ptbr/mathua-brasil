# Step potentials, reflection and transmission

When a classical particle meets a sharp potential step of height $V_0$, its outcome is binary: $100\%$ transmission if $E > V_0$ and $100\%$ reflection if $E < V_0$. Quantum matter waves behave differently. Even when $E > V_0$, the abrupt wavenumber mismatch causes partial reflection—just like light partially reflecting at glass. When $E < V_0$, steady reflection reaches $100\%$ while the wavefunction still penetrates an evanescent skin depth $1/\kappa$ into the forbidden step with a measurable phase shift.

## Above-step reflection and transmission ($E > V_0$)

An incident wave of energy $E > V_0$ crossing from $V = 0$ ($k_1 = \sqrt{2mE}/\hbar$) into $V = V_0$ ($k_2 = \sqrt{2m(E - V_0)}/\hbar$) obeys $r = (k_1 - k_2)/(k_1 + k_2)$ and $t = 2 k_1/(k_1 + k_2)$, yielding $R = (k_1 - k_2)^2/(k_1 + k_2)^2$ and $T = 4 k_1 k_2/(k_1 + k_2)^2$.

## Flux conservation and velocity-ratio factor

Because the transmitted wave slows to $v_2 = \hbar k_2/m$, transmission probability is $T = J_{\text{trans}}/J_{\text{inc}} = (k_2/k_1)|t|^2$, NOT $|t|^2$. Multiplying by the speed ratio $k_2/k_1$ guarantees exact flux conservation $R + T = 1$.

## Below-step total reflection and evanescent penetration ($E < V_0$)

For $0 < E < V_0$, the wave decays as $t e^{-\kappa x}$ ($\kappa = \sqrt{2m(V_0 - E)}/\hbar$). Matching gives $r = (k_1 - i\kappa)/(k_1 + i\kappa)$ with $|r|^2 = 1$ ($R = 1, T = 0$), reflected phase shift $\delta = -2\arctan(\kappa/k_1)$ and probability decay depth $1/(2\kappa)$.

## Definition

For $V(x) = 0$ ($x < 0$) and $V(x) = V_0 > 0$ ($x \ge 0$), with $k_1 = \sqrt{2mE}/\hbar$, $k_2 = \sqrt{2m(E - V_0)}/\hbar$ ($E > V_0$) and $\kappa = \sqrt{2m(V_0 - E)}/\hbar$ ($E < V_0$) in $\mathrm{m^{-1}}$, the dimensionless reflection and transmission probabilities ($R, T \in [0, 1]$) are
$$R = \left(\frac{k_1 - k_2}{k_1 + k_2}\right)^2, \qquad T = \frac{4 k_1 k_2}{(k_1 + k_2)^2} \quad (E > V_0),$$
and $R = 1$, $T = 0$ for $0 < E < V_0$.

## Derivation

Write $\psi = e^{ik_1 x} + r e^{-ik_1 x}$ ($x < 0$) and $\psi = t e^{ik_2 x}$ ($x > 0$). Continuity of $\psi$ and $\psi'$ at $x = 0$ gives $1 + r = t$ and $k_1(1 - r) = k_2 t$, solving to
$$r = \frac{k_1 - k_2}{k_1 + k_2}, \qquad t = \frac{2 k_1}{k_1 + k_2}.$$
Using probability currents $J_{\text{inc}} = \hbar k_1/m$, $J_{\text{refl}} = -(\hbar k_1/m)|r|^2$ and $J_{\text{trans}} = (\hbar k_2/m)|t|^2$ gives $R = |r|^2$ and $T = (k_2/k_1)|t|^2 = 4 k_1 k_2/(k_1 + k_2)^2$. Substituting $k_2 \to i\kappa$ for $E < V_0$ yields $|r|^2 = 1$ and $J_{\text{trans}} = 0$.

## Worked example

Electrons with $E = 16\,\mathrm{eV}$ strike a potential step $V_0 = 12\,\mathrm{eV}$. Find $k_2/k_1$, $R$ and $T$.

1. Wavenumber ratio: $k_2/k_1 = \sqrt{(16 - 12)/16} = \sqrt{0.25} = 0.50$. Unit check: dimensionless.
2. Reflection: $R = [(1 - 0.5)/(1 + 0.5)]^2 = (1/3)^2 = 1/9 \approx 0.111$.
3. Transmission: $T = 4(1)(0.5)/(1.5)^2 = 8/9 \approx 0.889$. Flux check: $R + T = 1$.

## Limiting cases and validity

As $E \gg V_0$, $k_2/k_1 \to 1$ so $R \to 0$ and $T \to 1$ (classical limit). As $E \to V_0^+$, $k_2 \to 0$ gives $R \to 1$ and $T \to 0$ continuously. The same formulas apply to a downward step ($V_0 < 0$), showing quantum partial reflection even off a potential drop; smooth ramps of width $w \gg 1/k_1$ suppress reflection exponentially.

### Common mistake

A classic mistake is setting $T = |t|^2 = 4 k_1^2/(k_1 + k_2)^2$, which exceeds 1 whenever $k_1 > k_2$ and violates flux conservation. Always multiply $|t|^2$ by $k_2/k_1$ when asymptotic potentials differ.

## Related concepts

This lesson builds on Probability current and local conservation and Finite square well and bound-state parity. It leads directly to Potential barriers and quantum tunneling.
