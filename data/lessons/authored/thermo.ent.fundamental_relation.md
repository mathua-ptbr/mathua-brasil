# Fundamental thermodynamic identity

Combining the first law and the second law into one differential equation eliminates path-dependent quantities $\delta Q$ and $\delta W$ completely, leaving a pure relation among state functions alone. The resulting fundamental thermodynamic identity $dU = T\,dS - P\,dV + \mu\,dN$ encodes the entire equilibrium thermodynamics of a simple substance in a single surface $U(S, V, N)$ whose slopes give temperature, pressure and chemical potential.

## Differential energy change from T dS - P dV

For a closed simple compressible system with fixed particle number, the fundamental identity reads
$$dU = T\,dS - P\,dV.$$
Although derived using reversible substitutions $\delta Q_{\text{rev}} = T\,dS$ and $\delta W_{\text{rev}} = P\,dV$, every variable in $dU = T\,dS - P\,dV$ is a state function, so the differential relation holds between *any* two neighboring equilibrium states regardless of whether the actual path between them is reversible or irreversible.

## Partial derivatives for temperature and pressure

Viewing internal energy as a function of its natural variables $U = U(S, V)$ identifies the intensive conjugates directly as partial derivatives:
$$T = \left(\frac{\partial U}{\partial S}\right)_V, \qquad P = -\left(\frac{\partial U}{\partial V}\right)_S.$$
Rearranging for $dS = \frac{1}{T}dU + \frac{P}{T}dV$ gives the equivalent entropy representation:
$$\frac{1}{T} = \left(\frac{\partial S}{\partial U}\right)_V, \qquad \frac{P}{T} = \left(\frac{\partial S}{\partial V}\right)_U.$$

## Combining first and second laws for open systems

When particle number $N$ (or mole number $n$) can vary, adding chemical work yields the full fundamental relation
$$dU = T\,dS - P\,dV + \mu\,dN, \qquad \mu = \left(\frac{\partial U}{\partial N}\right)_{S,V} = -T\left(\frac{\partial S}{\partial N}\right)_{U,V}.$$

## Definition

The **fundamental thermodynamic identity** is $dU = T\,dS - P\,dV + \mu\,dN$, where $U$ ($\text{J}$), $S$ ($\text{J/K}$), $V$ ($\text{m}^3$) and $N$ (dimensionless count or moles) are extensive state variables, while $T$ ($\text{K}$), $P$ ($\text{Pa}$) and $\mu$ ($\text{J}$ per particle or $\text{J/mol}$) are intensive conjugates. Sign convention: $dU = \delta Q - \delta W$ with $\delta W = P\,dV$.

## Derivation

For an infinitesimal reversible process of a closed hydrostatic system, the first law states $dU = \delta Q_{\text{rev}} - \delta W_{\text{rev}}$. By Clausius's theorem, $\delta Q_{\text{rev}} = T\,dS$ and for quasistatic mechanical boundary work, $\delta W_{\text{rev}} = P\,dV$. Substituting both yields $dU = T\,dS - P\,dV$. Because $U$, $S$ and $V$ are state functions, the exact differential of $U(S, V)$ is $dU = (\partial U/\partial S)_V\,dS + (\partial U/\partial V)_S\,dV$. Comparing coefficients term by term establishes $T = (\partial U/\partial S)_V$ and $-P = (\partial U/\partial V)_S$. Including particle exchange adds $(\partial U/\partial N)_{S,V}\,dN \equiv \mu\,dN$.

## Worked example

A monatomic ideal gas satisfies the entropy fundamental relation $S(U, V) = n C_V \ln(U/U_0) + n R \ln(V/V_0) + S_0$ with $C_V = \frac{3}{2}R$. Use the partial derivatives of $S(U, V)$ to recover $U(T)$ and $PV = nRT$ and evaluate $\Delta U$ for a small shift $\Delta S = 4.0\text{ J/K}$ and $\Delta V = 0.005\text{ m}^3$ around $T = 350\text{ K}$ and $P = 120\text{ kPa}$.

Differentiating $S(U, V)$ gives
$$\frac{1}{T} = \left(\frac{\partial S}{\partial U}\right)_V = \frac{n C_V}{U} \implies U = n C_V T = \frac{3}{2}nRT,$$
$$\frac{P}{T} = \left(\frac{\partial S}{\partial V}\right)_U = \frac{nR}{V} \implies PV = nRT.$$
For the small state shift:
$$\Delta U \approx T\Delta S - P\Delta V = (350\text{ K})(4.0\text{ J/K}) - (1.20 \times 10^5\text{ Pa})(0.005\text{ m}^3) = 1400\text{ J} - 600\text{ J} = 800\text{ J}.$$
Dimensional check: $\text{K}\cdot(\text{J/K}) = \text{J}$ and $\text{Pa}\cdot\text{m}^3 = \text{J}$.

## Limiting cases and validity

At constant entropy ($dS = 0$, reversible adiabatic), $dU = -P\,dV$, recovering mechanical work from internal energy. At constant volume ($dV = 0$, closed system), $dU = T\,dS$, matching isochoric heating. If additional work modes exist — such as magnetic magnetization ($B\,dM$), surface tension ($\gamma\,dA$) or electrical polarization ($\mathbf{E}\cdot d\mathbf{p}$) — corresponding conjugate pairs must be appended to $dU$.

### Common mistake

Assuming that $dU = T\,dS - P\,dV$ fails for irreversible processes confuses $\delta Q$ with $T\,dS$ and $\delta W$ with $P\,dV$. In an irreversible step $\delta Q < T\,dS$ and $\delta W < P\,dV$, yet the excess terms cancel identically so that $dU = \delta Q - \delta W = T\,dS - P\,dV$ remains exact between equilibrium states.

## Related concepts

This lesson builds on Clausius inequality and thermodynamic entropy and Heat, internal energy and the first law. It is the central bridge to Maximum entropy and minimum energy principles and Helmholtz free energy and constant-T equilibrium.
