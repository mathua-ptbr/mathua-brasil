# Equilíbrios e estabilidade pela energia potencial

Coloque uma bolinha de gude no fundo de uma tigela e empurre-a levemente: ela volta a rolar e oscila suavemente em torno do mínimo. Equilibre a mesma bolinha no topo de uma tigela invertida e o mais leve sopro a faz tombar para longe para sempre. A análise da energia potencial classifica com clareza cada ponto de equilíbrio de um sistema conservativo unidimensional a partir de suas derivadas — e ainda prevê a frequência exata das pequenas oscilações em torno de qualquer mínimo estável sem resolver as equações não lineares completas.

## Definição

Para uma partícula de massa $m > 0$ ($\text{kg}$) movendo-se em uma energia potencial unidimensional suave $U(x)$ ($\text{J}$), a força é $F(x) = -U'(x)$ ($\text{N}$). Um ponto $x_0$ é um ponto de equilíbrio se $F(x_0) = -U'(x_0) = 0$. A curvatura local $k_{\text{eff}} = U''(x_0)$ tem unidade SI $\text{N/m} = \text{J/m}^2$ e dimensão $[M][T]^{-2}$:
- Se $U''(x_0) > 0$ (mínimo local), $x_0$ é um equilíbrio estável.
- Se $U''(x_0) < 0$ (máximo local), $x_0$ é um equilíbrio instável.
- Se $U''(x_0) = 0$ identicamente em uma vizinhança (platô plano), $x_0$ é equilíbrio neutro; se $U''(x_0) = 0$ em um ponto isolado, derivadas de ordem superior determinam a estabilidade.

## Localização dos equilíbrios a partir dos zeros da força

Igualar $U'(x) = 0$ encontra todos os pontos estacionários onde uma partícula colocada em repouso permanece em repouso. Potenciais polinomiais, racionais e de Lennard-Jones frequentemente apresentam múltiplos equilíbrios separados por barreiras de potencial de altura $\Delta U = U(x_{\text{max}}) - U(x_{\text{min}})$, que é igual à energia cinética mínima necessária para escapar de um poço estável.

## Teste de estabilidade pela segunda derivada e barreiras de escape

Calcular $U''(x_0)$ classifica cada raiz imediatamente. Para um pequeno deslocamento $\xi = x - x_0$, a força restauradora é $F(\xi) \approx -U''(x_0)\xi$: $U''(x_0)$ positivo empurra a partícula de volta para $x_0$ (estável), enquanto $U''(x_0)$ negativo a afasta ainda mais (instável).

## Frequência angular de pequenas oscilações perto de um mínimo

Expandir $U(x)$ até a segunda ordem em torno de um mínimo estável $x_0$ transforma qualquer poço suave em um oscilador harmônico efetivo de constante elástica $k_{\text{eff}} = U''(x_0)$, resultando na frequência angular de pequenas oscilações
$$\omega = \sqrt{\frac{U''(x_0)}{m}} \quad (\text{rad/s}).$$

## Dedução

Expanda um potencial suave $U(x)$ em série de Taylor em torno de um equilíbrio $x_0$ (onde $U'(x_0) = 0$) em termos do pequeno deslocamento $\xi = x - x_0$:
$$U(x_0 + \xi) = U(x_0) + \frac{1}{2}U''(x_0)\xi^2 + O(\xi^3).$$
Derivando em relação a $\xi$ obtém-se $F = -\frac{dU}{d\xi} = -U''(x_0)\xi + O(\xi^2)$. Substituindo na segunda lei de Newton $m\ddot{\xi} = F$ e descartando os termos $O(\xi^2)$, obtém-se
$$m\ddot{\xi} + U''(x_0)\xi = 0 \implies \ddot{\xi} + \omega^2 \xi = 0, \qquad \omega = \sqrt{\frac{U''(x_0)}{m}}.$$
Para $U''(x_0) > 0$, as soluções são senoides limitadas; para $U''(x_0) < 0$, $\xi(t)$ cresce exponencialmente como $e^{\lambda t}$ com $\lambda = \sqrt{|U''(x_0)|/m}$.

## Exemplo resolvido

Uma partícula de massa $m = 2\text{ kg}$ move-se no potencial $U(x) = x^3 - 12x$ (em joules, $x$ em metros). Encontre todos os equilíbrios, classifique cada um como estável ou instável e calcule a frequência angular de pequenas oscilações $\omega$ no mínimo estável.

Derive: $U'(x) = 3x^2 - 12 = 0 \implies x^2 = 4 \implies x = -2\text{ m}$ e $x = 2\text{ m}$. Calcule a segunda derivada: $U''(x) = 6x$. Em $x = -2\text{ m}$, $U''(-2) = -12\text{ N/m} < 0$, então $x = -2\text{ m}$ é um equilíbrio instável ($U(-2) = 16\text{ J}$). Em $x = 2\text{ m}$, $U''(2) = +12\text{ N/m} > 0$, então $x = 2\text{ m}$ é um equilíbrio estável ($U(2) = -16\text{ J}$, altura da barreira $32\text{ J}$). A frequência de pequenas oscilações em torno de $x = 2\text{ m}$ é
$$\omega = \sqrt{\frac{U''(2)}{m}} = \sqrt{\frac{12\text{ N/m}}{2\text{ kg}}} = \sqrt{6} \approx 2,45\text{ rad/s}.$$
Verificação dimensional: $\sqrt{(\text{kg}\cdot\text{s}^{-2})/\text{kg}} = \text{s}^{-1} = \text{rad/s}$.

## Casos limites e validade

Quando $U(x) = \frac{1}{2}kx^2$, as derivadas de ordem superior se anulam identicamente e $\omega = \sqrt{k/m}$ é exato em todas as amplitudes. Para potenciais não lineares gerais, a aproximação harmônica vale apenas quando $|\xi| \ll |U''(x_0)/U'''(x_0)|$; se $U''(x_0) = 0$ (como em $U(x) = c x^4$), o equilíbrio ainda é estável (mínimo quártico), mas $\omega \to 0$ e o período depende fortemente da amplitude.

### Erro comum

Os estudantes frequentemente classificam a estabilidade pelo sinal de $U(x_0)$ em vez do sinal de $U''(x_0)$, supondo que um valor negativo do potencial significa estabilidade. Somar $+100\text{ J}$ torna $U(x_0) > 0$ em toda parte sem alterar uma única força ou propriedade de estabilidade — apenas a curvatura $U''(x_0)$ governa a estabilidade.

## Conceitos relacionados

Esta aula baseia-se em Conservação da energia mecânica e pontos de retorno e em Aplicações: velocidade e aceleração. Ela motiva diretamente a Dinâmica do oscilador harmônico simples.
