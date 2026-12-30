# Resposta transitória e amortecimento em circuitos RLC

Adicionar um indutor $L$ a um circuito $RC$ em série introduz inércia eletromagnética: o indutor se opõe a variações bruscas de corrente, enquanto o capacitor se opõe a variações bruscas de tensão. A energia agora pode oscilar entre o campo elétrico do capacitor e o campo magnético do indutor, assim como a energia mecânica oscila entre uma mola e uma massa. A resistência $R$ desempenha exatamente o papel do atrito viscoso, dissipando energia por efeito Joule e dividindo a dinâmica transitória em três regimes distintos: subamortecido com oscilações, criticamente amortecido com o retorno não oscilatório mais rápido e superamortecido com decaimento lento.

## Frequência angular natural e período do LC sem amortecimento

Quando a resistência se anula ($R = 0$), o laço $LC$ ideal executa oscilação harmônica simples de carga e corrente na frequência angular natural
$$\omega_0 = \frac{1}{\sqrt{L C}}, \qquad f_0 = \frac{\omega_0}{2\pi} = \frac{1}{2\pi\sqrt{LC}}, \qquad T_0 = 2\pi\sqrt{LC}.$$
A energia elétrica máxima $\frac{1}{2}Q_0^2/C$ é igual à energia magnética máxima $\frac{1}{2}L I_0^2$, de modo que a corrente de pico é $I_0 = \omega_0 Q_0$.

## Resistência crítica e fator de amortecimento no RLC em série

Em um circuito $RLC$ em série, a taxa de decaimento é $\gamma = R/(2L)$ e o fator de amortecimento adimensional é $\zeta = \gamma/\omega_0 = \frac{R}{2}\sqrt{C/L}$. O amortecimento crítico ($\zeta = 1$, $\gamma = \omega_0$) ocorre na **resistência crítica**
$$R_c = 2\sqrt{\frac{L}{C}}.$$
- **Subamortecido ($R < R_c$, $\zeta < 1$):** decai enquanto oscila.
- **Criticamente amortecido ($R = R_c$, $\zeta = 1$):** retorna ao equilíbrio o mais rápido possível sem ultrapassá-lo.
- **Superamortecido ($R > R_c$, $\zeta > 1$):** decai monotonicamente como soma de duas exponenciais reais.

## Frequência de oscilação do RLC subamortecido

Quando $R < R_c$, a carga oscila com envoltória exponencialmente decrescente $e^{-\gamma t}$ na frequência angular amortecida deslocada
$$\omega_d = \sqrt{\omega_0^2 - \gamma^2} = \sqrt{\frac{1}{LC} - \left(\frac{R}{2L}\right)^2}.$$
O fator de qualidade $Q = \omega_0 / (2\gamma) = \frac{1}{R}\sqrt{L/C}$ mede quão aguda é a oscilação; circuitos com $Q$ alto completam muitos ciclos antes que a amplitude caia por um fator $1/e$.

## Definição

Em um laço $RLC$ em série, a indutância $L$ tem unidade SI henry ($\text{H} = \text{V}\cdot\text{s/A} = \Omega\cdot\text{s}$), a capacitância $C$ tem unidade farad ($\text{F} = \text{s}/\Omega$) e a resistência $R$ tem unidade ohm ($\Omega$). Portanto, $\sqrt{LC}$ tem unidade $\text{s}$, $\omega_0 = 1/\sqrt{LC}$ e $\gamma = R/(2L)$ têm ambos unidade $\text{rad/s}$ (ou $\text{s}^{-1}$, dimensão $\text{T}^{-1}$); $\sqrt{L/C}$ tem unidade $\Omega$. A convenção de sinais ao longo do laço sem fonte estabelece $V_L + V_R + V_C = 0$ com $I = dq/dt$.

## Dedução

Aplique a lei das malhas de Kirchhoff a um circuito $RLC$ em série sem fonte, com carga no capacitor $q(t)$ e corrente $I = \dot{q}$:
$$L \frac{d^2 q}{dt^2} + R \frac{dq}{dt} + \frac{1}{C} q = 0 \implies \ddot{q} + 2\gamma\dot{q} + \omega_0^2 q = 0,$$
em que $\gamma = R/(2L)$ e $\omega_0 = 1/\sqrt{LC}$. Substituindo a proposta exponencial $q(t) = A e^{st}$, obtém-se a equação característica quadrática $s^2 + 2\gamma s + \omega_0^2 = 0$, cujas raízes são
$$s_\pm = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}.$$
O discriminante se anula quando $\gamma = \omega_0$, isto é, $R/(2L) = 1/\sqrt{LC} \implies R_c = 2\sqrt{L/C}$. Para $R < R_c$, as raízes são complexas conjugadas $s_\pm = -\gamma \pm i\omega_d$ com $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$, resultando em $q(t) = A e^{-\gamma t}\cos(\omega_d t + \phi)$.

## Exemplo resolvido

Um circuito $RLC$ em série tem $L = 25\text{ mH} = 0,025\text{ H}$, $C = 10\,\mu\text{F} = 1,0 \times 10^{-5}\text{ F}$ e $R = 60\,\Omega$. Determine a frequência angular sem amortecimento $\omega_0$, a resistência crítica $R_c$ e a frequência angular amortecida $\omega_d$.

1. Frequência angular natural:
$$\omega_0 = \frac{1}{\sqrt{LC}} = \frac{1}{\sqrt{(0,025)(1,0 \times 10^{-5})}} = \frac{1}{\sqrt{2,5 \times 10^{-7}}} = 2000\text{ rad/s}.$$
2. Resistência crítica:
$$R_c = 2\sqrt{\frac{L}{C}} = 2\sqrt{\frac{0,025}{1,0 \times 10^{-5}}} = 2\sqrt{2500} = 100\,\Omega.$$
Como $R = 60\,\Omega < 100\,\Omega$, o circuito é subamortecido.
3. Taxa de amortecimento $\gamma = R/(2L) = 60/(0,050) = 1200\text{ s}^{-1}$, logo
$$\omega_d = \sqrt{2000^2 - 1200^2} = \sqrt{4 \times 10^6 - 1,44 \times 10^6} = \sqrt{2,56 \times 10^6} = 1600\text{ rad/s}.$$
Verificação de unidades: $\sqrt{\text{H/F}} = \sqrt{(\Omega\cdot\text{s})/(\text{s}/\Omega)} = \Omega$, e $1/\sqrt{\text{H}\cdot\text{F}} = \text{s}^{-1}$.

## Casos limites e validade

- **Limite sem amortecimento ($R \to 0$):** $\gamma \to 0$, $Q \to \infty$ e $\omega_d \to \omega_0$, resultando em oscilação harmônica perpétua.
- **Limite de amortecimento alto ($R \gg R_c$):** As duas taxas de decaimento reais se separam em um modo indutivo rápido ($s_- \approx -R/L$) e um modo capacitivo lento ($s_+ \approx -1/(RC)$), recuperando a descarga $RC$ padrão.
- **Efeitos parasitas:** Indutores reais apresentam resistência de enrolamento e capacitância entre espiras, limitando o $Q$ alcançável e criando autorressonância em altas frequências.

### Erro comum

Confundir a frequência linear $f_0 = \omega_0/(2\pi)$ (em $\text{Hz}$) com a frequência angular $\omega_0 = 1/\sqrt{LC}$ (em $\text{rad/s}$), ou escrever $\gamma = R/L$ em vez de $\gamma = R/(2L)$, o que omite o fator 2 em $R_c = 2\sqrt{L/C}$.

## Conceitos relacionados

Esta aula se apoia em transitórios de carga e descarga do RC e em osciladores harmônicos amortecidos. Ela fornece a base para Fasores e impedância complexa em CA.
