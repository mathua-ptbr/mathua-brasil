# Conservação da energia mecânica e pontos de retorno

Quando apenas forças conservativas realizam trabalho sobre um sistema, a energia cinética e a energia potencial se alternam sem que um único joule desapareça — sua soma, a energia mecânica total $E = K + U$, permanece estritamente constante ao longo de toda a trajetória. Mesmo sem integrar a segunda lei de Newton, traçar o gráfico de $U(x)$ juntamente com a reta horizontal $E$ revela imediatamente onde a partícula se move mais rápido, onde ela para e inverte o sentido (pontos de retorno) e quais regiões do espaço são classicamente proibidas.

## Definição

A energia mecânica total de uma partícula de massa $m > 0$ ($\text{kg}$) é $E = K + U = \frac{1}{2}m v^2 + U(\mathbf{r})$ ($\text{J}$, dimensão $[M][L]^2[T]^{-2}$). Quando o trabalho não conservativo $W_{\text{nc}} = 0$, $E_1 = E_2$, isto é, $K_1 + U_1 = K_2 + U_2$. Quando atuam atrito ou um empuxo aplicado, $E_2 - E_1 = W_{\text{nc}}$. Como $K = E - U(x) = \frac{1}{2}m v^2 \ge 0$, o movimento fica restrito a intervalos classicamente permitidos onde $U(x) \le E$, e os pontos em que $U(x_t) = E$ ($v = 0$) são pontos de retorno clássicos.

## Conservação da energia mecânica na gravidade e em molas

Uma massa $m$ deslizando sobre um trilho curvo liso da altura $y_1$ com velocidade $v_1$ até a altura $y_2$ obedece a $\frac{1}{2}m v_1^2 + m g y_1 = \frac{1}{2}m v_2^2 + m g y_2$, de modo que $v_2 = \sqrt{v_1^2 + 2g(y_1 - y_2)}$, independentemente da forma do trilho e da massa. Acoplar um bloco a uma mola acrescenta $\frac{1}{2}k x^2$ a $U$, permitindo encontrar a compressão máxima da mola diretamente a partir da energia cinética e gravitacional inicial.

## Diagramas de energia potencial e pontos de retorno clássicos

Em uma curva de potencial unidimensional $U(x)$ com energia total fixa $E$, a velocidade da partícula em qualquer posição permitida é
$$v(x) = \sqrt{\frac{2}{m}(E - U(x))}.$$
Sempre que a partícula atinge uma fronteira $x_t$ onde $U(x_t) = E$ e $U'(x_t) \neq 0$, sua velocidade se anula enquanto a força restauradora $F = -U'(x_t)$ a empurra de volta para a região permitida. Regiões com $U(x) > E$ são classicamente proibidas.

## Balanço de energia com trabalho não conservativo

Quando o atrito cinético ou um motor externo realiza trabalho $W_{\text{nc}}$ juntamente com forças conservativas, o balanço de energia ampliado é
$$K_2 + U_2 = K_1 + U_1 + W_{\text{nc}}.$$
O atrito sempre fornece $W_{\text{nc}} = -f_k d < 0$, reduzindo a energia mecânica $E$ ao convertê-la em energia térmica.

## Dedução

Separe o trabalho resultante no teorema trabalho-energia em partes conservativa e não conservativa: $W_{\text{net}} = W_{\text{c}} + W_{\text{nc}} = \Delta K$. Substituindo $W_{\text{c}} = -\Delta U$, obtém-se
$$-\Delta U + W_{\text{nc}} = \Delta K \implies \Delta(K + U) = W_{\text{nc}}.$$
Quando $W_{\text{nc}} = 0$, $\Delta E = 0$, logo $K + U = E$ é uma constante de movimento exata. De forma equivalente, derivar $E = \frac{1}{2}m\dot{x}^2 + U(x)$ fornece $dE/dt = \dot{x}(m\ddot{x} + U'(x)) = 0$ pela segunda lei de Newton $m\ddot{x} = -U'(x)$.

## Exemplo resolvido

Um bloco de massa $m = 4\text{ kg}$ desliza a $v_1 = 6\text{ m/s}$ ao longo de um trilho horizontal liso e atinge uma mola ideal de constante elástica $k = 100\text{ N/m}$ fixada a uma parede. Encontre a compressão máxima $x_{\max}$ da mola e, em seguida, determine quanto ela se comprime se um trecho rugoso com atrito cinético $f_k = 20\text{ N}$ atuar apenas durante a compressão.

Sem atrito, $W_{\text{nc}} = 0$ e a energia total é $E = \frac{1}{2}(4)(6)^2 = 72\text{ J}$. No ponto de retorno ($v_2 = 0$), $\frac{1}{2}k x_{\max}^2 = 72 \implies 50 x_{\max}^2 = 72 \implies x_{\max} = \sqrt{1.44} = 1.2\text{ m}$. Com atrito $f_k = 20\text{ N}$ ao longo da compressão $d > 0$, $\frac{1}{2}(100)d^2 = 72 - 20d \implies 50d^2 + 20d - 72 = 0 \implies 25d^2 + 10d - 36 = 0$. A raiz positiva é $d = (-10 + \sqrt{100 + 3600})/50 = (-10 + \sqrt{3700})/50 \approx 1.02\text{ m}$. Verificação dimensional: $\sqrt{\text{J}/(\text{N/m})} = \text{m}$.

## Casos limites e validade

Quando $k \to \infty$ (parede rígida), $x_{\max} = \sqrt{2E/k} \to 0$. Quando $f_k \to 0$, a equação quadrática se reduz a $50d^2 = 72$, recuperando $d = 1.2\text{ m}$. A conservação da energia mecânica falha sempre que vínculos externos dependentes do tempo injetam energia no sistema (como uma parede móvel) ou quando colisões inelásticas convertem energia cinética de translação em calor.

### Erro comum

Os estudantes às vezes igualam a variação da energia potencial gravitacional a $\frac{1}{2}k x^2$ ao soltar um bloco sobre uma mola vertical, esquecendo que o bloco continua caindo uma distância extra $x$ enquanto comprime a mola! A altura total de queda é $h + x$, logo $mg(h + x) = \frac{1}{2}k x^2$.

## Conceitos relacionados

Esta aula se apoia em Forças conservativas e energia potencial. Ela fundamenta Equilíbrios e estabilidade da energia potencial, Colisões elásticas em uma e duas dimensões, Rotação de corpo rígido e rolamento sem deslizamento e Equação de Bernoulli ao longo de linhas de corrente.
