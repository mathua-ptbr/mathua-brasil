# Osciladores forçados e ressonância

Empurre um balanço de parque no ritmo do seu período natural e toques leves constroem um arco imponente; empurre rápido demais ou devagar demais e o balanço mal se move. Forçar um oscilador harmônico amortecido com uma força externa periódica cria uma resposta transiente que se extingue, deixando uma oscilação em regime permanente travada estritamente na frequência de excitação. Perto da frequência natural do sistema, a amplitude e a potência absorvida disparam acentuadamente — um fenômeno universal chamado ressonância que governa sintonizadores de rádio, cavidades ópticas, engenharia sísmica e máquinas de ressonância magnética.

## Definição

Uma massa $m > 0$ ($\text{kg}$) com mola $k > 0$ ($\text{N/m}$) e amortecedor $b > 0$ ($\text{kg/s}$) forçada por uma força senoidal $F(t) = F_0\cos(\omega t)$ ($F_0 > 0$ em $\text{N}$, frequência de excitação $\omega > 0$ em $\text{rad/s}$) obedece a
$$m\ddot{x} + b\dot{x} + kx = F_0\cos(\omega t) \iff \ddot{x} + 2\gamma\dot{x} + \omega_0^2 x = f_0\cos(\omega t),$$
onde $\omega_0 = \sqrt{k/m}$, $\gamma = b/(2m)$ e $f_0 = F_0/m$ ($\text{m/s}^2$). Em regime permanente, $x(t) = A(\omega)\cos(\omega t - \delta)$, onde $A(\omega) > 0$ ($\text{m}$) é a amplitude e $\delta \in [0, \pi]$ é a defasagem em relação à excitação.

## Amplitude em regime permanente e defasagem

Resolver a EDO forçada fornece a amplitude exata em regime permanente e a defasagem:
$$A(\omega) = \frac{F_0/m}{\sqrt{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}}, \qquad \tan\delta = \frac{2\gamma\omega}{\omega_0^2 - \omega^2}.$$
Em $\omega \ll \omega_0$, o oscilador se move em fase com a excitação ($\delta \to 0$); em $\omega = \omega_0$, ele fica defasado em $\delta = \pi/2$; em $\omega \gg \omega_0$, a inércia domina e ele se move $180^\circ$ fora de fase ($\delta \to \pi$).

## Ressonância de amplitude versus ressonância de velocidade

Derivar o denominador de $A(\omega)$ mostra que a amplitude de deslocamento atinge o pico ligeiramente abaixo de $\omega_0$ em
$$\omega_{\text{res}} = \sqrt{\omega_0^2 - 2\gamma^2} \quad (\text{para } \omega_0 > \sqrt{2}\gamma),$$
enquanto a amplitude de velocidade $v_{\max}(\omega) = \omega A(\omega)$ atinge o pico exatamente em $\omega = \omega_0$! Em $\omega = \omega_0$, $A(\omega_0) = F_0/(b\omega_0) = Q(F_0/k)$, provando que $Q$ é igual ao fator de amplificação na ressonância em relação à deflexão estática $F_0/k$.

## Absorção de potência e largura de banda da ressonância

A potência média no tempo absorvida da excitação (e dissipada no amortecedor) é
$$\langle P \rangle = \frac{1}{2}b\omega^2 A(\omega)^2 = \frac{F_0^2}{2m}\frac{2\gamma\omega^2}{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}.$$
A potência atinge o pico estritamente em $\omega = \omega_0$ com $\langle P \rangle_{\max} = F_0^2/(2b)$, e a largura total à meia altura (FWHM) do pico de ressonância de potência é exatamente $\Delta\omega = 2\gamma = \omega_0/Q$.

## Dedução

Promova a excitação à forma complexa $f_0 e^{i\omega t}$ e tente $z(t) = \tilde{A} e^{i\omega t}$ em $\ddot{z} + 2\gamma\dot{z} + \omega_0^2 z = f_0 e^{i\omega t}$:
$$(-\omega^2 + 2i\gamma\omega + \omega_0^2)\tilde{A} = f_0 \implies \tilde{A} = \frac{f_0}{(\omega_0^2 - \omega^2) + 2i\gamma\omega}.$$
Tomar o módulo e o argumento fornece $A(\omega) = |\tilde{A}| = f_0/\sqrt{(\omega_0^2 - \omega^2)^2 + (2\gamma\omega)^2}$ e $\delta = -\arg(\tilde{A}) = \text{atan2}(2\gamma\omega, \omega_0^2 - \omega^2)$. Tomar a parte real recupera $x(t) = A(\omega)\cos(\omega t - \delta)$.

## Exemplo resolvido

Um oscilador forçado tem $m = 2\text{ kg}$, $k = 50\text{ N/m}$ ($\omega_0 = 5\text{ rad/s}$), $b = 4\text{ kg/s}$ ($\gamma = 1\text{ s}^{-1}$) e amplitude de excitação $F_0 = 40\text{ N}$. Encontre a deflexão estática $A(0)$, a amplitude em regime permanente em $\omega = \omega_0 = 5\text{ rad/s}$, a potência máxima absorvida $\langle P \rangle_{\max}$ e a largura de banda de potência $\Delta\omega$.

A deflexão estática é $A(0) = F_0/k = 40/50 = 0,8\text{ m}$. Em $\omega = \omega_0 = 5\text{ rad/s}$, $\omega_0^2 - \omega^2 = 0$, então
$$A(\omega_0) = \frac{F_0}{b\omega_0} = \frac{40\text{ N}}{(4\text{ kg/s})(5\text{ rad/s})} = 2\text{ m},$$
coincidindo com $Q\cdot A(0) = (5/2)(0,8) = 2\text{ m}$. A potência média máxima é $\langle P \rangle_{\max} = F_0^2/(2b) = 1600 / 8 = 200\text{ W}$, e a largura de banda FWHM é $\Delta\omega = 2\gamma = 2\text{ rad/s}$. Verificação dimensional: $\text{N}^2/(\text{kg/s}) = \text{kg}\cdot\text{m}^2/\text{s}^3 = \text{W}$.

## Casos limites e validade

Quando $\omega \to 0$, $A(\omega) \to F_0/k$ (alongamento estático pela lei de Hooke). Quando $\omega \to \infty$, $A(\omega) \approx F_0/(m\omega^2) \to 0$ (a inércia filtra vibrações de alta frequência). Quando $\gamma \to 0$ em $\omega = \omega_0$, $A(\omega_0) \to \infty$ e a amplitude cresce linearmente no tempo ($x \propto t\sin(\omega_0 t)$) até que a rigidez não linear ou a falha estrutural interrompa o crescimento.

### Erro comum

Os estudantes frequentemente supõem que a oscilação em regime permanente ocorre na frequência natural $\omega_0$ ou na frequência amortecida $\omega_d$. Uma vez que os transientes decaem ($t \gg 1/\gamma$), o oscilador vibra exclusivamente na frequência de excitação externa $\omega$, nunca em $\omega_0$ ou $\omega_d$.

## Conceitos relacionados

Esta aula se baseia em Osciladores harmônicos amortecidos e EDOs de segunda ordem não homogêneas. Ela prepara para Cavidades ressonantes eletromagnéticas e fator de qualidade.
