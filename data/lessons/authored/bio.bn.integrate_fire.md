# Leaky integrate-and-fire neurons and firing rate

The leaky integrate-and-fire model idealizes a neuron as a leaky capacitor that integrates input current until membrane potential reaches a threshold, then resets. It ignores the detailed shape of an action potential but predicts firing rate as a function of constant input, membrane time constant and threshold. The model is widely used in computational neuroscience because it is analytically tractable and captures integrate-and-fire behavior.

## Model assumptions

Let $V(t)$ be membrane potential relative to rest and $V_{rest}=0$. The subthreshold dynamics are $\tau\frac{dV}{dt}=-V+RI$ where $\tau>0$ is membrane time constant, $R$ input resistance and $I$ input current. Define drive $V_{in}=RI$. When $V$ reaches threshold $V_{th}>0$ the neuron emits a spike and $V$ resets to 0, optionally after an absolute refractory period $t_{ref}\ge 0$ during which it cannot spike. With constant $I$ and $V_{in}>V_{th}$ firing is periodic; with $V_{in}\le V_{th}$ the neuron never reaches threshold. No adaptation, synaptic noise or action-potential waveform is included.

## Leaky integrate-and-fire equation

The membrane equation is $\tau\frac{dV}{dt}=-(V-V_{rest})+RI$. Setting $V_{rest}=0$ gives $\tau\frac{dV}{dt}=-V+V_{in}$ where $V_{in}=RI$. This is a first-order linear ODE with relaxation time $\tau$. If $V(0)=0$ and $V_{in}$ is constant, the solution is $V(t)=V_{in}(1-e^{-t/\tau})$. The voltage approaches $V_{in}$ asymptotically, so a spike occurs only if $V_{in}>V_{th}$. The membrane acts as a low-pass filter: rapid current fluctuations are smoothed over timescale $\tau$. The input resistance converts current in amperes or nanoamperes into a voltage drive $V_{in}$ in mV.

## Derivation

### Membrane charging and threshold crossing

At constant drive $V_{in}>V_{th}$ the time to first reach threshold from $V(0)=0$ solves $V_{th}=V_{in}(1-e^{-T/\tau})$. Rearranging gives $e^{-T/\tau}=1-\frac{V_{th}}{V_{in}}=\frac{V_{in}-V_{th}}{V_{in}}$, hence $T=\tau\ln\frac{V_{in}}{V_{in}-V_{th}}$. As $V_{in}$ approaches $V_{th}$ from above the logarithmic argument grows without bound and the interspike interval diverges. For large $V_{in}\gg V_{th}$ the logarithm is approximately $V_{th}/V_{in}$ so $T\approx \tau V_{th}/V_{in}$ and firing rate grows linearly with drive. During charging, the voltage after time $t$ is $V(t)=V_{in}(1-e^{-t/\tau})$, which is useful for subthreshold transient responses.

## Firing rate and refractory period

Without a refractory period the periodic firing rate is $f=1/T=\frac{1}{\tau\ln(V_{in}/(V_{in}-V_{th}))}$. With an absolute refractory period $t_{ref}$ after each reset, each cycle lasts $T+t_{ref}$ and $f=\frac{1}{T+t_{ref}}=\frac{1}{\tau\ln(V_{in}/(V_{in}-V_{th}))+t_{ref}}$. In Hz the rate is $1000/(T+t_{ref})$ when times are in milliseconds. The refractory period caps the maximum firing rate at $1/t_{ref}$ as $V_{in}\to\infty$ because $T\to 0$. Without $t_{ref}$ the model predicts unbounded firing rate for arbitrarily large input, which is one reason a refractory period is added.

## Worked example

Take $\tau=20$ ms, $V_{in}=30$ mV and $V_{th}=10$ mV. The threshold crossing time is $T=20\ln\frac{30}{30-10}=20\ln(1.5)\approx 20\cdot 0.4055=8.11$ ms. Without refractory period the rate is $1000/8.11\approx 123.3$ Hz. With an absolute refractory period of $t_{ref}=2$ ms the cycle is $8.11+2=10.11$ ms and the rate is $1000/10.11\approx 98.9$ Hz. If the drive is only $V_{in}=8$ mV below threshold 10 mV, the neuron never fires because the steady voltage $V(\infty)=8$ mV stays below threshold.

## Counterexample and limitations

The integrate-and-fire model does not generate an action potential waveform and cannot describe spike initiation mechanisms, sodium inactivation or afterhyperpolarization. It assumes the membrane is a single isopotential compartment and that input current is constant or slow relative to $\tau$. For oscillatory or noisy input the simple constant-drive firing rate formula does not apply. The threshold $V_{th}$ is imposed rather than arising from channel dynamics, so the model cannot predict how threshold changes with channel density. Finally, resetting instantaneously to rest ignores residual inactivation; a refractory period only crudely compensates.

### Common mistake

Students often forget to convert milliseconds to seconds when reporting rate in Hz; $1000/(T+t_{ref})$ is needed if $T$ and $t_{ref}$ are in ms. Another error is to use $V_{in}-V_{th}$ instead of $V_{th}$ in the denominator or to write $T=\tau\ln(V_{in}/V_{th})$ which is off near threshold. They may also think any positive input eventually causes firing; because of leak, firing requires $V_{in}>V_{th}$.

## Related concepts

This lesson builds on FitzHugh-Nagumo excitability and first-order linear ODEs. It leads to population rate models, synaptic integration and neural coding.
