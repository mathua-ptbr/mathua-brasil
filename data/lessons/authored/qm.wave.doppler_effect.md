# Acoustic and relativistic Doppler shifts

Motion of a wave source or detector shifts the observed frequency relative to the emitted frequency. For sound in a material medium such as air, the medium defines a preferred rest frame so source motion and observer motion produce distinct shifts. For electromagnetic waves in vacuum, no medium exists and Lorentz invariance dictates a single formula depending only on relative velocity $\beta = u/c$, including a transverse time-dilation shift absent in acoustics. Radar speed measurement, medical ultrasound and cosmological redshift spectroscopy all depend on these formulas.

## Acoustic Doppler shift with medium rest frame

Let $v$ be the medium sound speed, $v_o$ observer speed and $v_s$ source speed relative to the medium. Moving the source compresses wavefronts to $\lambda' = (v - v_s)/f_s$ while observer motion alters crest interception rate, giving $f_o = f_s (v \pm v_o)/(v \mp v_s)$. Upper signs correspond to motion bringing source and observer closer.

## Relativistic longitudinal Doppler shift

For light in vacuum with relative speed $u = \beta c$ ($0 \le \beta < 1$), time dilation slows the source clock by $\gamma = (1 - \beta^2)^{-1/2}$ while light-travel delay shifts arrival intervals by $1 \pm \beta$. Combining both gives $f_o = f_s\sqrt{(1 + \beta)/(1 - \beta)}$ for approach (blueshift) and $f_o = f_s\sqrt{(1 - \beta)/(1 + \beta)}$ for recession (redshift).

## Transverse Doppler shift and cosmological redshift

When a relativistic source moves perpendicular to the line of sight in the receiver frame, classical acoustics predicts zero shift while relativistic time dilation lowers frequency to $f_o = f_s/\gamma = f_s\sqrt{1 - \beta^2}$. Astronomers quantify longitudinal shifts by the dimensionless redshift $z = (\lambda_o - \lambda_s)/\lambda_s = \sqrt{(1 + \beta)/(1 - \beta)} - 1$.

## Definition

In a medium with speed $v > 0$ ($\mathrm{m/s}$, dimension $L T^{-1}$), source frequency $f_s$ ($\mathrm{Hz}$), source speed $v_s < v$ and observer speed $v_o$ along the line of sight yield $f_o = f_s(v + s_o v_o)/(v - s_s v_s)$, where $s_o = +1$ ($s_s = +1$) denotes motion toward the partner. For light in vacuum with recession $\beta = u/c \in (-1, 1)$:
$$f_o = f_s\sqrt{\frac{1 - \beta}{1 + \beta}}, \qquad f_{o,\perp} = f_s\sqrt{1 - \beta^2}, \qquad z = \frac{\lambda_o - \lambda_s}{\lambda_s}.$$

## Derivation

An approaching acoustic source emits crests every $T_s = 1/f_s$, compressing wavelength to $\lambda' = (v - v_s)T_s$. An approaching observer intercepts crests at speed $v + v_o$, yielding $f_o = (v + v_o)/\lambda' = f_s(v + v_o)/(v - v_s)$. For light from a receding source at $\beta c$, laboratory emission intervals dilate to $\gamma T_s$ and recession adds travel delay $\beta\gamma T_s$:
$$T_o = (1 + \beta)\gamma T_s = \sqrt{\frac{1 + \beta}{1 - \beta}}\,T_s \implies f_o = f_s\sqrt{\frac{1 - \beta}{1 + \beta}}.$$

## Worked example

1. Acoustic: a siren ($f_s = 680\,\mathrm{Hz}$) approaches a stationary listener at $v_s = 34\,\mathrm{m/s}$ in air ($v = 340\,\mathrm{m/s}$):
$$f_o = 680\cdot\frac{340}{340 - 34} = 680\cdot\frac{10}{9} \approx 755.56\,\mathrm{Hz}.$$
Unit check: $(\mathrm{m/s})/(\mathrm{m/s})$ is dimensionless, leaving $\mathrm{Hz}$.
2. Relativistic: a galaxy recedes at $\beta = 0.6$ emitting $f_s = 500\,\mathrm{THz}$:
$$f_o = 500\sqrt{\frac{1 - 0.6}{1 + 0.6}} = 500\sqrt{0.25} = 250\,\mathrm{THz}, \qquad z = \frac{f_s}{f_o} - 1 = 1.00.$$

## Limiting cases and validity

For $\beta \ll 1$, $\sqrt{(1 - \beta)/(1 + \beta)} = 1 - \beta + \frac{1}{2}\beta^2 + \dots$ matches the low-speed acoustic formula at first order while differing at $\mathcal{O}(\beta^2)$ via time dilation. In acoustics, $v_s \to v$ makes the denominator vanish and forms a nonlinear Mach shock cone. As $\beta \to 1$ in vacuum, $f_o \to 0$ (infinite redshift).

### Common mistake

Students often swap signs in the acoustic denominator or apply the acoustic formula $f_s/(1 - v/c)$ to light. Approaching motion always raises frequency (larger numerator, smaller denominator) while vacuum light always obeys the symmetric relativistic square-root law.

## Related concepts

This lesson builds on Traveling waves and the linear wave equation and Special relativity and Lorentz transformations.
