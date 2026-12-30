# Quanta of light and the photoelectric effect

When ultraviolet light strikes a clean metal surface in vacuum, electrons eject instantaneously even at faint intensity provided the optical frequency exceeds a sharp metal-dependent threshold $f_0$. Classical electrodynamics predicted that any frequency would eventually eject electrons after an accumulation delay and that brighter light would yield faster electrons. In 1905 Einstein resolved every anomaly by proposing that electromagnetic radiation delivers energy in discrete quanta (photons) of energy $E = hf$, confirmed quantitatively by Millikan's 1916 stopping-potential measurements.

## Photon energy and frequency-wavelength conversion

Each photon of frequency $f$ and vacuum wavelength $\lambda = c/f$ carries energy $E = hf = hc/\lambda$, where $h = 6.626 \times 10^{-34}\,\mathrm{J\cdot s}$ and $hc \approx 1240\,\mathrm{eV\cdot nm}$. Raising beam intensity at fixed $\lambda$ multiplies photon flux (photons per second) without altering individual photon energy.

## Work function and threshold frequency

Conduction electrons at the Fermi level sit below vacuum by the work function $\phi$ ($2\text{--}5\,\mathrm{eV}$). Single-photon emission occurs iff $hf \ge \phi$, defining threshold frequency $f_0 = \phi/h$ and cutoff wavelength $\lambda_0 = hc/\phi$. Below $f_0$, no single-photon emission occurs regardless of intensity.

## Stopping potential and maximum kinetic energy

Surface electrons suffering no collisions leave with maximum kinetic energy $K_{\max} = hf - \phi$. The retarding voltage $V_0$ that stops the fastest electrons obeys $e V_0 = K_{\max} = hf - \phi$, giving a straight line of universal slope $h/e$ and intercept $-\phi/e$.

## Definition

With $h = 6.626 \times 10^{-34}\,\mathrm{J\cdot s}$ ($4.136 \times 10^{-15}\,\mathrm{eV\cdot s}$), $e = 1.602 \times 10^{-19}\,\mathrm{C}$ and $c = 3.00 \times 10^8\,\mathrm{m/s}$, a photon of frequency $f$ ($\mathrm{Hz}$) and wavelength $\lambda$ ($\mathrm{m}$) has energy $E = hf = hc/\lambda$ ($\mathrm{J}$ or $\mathrm{eV}$, dimension $M L^2 T^{-2}$). For work function $\phi > 0$ ($\mathrm{eV}$) and stopping potential $V_0 \ge 0$ ($\mathrm{V}$):
$$f_0 = \frac{\phi}{h}, \qquad \lambda_0 = \frac{hc}{\phi}, \qquad K_{\max} = e V_0 = hf - \phi \quad (hf \ge \phi).$$

## Derivation

An electron bound inside the metal by $W \ge \phi$ ($W = \phi$ at the Fermi level) absorbs one photon of energy $hf$, leaving with $K = hf - W \le hf - \phi = K_{\max}$. Halting the fastest electron with retarding voltage $-V_0$ sets $K_{\max} - eV_0 = 0$, giving $V_0(f) = (h/e)f - \phi/e$ with universal slope $h/e$ independent of intensity.

## Worked example

Light of wavelength $\lambda = 310\,\mathrm{nm}$ illuminates sodium ($\phi = 2.28\,\mathrm{eV}$). Using $hc = 1240\,\mathrm{eV\cdot nm}$, find $E$, $K_{\max}$ and $V_0$.

1. Photon energy: $E = 1240/310 = 4.00\,\mathrm{eV}$. Unit check: $(\mathrm{eV\cdot nm})/\mathrm{nm} = \mathrm{eV}$.
2. Since $4.00\,\mathrm{eV} > 2.28\,\mathrm{eV}$, $K_{\max} = 4.00 - 2.28 = 1.72\,\mathrm{eV}$.
3. Stopping potential: $V_0 = K_{\max}/e = 1.72\,\mathrm{V}$.

## Limiting cases and validity

As $f \to f_0^+$, $K_{\max} \to 0$ and $V_0 \to 0$. In the low-frequency high-intensity classical limit ($hf \ll \phi$), single-photon ejection stops though intense laser pulses can still drive multiphoton ionization ($n hf \ge \phi$). At X-ray and gamma-ray energies ($hf \gg \phi$), photon recoil momentum matters and Compton scattering dominates over photoelectric absorption.

### Common mistake

Learners often compute a negative $V_0$ when $hf < \phi$ or claim doubling intensity doubles $K_{\max}$. Below threshold ($hf < \phi$), zero electrons are emitted; above threshold, doubling intensity doubles photocurrent while $V_0$ stays fixed.

## Related concepts

This lesson builds on Photon gas and Planck blackbody radiation and Conservation of mechanical energy and turning points. It leads directly to Compton scattering and photon momentum.
