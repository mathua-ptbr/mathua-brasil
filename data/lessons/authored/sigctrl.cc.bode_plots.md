# Bode magnitude and phase asymptotes

Bode plots display logarithmic magnitude and phase of a frequency response on linear frequency or log-frequency axes. Straight-line asymptotes and corner frequencies give quick estimates and reveal filter order and stability margins. Exact first-order formulas provide the correction factors near each corner.

## Definition

For a transfer function $H(s)$, the Bode magnitude is $|H(j\omega)|$ expressed in decibels as $20\log_{10}|H(j\omega)|$ and the Bode phase is $\arg H(j\omega)$ in degrees, both plotted against $\omega$ on a logarithmic axis. A real pole factor $(1+s/\omega_c)^{-1}$ contributes 0 dB asymptotically below $\omega_c$ and $-20$ dB per decade above it, with exact magnitude $1/\sqrt{1+(\omega/\omega_c)^2}$ and phase $-\arctan(\omega/\omega_c)$. A zero contributes the reciprocal magnitude factor and positive phase. A constant gain $K$ contributes $20\log_{10}K$ dB over all frequencies.

## First-order exact magnitude in decibels

For $H(s)=K/(1+s/\omega_c)$ the exact magnitude at $\omega=r\omega_c$ is $K/\sqrt{1+r^2}$. Converting to decibels gives $20\log_{10}K-10\log_{10}(1+r^2)$. At $r=1$ this is 3.01 dB below the low-frequency level, and at $r=2$ the factor is $1/\sqrt5\approx0.4472$, which is about 6.99 dB below the DC value.

## Straight-line high-frequency asymptote

For $r\ge1$ the straight-line asymptote replaces $1/\sqrt{1+r^2}$ by $1/r$. In decibels the asymptotic magnitude is $20\log_{10}(K/r)$. At the corner $r=1$ the asymptote predicts 0 dB correction relative to DC while the exact response is 3.01 dB lower. At $r=4$ the asymptote is within about 0.26 dB of exact because the denominator term dominates 1.

## Phase transition at the corner

The phase of a real pole factor is $-\arctan(\omega/\omega_c)$. At the corner frequency it equals $-45^\circ$; one decade below it is about $-5.7^\circ$ and one decade above it is about $-84.3^\circ$. The transition from $0^\circ$ to $-90^\circ$ is spread over roughly two decades, so straight-line phase sketches should connect these points rather than jump abruptly at the corner.

## Derivation

Write the frequency response in polar form $H(j\omega)=|H|e^{j\phi}$. For a product of factors, the log magnitude adds: $20\log_{10}|H_1H_2|=20\log_{10}|H_1|+20\log_{10}|H_2|$ and phases add. For a single real pole, $|1+j\omega/\omega_c|=\sqrt{1+(\omega/\omega_c)^2}$ and $\arg(1+j\omega/\omega_c)=\arctan(\omega/\omega_c)$, so the inverse factor has the negative of that phase. Taking the logarithm converts the product formula into additive asymptote slopes and makes corner frequencies visible as breaks in slope.

## Worked example

For $H(s)=20/(1+s/\omega_c)$ at $\omega=2\omega_c$, exact magnitude is $20/\sqrt{1+4}=20/\sqrt5\approx8.944$, giving $20\log_{10}(8.944)\approx19.03$ dB. At $\omega=4\omega_c$ the high-frequency asymptote gives $20/4=5$, corresponding to $20\log_{10}5\approx13.98$ dB. For a corner frequency $f_c=10$ Hz, the phase at $f=10$ Hz is $-\arctan(1)=-45.00^\circ$.

## Counterexample

Using the asymptotic magnitude at the corner frequency as if it were exact predicts the same dB value as at DC, but the true response at $\omega=\omega_c$ is $1/\sqrt2$ times the DC value, a drop of $20\log_{10}\sqrt2\approx3.01$ dB. For a cascade of several coincident poles the error at the corner grows accordingly, so corner-frequency estimates must include the 3.01 dB per pole correction for accurate gain-margin readings.

### Common mistake

The usual errors are to treat the frequency axis as linear, to add slopes in the wrong direction for poles versus zeros and to forget the factor 20 rather than 10 for magnitude decibels. Another is to apply an asymptotic corner value without the 3 dB correction and to confuse a phase lead from a left-half-plane zero with the phase lag from a right-half-plane zero.

## Related concepts

This lesson builds on Poles, zeros and geometric frequency response. It prepares Gain margin, phase margin and robustness, Arg and phase plots for Nyquist stability and Lead and lag frequency-domain compensators.
