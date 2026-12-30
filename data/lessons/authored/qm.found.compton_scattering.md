# Compton scattering and photon momentum

While the photoelectric effect showed that light transfers energy in discrete quanta, Arthur Compton's 1923 X-ray scattering experiment proved that each photon also carries definite relativistic momentum $p = E/c = h/\lambda$. Classical Thomson scattering predicts re-radiated waves at the exact incident wavelength at all angles. Compton instead measured a second X-ray peak shifted to longer wavelength solely as a function of scattering angle $\theta$, matching a relativistic elastic collision between one photon and a nearly free electron.

## Photon momentum and Compton wavelength

A massless photon obeys $E = pc$, fixing its momentum magnitude at $p = hf/c = h/\lambda$. The characteristic length scale is the electron Compton wavelength $\lambda_C = h/(m_e c) \approx 2.426\,\mathrm{pm}$, the wavelength of a photon whose energy equals $m_e c^2 = 511\,\mathrm{keV}$.

## Compton wavelength shift formula

Scattering a photon of wavelength $\lambda$ by angle $\theta$ off a stationary free electron yields $\Delta\lambda = \lambda' - \lambda = \lambda_C(1 - \cos\theta)$. The shift is independent of incident $\lambda$ and peaks at $2\lambda_C \approx 4.853\,\mathrm{pm}$ for backscattering ($\theta = 180^\circ$).

## Scattered photon energy and electron recoil

Converting $\lambda'$ to energy gives $E' = E / [1 + (E/(m_e c^2))(1 - \cos\theta)]$. Energy conservation fixes the recoiling electron's kinetic energy at $K_e = E - E'$, peaking at the Compton edge ($\theta = 180^\circ$).

## Definition

For an incident photon of wavelength $\lambda > 0$ ($\mathrm{m}$, dimension $L$), energy $E = hc/\lambda$ ($\mathrm{keV}$) and momentum $p = h/\lambda$ ($\mathrm{kg\cdot m/s}$) scattering at angle $\theta \in [0, \pi]$ off a free electron ($m_e c^2 = 511\,\mathrm{keV}$, $\lambda_C = h/(m_e c) = 2.4263\,\mathrm{pm}$):
$$\Delta\lambda = \lambda' - \lambda = \lambda_C(1 - \cos\theta), \qquad E' = \frac{E}{1 + \frac{E}{m_e c^2}(1 - \cos\theta)}, \qquad K_e = E - E'.$$

## Derivation

Write four-momenta $P_\gamma = (E/c, \mathbf{p})$, $P_\gamma' = (E'/c, \mathbf{p}')$ with $\mathbf{p}\cdot\mathbf{p}' = pp'\cos\theta$ and $P_e = (m_e c, \mathbf{0})$. Squaring four-momentum conservation $P_e' = P_\gamma + P_e - P_\gamma'$ via $P_e'^2 = P_e^2 = m_e^2 c^2$ and $P_\gamma^2 = P_\gamma'^2 = 0$ yields
$$0 = 2 P_\gamma\cdot P_e - 2 P_\gamma'\cdot P_e - 2 P_\gamma\cdot P_\gamma' \implies m_e(E - E') = \frac{E E'}{c^2}(1 - \cos\theta).$$
Dividing by $m_e E E'/(hc)$ and substituting $\lambda = hc/E$ gives $\lambda' - \lambda = \frac{h}{m_e c}(1 - \cos\theta)$.

## Worked example

An X-ray photon ($\lambda = 20.0\,\mathrm{pm}$) scatters at $\theta = 60^\circ$ off a stationary free electron. Using $\lambda_C = 2.43\,\mathrm{pm}$ and $hc = 1240\,\mathrm{keV\cdot pm}$, find $\Delta\lambda$, $\lambda'$ and $K_e$.

1. Shift ($\cos 60^\circ = 0.5$): $\Delta\lambda = 2.43(1 - 0.5) = 1.215\,\mathrm{pm}$. Unit check: dimensionless $(1 - \cos\theta)$ times $\mathrm{pm}$ gives $\mathrm{pm}$.
2. Scattered wavelength: $\lambda' = 20.0 + 1.215 = 21.215\,\mathrm{pm}$.
3. Electron recoil: $E = 1240/20.0 = 62.00\,\mathrm{keV}$ and $E' = 1240/21.215 \approx 58.45\,\mathrm{keV}$, so $K_e = 62.00 - 58.45 = 3.55\,\mathrm{keV}$.

## Limiting cases and validity

For visible light ($E \ll m_e c^2$, $\lambda \gg \lambda_C$), $\Delta\lambda/\lambda \ll 1$ recovers classical elastic Thomson scattering ($\lambda' \approx \lambda$). At $\theta \to 0$, $\Delta\lambda \to 0$. If the photon energy is comparable to atomic binding energy, tightly bound inner electrons recoil with the full atomic mass $M \gg m_e$, producing an unshifted peak ($\Delta\lambda \propto h/(Mc) \approx 0$).

### Common mistake

Students sometimes use nonrelativistic kinetic energy $p_e^2/(2m_e)$ in the derivation or set $1 - \cos 180^\circ = 1$ instead of 2. Maximum shift occurs at $\theta = 180^\circ$ with $\Delta\lambda_{\max} = 2\lambda_C$.

## Related concepts

This lesson builds on Quanta of light and the photoelectric effect and Relativistic energy and four-momentum. It leads directly to de Broglie matter waves and electron diffraction.
