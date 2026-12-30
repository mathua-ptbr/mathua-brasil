# Dinâmica do oscilador harmônico simples

De um cristal de relógio de quartzo vibrando milhares de vezes por segundo a um pêndulo que marca as horas em uma torre de relógio ou uma molécula esticando sua ligação química, quase todo sistema físico levemente deslocado de um equilíbrio estável executa movimento harmônico simples (MHS). Sempre que uma força restauradora cresce linearmente com o deslocamento, a oscilação resultante é puramente senoidal com um período completamente independente da amplitude — uma propriedade chamada isocronismo que forma a base da medição do tempo, da acústica e da mecânica quântica.

## Definição

Considere uma massa $m > 0$ ($\text{kg}$) deslocada por $x(t)$ ($\text{m}$, $+x$ para a direita a partir do equilíbrio $x = 0$) sob força restauradora linear $F = -kx$, em que a constante elástica $k > 0$ tem unidade SI $\text{N/m} = \text{kg/s}^2$ e dimensão $[M][T]^{-2}$. A frequência angular é $\omega = \sqrt{k/m}$ ($\text{rad/s}$), o período é $T = 2\pi/\omega$ ($\text{s}$), a frequência é $f = 1/T = \omega/(2\pi)$ ($\text{Hz}$), a amplitude é $A \ge 0$ ($\text{m}$) e a fase inicial é $\phi$ (radianos).

## Trajetória senoidal e cinemática de fase

A solução geral de $\ddot{x} + \omega^2 x = 0$ é $x(t) = A\cos(\omega t + \phi)$, o que fornece a velocidade $v(t) = -\omega A\sin(\omega t + \phi)$ e a aceleração $a(t) = -\omega^2 A\cos(\omega t + \phi) = -\omega^2 x(t)$. A velocidade máxima $v_{\max} = \omega A$ ocorre em $x = 0$, enquanto a aceleração máxima $a_{\max} = \omega^2 A$ ocorre nos pontos de retorno $x = \pm A$.

## Troca de energia e elipses no espaço de fase

A energia mecânica permanece constante em $E = \frac{1}{2}m v^2 + \frac{1}{2}k x^2 = \frac{1}{2}k A^2 = \frac{1}{2}m v_{\max}^2$. Resolvendo para a velocidade em um deslocamento arbitrário, obtém-se $v(x) = \pm\omega\sqrt{A^2 - x^2}$. Traçando $v$ em função de $x$, obtém-se uma elipse fechada e, em média ao longo de um ciclo completo, $\langle K \rangle = \langle U \rangle = E/2$.

## Pêndulos e sistemas harmônicos compostos

Para ângulos pequenos ($|\theta| \ll 1\text{ rad}$), $\sin\theta \approx \theta$ transforma um pêndulo simples de comprimento $\ell$ em MHS com $\omega = \sqrt{g/\ell}$ (independente da massa) e transforma um pêndulo físico de inércia $I$ e distância do pivô ao centro de massa $d$ em MHS com $\omega = \sqrt{mgd/I}$.

## Dedução

A segunda lei de Newton $m\ddot{x} = -kx$ fornece $\ddot{x} + \omega^2 x = 0$ com $\omega^2 = k/m$. Tentando $x(t) = e^{\lambda t}$, obtém-se $\lambda^2 + \omega^2 = 0 \implies \lambda = \pm i\omega$. Combinações lineares reais fornecem $x(t) = C_1\cos(\omega t) + C_2\sin(\omega t) = A\cos(\omega t + \phi)$, em que $A = \sqrt{x_0^2 + (v_0/\omega)^2}$ a partir dos dados iniciais $(x_0, v_0)$. Multiplicando $\ddot{x} + \omega^2 x = 0$ por $m\dot{x}$, obtém-se $\frac{d}{dt}(\frac{1}{2}m\dot{x}^2 + \frac{1}{2}kx^2) = 0$.

## Exemplo resolvido

Um bloco de massa $m = 2\text{ kg}$ sobre uma mesa sem atrito está conectado a uma mola de rigidez $k = 50\text{ N/m}$. Em $t = 0$, ele está em $x_0 = 0,3\text{ m}$ com velocidade $v_0 = 2\text{ m/s}$. Determine $\omega$, a amplitude $A$, a energia total $E$ e a velocidade máxima $v_{\max}$.

Calcule $\omega = \sqrt{k/m} = \sqrt{50/2} = 5\text{ rad/s}$. Encontre a amplitude:
$$A = \sqrt{x_0^2 + (v_0/\omega)^2} = \sqrt{0,3^2 + (2/5)^2} = \sqrt{0,09 + 0,16} = \sqrt{0,25} = 0,5\text{ m}.$$
A energia total é $E = \frac{1}{2}k A^2 = \frac{1}{2}(50)(0,25) = 6,25\text{ J}$ (verificação: $\frac{1}{2}(2)(4) + \frac{1}{2}(50)(0,09) = 4 + 2,25 = 6,25\text{ J}$). A velocidade máxima é $v_{\max} = \omega A = 5(0,5) = 2,5\text{ m/s}$. Verificação dimensional: $\sqrt{(\text{N/m})/\text{kg}} = \text{s}^{-1}$.

## Casos limites e validade

Quando $k \to 0$, $\omega \to 0$ e o bloco se desloca livremente. Para uma mola vertical suspensa, a gravidade desloca o equilíbrio em $y_{\text{eq}} = mg/k$ sem alterar $\omega = \sqrt{k/m}$. O MHS deixa de valer para grandes alongamentos da mola (anarmonicidade ou deformação plástica) e para grandes oscilações do pêndulo, em que $\sin\theta < \theta$ aumenta o período em $1 + \theta_0^2/16$.

### Erro comum

Os estudantes frequentemente supõem que uma amplitude maior produz um período de oscilação mais longo em um oscilador massa-mola. No MHS linear, dobrar $A$ dobra tanto o comprimento do percurso quanto a velocidade de pico $v_{\max} = \omega A$, deixando $T = 2\pi\sqrt{m/k}$ completamente inalterado.

## Conceitos relacionados

Esta aula se baseia em Equilíbrios e estabilidade da energia potencial e em EDOs homogêneas de segunda ordem. Ela prepara para Osciladores harmônicos amortecidos, Osciladores acoplados e modos normais e Autofunções analíticas do oscilador harmônico quântico.
