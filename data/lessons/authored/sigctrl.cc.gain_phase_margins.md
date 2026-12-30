# Gain margin, phase margin and robustness

Gain and phase margins measure how far a feedback loop is from the stability boundary at the gain and phase crossover frequencies. They summarize robustness to gain changes, time delays and model uncertainty. Positive margins are necessary indicators for typical stable loops, while delay margin converts phase margin into a time-delay tolerance.

## Definition

For an open-loop transfer function $L(s)$ with stable closed-loop behavior, the gain crossover frequency $\omega_{gc}$ satisfies $|L(j\omega_{gc})|=1$ and the phase crossover frequency $\omega_{pc}$ satisfies $\angle L(j\omega_{pc})=-180^\circ$ modulo $360^\circ$. The phase margin is $\mathrm{PM}=180^\circ+\angle L(j\omega_{gc})$ evaluated on the continuous branch of phase. The gain margin is $\mathrm{GM}=-20\log_{10}|L(j\omega_{pc})|$ in decibels. When phase margin is measured in radians, the delay margin is $\tau_{\max}=\mathrm{PM}_{\mathrm{rad}}/\omega_{gc}$. Positive gain and phase margins usually indicate that the nominal loop is stable and has room for modest gain increase or phase lag.

## Phase margin from crossover frequency

For $L(s)=K/[s(s+a)]$ with $a>0$, the phase at a gain crossover $\omega_c$ tuned by gain $K$ is $-90^\circ-\arctan(\omega_c/a)$. The phase margin is therefore $90^\circ-\arctan(\omega_c/a)$. Increasing the crossover frequency relative to the plant pole reduces the phase margin; at $\omega_c=a$ the phase margin is $45^\circ$.

## Gain margin from phase crossover magnitude

At the phase crossover frequency the loop phase is $-180^\circ$, so the feedback signal returns in phase with the error and any loop magnitude above one grows the oscillation. If the magnitude there is $m$ in linear units, the gain margin in dB is $-20\log_{10}m$. A magnitude of 0.25 gives 12.04 dB of gain margin; a magnitude of one gives zero decibels and marginal stability.

## Delay margin and phase robustness

A pure time delay adds phase lag $\omega T_d$ radians at frequency $\omega$. At the gain crossover, the loop loses stability when this added lag equals the existing phase margin in radians. Hence the maximum additional delay is $\tau_{\max}=\mathrm{PM}_{\mathrm{rad}}/\omega_{gc}$. Larger crossover frequency makes the same phase margin correspond to a shorter allowable delay, which is why fast high-bandwidth loops are often more delay-sensitive.

## Derivation

The closed-loop characteristic equation is $1+L(j\omega)=0$. Crossing the stability boundary occurs when $L(j\omega)=-1$, meaning magnitude one and phase $-180^\circ$. At the gain crossover $|L|=1$, the distance in phase to the $-180^\circ$ boundary is the phase margin $180^\circ+\angle L$. At the phase crossover, the amount of gain scaling needed to raise or lower $|L|$ to one is measured in decibels by $-20\log_{10}|L|$. A delay multiplies $L(j\omega)$ by $e^{-j\omega T_d}$, adding linear phase lag $\omega T_d$; equating this to the phase margin gives the delay margin.

## Worked example

For $L(s)=K/[s(s+4)]$ tuned so that the gain crossover is $\omega_c=4$ rad/s, the phase margin is $90^\circ-\arctan(4/4)=90^\circ-45^\circ=45.00^\circ$. If at phase crossover the loop magnitude is 25 percent of unity, the gain margin is $-20\log_{10}(0.25)=20\log_{10}4\approx12.04$ dB. With phase margin $30^\circ$ at $\omega_c=2$ rad/s, the delay margin is $(30\pi/180)/2=(\pi/6)/2\approx0.26$ s.

## Counterexample

Positive phase margin at the nominal crossover does not guarantee robustness to arbitrary delay. A loop with phase margin $30^\circ$ at $\omega_c=2$ rad/s is stable nominally, but a time delay longer than $\tau_{\max}\approx0.262$ s adds more than $30^\circ$ of phase lag at the crossover and drives the loop across the stability boundary. Margins measure finite neighborhood robustness, not immunity to large unmodeled delays or unmodeled resonances.

### Common mistake

Frequent errors include forgetting the minus sign in the gain margin definition, reporting the loop dB magnitude instead of its negative and adding a delay in milliseconds without converting to seconds. When computing phase margin, remember to unwrap the phase angle so it stays continuous across wrap points; otherwise a phase slightly below zero can be misread as nearly $360^\circ$.

## Related concepts

This lesson builds on Closed-loop feedback, sensitivity and disturbance rejection and Bode magnitude and phase asymptotes. It prepares Lead and lag frequency-domain compensators, PID control architecture and tuning tradeoffs and Time delays and right-half-plane zero limitations.
