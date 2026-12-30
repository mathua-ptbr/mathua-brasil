# Compressible gas dynamics and sound speed

When flow speeds approach a substantial fraction of the speed of sound, density changes cannot be neglected and the fluid must be treated as compressible. For an ideal gas undergoing reversible adiabatic changes, the isentropic relations connect pressure, density and temperature, and the speed of sound follows from the isentropic bulk modulus. Stagnation temperature and pressure quantify how much enthalpy and pressure are converted when a moving gas is brought to rest isentropically, forming the basis for nozzle, diffuser and aerodynamic analysis.

## Speed of sound in an ideal gas

Small pressure disturbances in an ideal gas travel at the local sound speed
$$c = \sqrt{\gamma R T},$$
where $\gamma$ is the ratio of specific heats, $R$ the specific gas constant and $T$ absolute temperature. For air at $T = 300\text{ K}$ with $\gamma = 1.4$ and $R = 287\text{ J/(kg K)}$, $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$. Standard atmosphere near sea level gives about $343\text{ m/s}$ at $15\,^\circ\text{C}$, close to this 300 K estimate. The speed is independent of pressure and density because their effects cancel in the isentropic derivative $c^2 = (\partial p/\partial\rho)_s = \gamma p/\rho = \gamma RT$.

## Isentropic stagnation temperature

Bringing a steady gas stream to rest adiabatically and reversibly raises its temperature according to
$$T_0 = T\left(1 + \frac{\gamma - 1}{2}M^2\right).$$
For air at $T = 300\text{ K}$, $M = 0.60$ and $\gamma = 1.4$, the factor is $1 + 0.2(0.36) = 1.072$, so $T_0 = 300(1.072) = 321.60\text{ K}$. Stagnation temperature is the temperature measured at a point where velocity is brought to zero without heat transfer or shaft work; it represents total enthalpy divided by specific heat. At Mach 0.3 the rise is only about $1.8\%$, while at Mach 2 it is $80\%$, which is why high-speed aircraft skin and engine inlets experience significant aerodynamic heating.

## Isentropic stagnation pressure

If the deceleration to stagnation is also isentropic, pressure rises according to
$$p_0 = p\left(1 + \frac{\gamma - 1}{2}M^2\right)^{\gamma/(\gamma-1)}.$$
With air at $p = 100\text{ kPa}$, $M = 0.60$ and $\gamma = 1.4$, the bracket is 1.072 and the exponent is 3.5, giving $p_0 = 100(1.072)^{3.5} = 127.55\text{ kPa}$. Stagnation pressure is a measure of total pressure available in an isentropic deceleration. In a real adiabatic deceleration the stagnation temperature is conserved, but viscous dissipation and shocks reduce stagnation pressure, so stagnation-pressure loss is used to quantify irreversibility in ducts and engine components.

## Definitions and governing equations

For a calorically perfect ideal gas, the equation of state is $p = \rho R T$ and internal energy is $e = c_v T$ with $c_v = R/(\gamma-1)$ and $c_p = \gamma R/(\gamma-1)$. An isentropic process satisfies $ds = c_p\,dT/T - R\,dp/p = 0$, which integrates to $p/\rho^\gamma = \text{constant}$ and $T/\rho^{\gamma-1} = \text{constant}$. The speed of sound is defined as $c^2 = (\partial p/\partial \rho)_s$ because acoustic disturbances propagate isentropically to leading order. Differentiating $p = K\rho^\gamma$ at constant entropy gives $dp/d\rho = \gamma p/\rho = \gamma RT$. For steady adiabatic flow with no shaft work, the energy equation states that total enthalpy $h + \frac{1}{2}u^2 = h_0$ is constant. With $h = c_p T$ and Mach number $M = u/c = u/\sqrt{\gamma RT}$, divide by $c_p T$: $T_0/T = 1 + u^2/(2c_p T) = 1 + (\gamma R T M^2)/(2 c_p T) = 1 + \frac{\gamma-1}{2}M^2$. If the flow is brought to rest isentropically, the isentropic relation $p_0/p = (T_0/T)^{\gamma/(\gamma-1)}$ yields the stagnation pressure formula. Stagnation density follows similarly as $\rho_0/\rho = (T_0/T)^{1/(\gamma-1)}$. Across a normal shock the flow is adiabatic so $T_0$ is constant, but entropy rises so $p_0$ decreases; stagnation pressure loss across a shock is a standard measure of shock strength.

## Derivation

Start with the isentropic relation in differential form $dp = c^2 d\rho$ with $c^2 = (\partial p/\partial \rho)_s$. For an ideal gas at constant entropy, $p = K\rho^\gamma$, so $dp/d\rho = \gamma K\rho^{\gamma-1} = \gamma p/\rho$. Substituting $p = \rho RT$ gives $c^2 = \gamma RT$. For stagnation temperature, take the steady energy equation along a streamline with no heat or work: $c_p T + \frac{1}{2}u^2 = c_p T_0$. Divide by $c_p T$ and write $u^2 = M^2 c^2 = M^2\gamma RT$; then $u^2/(2c_p T) = M^2\gamma R/(2c_p) = M^2(\gamma-1)/2$ because $c_p = \gamma R/(\gamma-1)$. This yields $T_0/T = 1 + (\gamma-1)M^2/2$. For isentropic stagnation, raise temperature ratio to the power $\gamma/(\gamma-1)$ using $p \propto T^{\gamma/(\gamma-1)}$ to obtain $p_0/p$. Numerically for $M = 0.6$ and $\gamma = 1.4$, the bracket is 1.072; $1.072^{3.5} = 1.2755$, giving $p_0 = 127.55\text{ kPa}$ from $100\text{ kPa}$.

## Worked example

Air has $\gamma = 1.4$ and $R = 287\text{ J/(kg K)}$. Find the sound speed at $300\text{ K}$. For $M = 0.60$ and static $T = 300\text{ K}$, $p = 100\text{ kPa}$, find stagnation temperature and stagnation pressure.
1. Sound speed: $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$.
2. Temperature ratio: $T_0/T = 1 + 0.2(0.6)^2 = 1.072$, so $T_0 = 321.60\text{ K}$.
3. Pressure ratio: $p_0/p = 1.072^{3.5} = 1.2755$, so $p_0 = 127.55\text{ kPa}$.
4. Flow speed check: $U = M c = 0.6(347.19) = 208.31\text{ m/s}$.
The temperature rise is 21.6 K, corresponding to kinetic energy per unit mass $\frac{1}{2}U^2$ converted into enthalpy.

## Counterexample

A student applies incompressible Bernoulli $p + \frac{1}{2}\rho U^2 = p_0$ at Mach 0.8 in air and predicts stagnation pressure rise from $100\text{ kPa}$ to about $100 + \frac{1}{2}(1.2)(278)^2 \approx 146\text{{ kPa}}$. In reality the gas compresses, heats substantially and the isentropic stagnation pressure is about $152\text{{ kPa}}$; more importantly density is not constant, so incompressible Bernoulli underestimates temperature and misses density variation in a nozzle. At Mach 2 the error becomes large: incompressible formula predicts pressure rise without limit while actual $p_0/p = (1+0.5(2)^2)^{3.5} = 7.824$ and temperature ratio 3. Using incompressible relations for high subsonic and supersonic flow is the counterexample.

## Common mistake

Using temperature in degrees Celsius in $c = \sqrt{\gamma RT}$ or in the Mach number formula gives meaningless or non-positive results; $T$ must be absolute kelvin. Confusing the exponent $\gamma/(\gamma-1)$ with $(\gamma-1)/\gamma$ swaps temperature and pressure relations. Dropping the factor of $\frac{1}{2}$ in $(\gamma-1)M^2/2$ doubles the predicted stagnation temperature rise. Finally, assuming stagnation pressure is conserved through a normal shock misses the entropy rise that lowers total pressure even though stagnation temperature stays constant.

## Related concepts

This lesson builds on Euler equations and Adiabatic processes and polytropic relations. It provides the foundation for normal shocks, compressible nozzle flow and aerodynamic heating.
