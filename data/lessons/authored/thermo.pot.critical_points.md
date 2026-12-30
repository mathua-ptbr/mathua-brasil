# Diagramas de fase, pontos críticos e construção de Maxwell

Siga uma curva de ebulição líquido-vapor em direção a temperaturas e pressões mais altas e ela não continua indefinidamente: no **ponto crítico** $(T_c, P_c, v_c)$, a diferença de densidade entre líquido e vapor diminui até zero, o calor latente se anula e as duas fases se fundem em um único fluido supercrítico. Abaixo de $T_c$, equações de campo médio como a de van der Waals desenvolvem um laço em forma de S não físico que viola a estabilidade mecânica; substituir esse laço por uma linha horizontal de coexistência via a **construção de áreas iguais de Maxwell** restaura a igualdade exata do potencial químico.

## Constantes críticas de van der Waals T_c, P_c e v_c

Na isoterma crítica $T = T_c$, os extremos de líquido e vapor coalescem em um ponto de inflexão horizontal definido por $(\partial P/\partial v)_T = 0$ e $(\partial^2 P/\partial v^2)_T = 0$. Resolvendo essas equações para $P = RT/(v - b) - a/v^2$ obtém-se
$$v_c = 3b, \qquad T_c = \frac{8a}{27Rb}, \qquad P_c = \frac{a}{27b^2}.$$

## Fator de compressibilidade crítico e lei dos estados correspondentes

Combinar as constantes críticas elimina $a$ e $b$ completamente, fornecendo o **fator de compressibilidade crítico** universal adimensional de van der Waals:
$$Z_c = \frac{P_c v_c}{R T_c} = \frac{3}{8} = 0,375.$$
Definindo as coordenadas reduzidas $P_r = P/P_c$, $v_r = v/v_c$ e $T_r = T/T_c$, a equação de van der Waals se transforma na **lei dos estados correspondentes** livre de parâmetros:
$$\left(P_r + \frac{3}{v_r^2}\right)(3v_r - 1) = 8 T_r.$$

## Instabilidade espinodal e construção de áreas iguais de Maxwell

Para $T < T_c$, a isoterma de van der Waals contém uma **região espinodal** onde $(\partial P/\partial v)_T > 0$ ($\kappa_T < 0$, mecanicamente instável). O equilíbrio substitui o laço entre o líquido saturado $v_L$ e o vapor $v_V$ por uma pressão horizontal $P_{\text{coex}}$ tal que as áreas acima e abaixo da linha se cancelam:
$$\int_{v_L}^{v_V} \left[P(v, T) - P_{\text{coex}}\right] dv = 0.$$

## Definição

O **ponto crítico** $(T_c, P_c, v_c)$ é o término da curva de coexistência líquido-vapor de primeira ordem onde $(\partial P/\partial v)_T = (\partial^2 P/\partial v^2)_T = 0$ e $\kappa_T \to \infty$. As coordenadas reduzidas $P_r, v_r, T_r$ e $Z_c$ são adimensionais, enquanto $T_c$ ($\text{K}$), $P_c$ ($\text{Pa}$) e $v_c$ ($\text{m}^3/\text{mol}$) carregam unidades do SI padrão.

## Dedução

Derive a isoterma de van der Waals $P = RT/(v - b) - a/v^2$ duas vezes em relação a $v$ com $T = T_c$ fixo:
$$\left(\frac{\partial P}{\partial v}\right)_T = -\frac{RT_c}{(v_c - b)^2} + \frac{2a}{v_c^3} = 0, \qquad \left(\frac{\partial^2 P}{\partial v^2}\right)_T = \frac{2RT_c}{(v_c - b)^3} - \frac{6a}{v_c^4} = 0.$$
Movendo os termos negativos para a direita e dividindo a primeira equação pela segunda obtém-se $(v_c - b)/2 = v_c / 3$, que se resolve imediatamente para $v_c = 3b$. Substituindo $v_c = 3b$ de volta na primeira equação obtém-se $RT_c/(4b^2) = 2a/(27b^3) \implies T_c = 8a/(27Rb)$ e substituindo ambos em $P$ obtém-se $P_c = a/(27b^2)$. Para a construção de Maxwell, o equilíbrio de fases exige $\mu(v_V) = \mu(v_L)$. Integrando $d\mu = v\,dP$ ao longo da isoterma contínua e integrando por partes obtém-se $0 = \int_{v_L}^{v_V} v\,dP = P_{\text{coex}}(v_V - v_L) - \int_{v_L}^{v_V} P\,dv$, provando a regra das áreas iguais.

## Exemplo resolvido

Um gás real é modelado pelas constantes de van der Waals $a = 0,270\text{ Pa}\cdot\text{m}^6/\text{mol}^2$ e $b = 4,00 \times 10^{-5}\text{ m}^3/\text{mol}$, com $R = 8,314\text{ J/(mol}\cdot\text{K)}$. Calcule $v_c$, $P_c$, $T_c$ e verifique $Z_c$.

Substitua diretamente nas fórmulas críticas:
$$v_c = 3b = 1,20 \times 10^{-4}\text{ m}^3/\text{mol},$$
$$P_c = \frac{a}{27 b^2} = \frac{0,270}{27(4,00 \times 10^{-5})^2} = \frac{0,010}{1,60 \times 10^{-9}} = 6,25 \times 10^6\text{ Pa} = 6,25\text{ MPa},$$
$$T_c = \frac{8a}{27Rb} = \frac{8(0,270)}{27(8,314)(4,00 \times 10^{-5})} = 240,6\text{ K}.$$
Verificando o fator de compressibilidade crítico obtém-se $Z_c = (6,25 \times 10^6)(1,20 \times 10^{-4}) / (8,314 \times 240,6) = 750 / 2000 = 0,375 = 3/8$. Verificação dimensional: todas as unidades do SI coincidem identicamente.

## Casos limites e validade

Para $T > T_c$ ($T_r > 1$), $(\partial P/\partial v)_T < 0$ em toda parte e nenhuma separação de fases ocorre a qualquer pressão. Quando $T \to T_c^-$, a diferença de densidade de coexistência se anula como $(T_c - T)^{\beta}$ com expoente de campo médio $\beta = 1/2$, enquanto fluidos reais tridimensionais exibem $\beta \approx 0,326$ e $Z_c \approx 0,27$ a 0,30 devido a flutuações críticas de longo comprimento de onda ignoradas pela teoria de campo médio.

### Erro comum

Supor que a linha horizontal de coexistência na construção de Maxwell passa pelo ponto médio entre o máximo e o mínimo de pressão do laço de van der Waals está errado porque o laço é assimétrico em $v$. A igualdade de potencial químico exige *áreas* iguais no plano $P$-$v$, não alturas verticais iguais.

## Conceitos relacionados

Esta aula se baseia na inclinação de coexistência de Clausius-Clapeyron e em Gases reais e a equação de van der Waals. Ela leva diretamente ao modelo de Ising e transições de fase de campo médio.
