# Phasors and AC complex impedance

Solving sinusoidal steady-state AC circuits with differential equations quickly becomes tedious because resistors, inductors and capacitors shift current relative to voltage by different phases. The phasor method converts calculus into complex algebra: every sinusoidal voltage or current at angular frequency $\omega$ is represented as the real part of a rotating complex exponential $A e^{j\omega t}$ (or $A e^{i\omega t}$). Time differentiation simply multiplies by $j\omega$, replacing every passive component with a complex impedance $Z$ that obeys the exact same series, parallel and Ohm's law rules as DC resistance—while capturing both amplitude attenuation and phase shift simultaneously.

## Inductive and capacitive reactances

At sinusoidal driving angular frequency $\omega = 2\pi f$, the complex impedances of an ideal resistor, inductor and capacitor are
$$Z_R = R, \qquad Z_L = j\omega L = j X_L, \qquad Z_C = \frac{1}{j\omega C} = -j X_C,$$
where the real **inductive reactance** $X_L = \omega L$ grows linearly with frequency and the real **capacitive reactance** $X_C = 1/(\omega C)$ shrinks inversely with frequency. Across an inductor, voltage leads current by $90^\circ$; across a capacitor, voltage lags current by $90^\circ$.

## Series RLC impedance magnitude and RMS current

For a series $RLC$ circuit driven by RMS voltage $V_{\text{rms}}$ at angular frequency $\omega$, impedances add directly: $Z = R + j(X_L - X_C)$. Its magnitude and the resulting RMS current are
$$|Z| = \sqrt{R^2 + (X_L - X_C)^2}, \qquad I_{\text{rms}} = \frac{V_{\text{rms}}}{|Z|}.$$
At series resonance ($\omega = \omega_0 = 1/\sqrt{LC}$), $X_L = X_C$, the imaginary part cancels identically, impedance hits its minimum $|Z| = R$ and current reaches its peak $V_{\text{rms}}/R$.

## Phase angle and average AC real power

The phase angle $\phi$ by which source voltage leads current satisfies $\tan\phi = (X_L - X_C)/R$ and defines the **power factor** $\cos\phi = R/|Z|$. Because ideal inductors and capacitors return all stored energy every half-cycle, only the resistive part dissipates net time-averaged power:
$$P_{\text{avg}} = V_{\text{rms}} I_{\text{rms}} \cos\phi = I_{\text{rms}}^2 R.$$

## Definition

A complex phasor $\tilde{V} = V_0 e^{j\phi_V}$ encodes a real sinusoid $v(t) = \operatorname{Re}(\tilde{V} e^{j\omega t}) = V_0\cos(\omega t + \phi_V)$, with root-mean-square value $V_{\text{rms}} = V_0/\sqrt{2}$. Complex impedance $Z = \tilde{V}/\tilde{I} = R + j X$ has SI unit ohm ($\Omega$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-2}$), where $R$ is resistance and $X = X_L - X_C$ is net reactance. Here $j^2 = -1$ (standard engineering notation, identical to $i$ in physics). Phase angle $\phi > 0$ indicates an inductive circuit (voltage leads current); $\phi < 0$ indicates a capacitive circuit (current leads voltage).

## Derivation

Drive a series $RLC$ loop with complex voltage $\tilde{V} e^{j\omega t}$ and seek a steady-state current $\tilde{I} e^{j\omega t}$. Substituting into $L\,di/dt + R i + \frac{1}{C}\int i\,dt = v(t)$ turns $d/dt \to j\omega$ and $\int dt \to 1/(j\omega)$:
$$\left(j\omega L + R + \frac{1}{j\omega C}\right)\tilde{I} e^{j\omega t} = \tilde{V} e^{j\omega t}.$$
Using $1/j = -j$, the bracketed impedance is $Z = R + j(\omega L - 1/(\omega C))$, so $|\tilde{I}| = |\tilde{V}|/\sqrt{R^2 + (X_L - X_C)^2}$. Time-averaging instantaneous power $p(t) = V_0\cos(\omega t + \phi)\,I_0\cos(\omega t)$ over one period using $\cos A \cos B = \frac{1}{2}[\cos(A - B) + \cos(A + B)]$ eliminates the $2\omega t$ term and yields $P_{\text{avg}} = \frac{1}{2}V_0 I_0\cos\phi = V_{\text{rms}} I_{\text{rms}}\cos\phi$.

## Worked example

A series $RLC$ circuit with $R = 30\,\Omega$, $L = 0.10\text{ H}$ and $C = 50\,\mu\text{F}$ is driven by a $100\text{ V}$ (RMS) AC source at $\omega = 500\text{ rad/s}$. Find $X_L$, $X_C$, $|Z|$, $I_{\text{rms}}$ and average power $P_{\text{avg}}$.

1. Reactances:
$$X_L = \omega L = (500)(0.10) = 50\,\Omega, \qquad X_C = \frac{1}{\omega C} = \frac{1}{(500)(50 \times 10^{-6})} = \frac{1}{0.025} = 40\,\Omega.$$
2. Net reactance $X = X_L - X_C = 50 - 40 = +10\,\Omega$; impedance magnitude:
$$|Z| = \sqrt{30^2 + 10^2} = \sqrt{1000} \approx 31.62\,\Omega.$$
3. RMS current: $I_{\text{rms}} = V_{\text{rms}}/|Z| = 100 / 31.623 \approx 3.16\text{ A}$.
4. Average real power: $P_{\text{avg}} = I_{\text{rms}}^2 R = (100^2/1000)(30) = 10 \times 30 = 300\text{ W}$.
Unit check: $(\text{rad/s})\cdot\text{H} = \Omega$, $1/((\text{rad/s})\cdot\text{F}) = \Omega$ and $\text{A}^2\cdot\Omega = \text{W}$.

## Limiting cases and validity

- **DC limit ($\omega \to 0$):** $X_L \to 0$ (inductor becomes a short circuit) and $X_C \to \infty$ (capacitor becomes an open circuit), blocking steady current.
- **High-frequency limit ($\omega \to \infty$):** $X_L \to \infty$ (inductor blocks high-frequency signals) and $X_C \to 0$ (capacitor shorts them).
- **Linear steady-state regime:** Phasors apply only to linear time-invariant circuits after startup transients have died away, driven at a single frequency (multi-frequency signals require Fourier superposition).

### Common mistake

Adding resistor, inductor and capacitor impedances algebraically as $R + X_L + X_C$ instead of combining them as orthogonal complex components $\sqrt{R^2 + (X_L - X_C)^2}$. Another pitfall is computing average AC power as $V_{\text{rms}} I_{\text{rms}}$ without multiplying by the power factor $\cos\phi$.

## Related concepts

This lesson builds on RLC transient response and damping and Exponential form of complex numbers (Euler's formula). It provides the foundation for Mutual inductance and coupled transformers.
