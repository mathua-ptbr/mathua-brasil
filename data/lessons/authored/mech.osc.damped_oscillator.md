# Osciladores harmônicos amortecidos

Amortecedores reais de automóveis, cordas musicais e ponteiros de galvanômetro nunca oscilam para sempre: o arrasto viscoso do fluido ou o atrito interno removem continuamente a energia mecânica, fazendo com que a amplitude decaia em direção ao equilíbrio. Dependendo da competição entre a taxa de amortecimento e a frequência natural da mola, o sistema exibe três comportamentos qualitativamente distintos — decaimento subamortecido oscilatório, amortecimento crítico extremamente rápido (retorno não oscilatório mais veloz) ou fluência superamortecida lenta.

## Definição

Uma massa $m > 0$ ($\text{kg}$) presa a uma mola de rigidez $k > 0$ ($\text{N/m}$) e a um amortecedor viscoso linear $b \ge 0$ ($\text{kg/s}$) obedece a
$$m\ddot{x} + b\dot{x} + kx = 0 \iff \ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = 0,$$
onde a frequência natural é $\omega_0 = \sqrt{k/m}$ ($\text{rad/s}$), a taxa de amortecimento é $\gamma = b/(2m)$ ($\text{s}^{-1}$, dimensão $[T]^{-1}$) e a razão de amortecimento adimensional é $\zeta = \gamma/\omega_0 = b/(2\sqrt{km})$.

## Três regimes de amortecimento e amortecimento crítico

O polinômio característico $r^2 + 2\gamma r + \omega_0^2 = 0$ tem raízes $r = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}$, separando três regimes:
- Subamortecido ($\gamma < \omega_0$, $\zeta < 1$): oscila com frequência deslocada $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$ dentro de uma envoltória exponencial $A_0 e^{-\gamma t}$.
- Criticamente amortecido ($\gamma = \omega_0$, $b_c = 2\sqrt{km}$): retorna ao equilíbrio no tempo mínimo sem ultrapassar o ponto de equilíbrio ($x(t) = (C_1 + C_2 t)e^{-\omega_0 t}$).
- Superamortecido ($\gamma > \omega_0$, $\zeta > 1$): decai monotonicamente como duas exponenciais reais, mais lentamente que o amortecimento crítico porque a raiz $-\gamma + \sqrt{\gamma^2 - \omega_0^2}$ se aproxima de zero lentamente.

## Deslocamento de frequência no regime subamortecido e decaimento de energia

No regime subamortecido, o quase-período $T_d = 2\pi/\omega_d$ é ligeiramente maior que $T_0 = 2\pi/\omega_0$. Como a energia é proporcional ao quadrado da amplitude ($E \propto A^2$), a energia mecânica decai duas vezes mais rápido que a amplitude:
$$A(t) = A_0 e^{-\gamma t}, \qquad E(t) \approx E_0 e^{-2\gamma t} = E_0 e^{-t/\tau_E}, \qquad \tau_E = \frac{1}{2\gamma} = \frac{m}{b}.$$

## Fator de qualidade e decremento logarítmico

O fator de qualidade adimensional $Q = \omega_0/(2\gamma) = \sqrt{km}/b$ mede quão levemente amortecido é um oscilador (número de radianos ao longo dos quais a energia cai por um fator $1/e$). Ao longo de um período de oscilação $T_d$, o decremento logarítmico é $\delta = \ln(A(t)/A(t + T_d)) = \gamma T_d \approx \pi/Q$ para $Q \gg 1$.

## Dedução

Substitua $x(t) = e^{rt}$ em $\ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = 0$ para obter $r^2 + 2\gamma r + \omega_0^2 = 0$, logo $r = -\gamma \pm \sqrt{\gamma^2 - \omega_0^2}$. Quando $\gamma < \omega_0$, escreva $\omega_d = \sqrt{\omega_0^2 - \gamma^2}$, obtendo $x(t) = A_0 e^{-\gamma t}\cos(\omega_d t + \phi)$. Derivando a energia total $E = \frac{1}{2}m\dot{x}^2 + \frac{1}{2}kx^2$, obtém-se
$$\frac{dE}{dt} = \dot{x}(m\ddot{x} + kx) = \dot{x}(-b\dot{x}) = -b\dot{x}^2 \le 0,$$
o que prova que a energia mecânica decresce monotonicamente sempre que a massa se move.

## Exemplo resolvido

Uma haste de suspensão tem massa $m = 2\text{ kg}$, rigidez da mola $k = 50\text{ N/m}$ e amortecedor $b = 12\text{ kg/s}$. Encontre $\omega_0$, $\gamma$, o coeficiente de amortecimento crítico $b_c$, a frequência amortecida $\omega_d$ e o fator de qualidade $Q$.

Calcule $\omega_0 = \sqrt{50/2} = 5\text{ rad/s}$ e $\gamma = b/(2m) = 12/4 = 3\text{ s}^{-1}$. O amortecimento crítico exige $b_c = 2\sqrt{km} = 2\sqrt{100} = 20\text{ kg/s}$. Como $b = 12 < 20$ ($\gamma < \omega_0$), a haste é subamortecida com
$$\omega_d = \sqrt{\omega_0^2 - \gamma^2} = \sqrt{5^2 - 3^2} = \sqrt{16} = 4\text{ rad/s}.$$
O fator de qualidade é $Q = \omega_0/(2\gamma) = 5 / 6 \approx 0,83$. Verificação dimensional: $\gamma = (\text{kg/s})/\text{kg} = \text{s}^{-1}$, compatível com $\omega_0$.

## Casos limites e validade

Quando $b \to 0$, $\gamma \to 0$, $\omega_d \to \omega_0$ e $Q \to \infty$, recuperando o MHS não amortecido. Quando $\gamma \to \omega_0^-$, $\omega_d \to 0$ e o quase-período diverge à medida que as oscilações cessam. O amortecimento viscoso linear falha para atrito de deslizamento seco (amortecimento de Coulomb, em que a amplitude decai linearmente em vez de exponencialmente e o movimento para permanentemente em tempo finito) ou para arrasto turbulento em altas velocidades ($-c|v|v$).

### Erro comum

Os estudantes frequentemente reportam $E(t) = E_0 e^{-\gamma t}$ em vez de $E_0 e^{-2\gamma t}$, esquecendo que a energia é proporcional ao QUADRADO da amplitude. Da mesma forma, muitos esquecem o fator 2 em $\gamma = b/(2m)$ e $b_c = 2\sqrt{km}$.

## Conceitos relacionados

Esta aula se baseia na dinâmica do oscilador harmônico simples e no arrasto de fluido linear e quadrático. Ela prepara para osciladores forçados e ressonância e para resposta transitória de circuitos RLC e amortecimento.
