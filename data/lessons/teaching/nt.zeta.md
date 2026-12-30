# Função zeta de Riemann

**Zeta de Riemann:** \(\zeta(s) = \sum 1/n^s\) com \(n\) de 1 em diante converge para \(\Re(s)\) maior que 1 e se prolonga analiticamente a todo \(s\), exceto 1, onde tem um polo simples. Seu produto de Euler a liga aos primos: \(\zeta(s) = \prod_p (1-p^{-s})^{-1}\).

## Resolvido: Basileia em 2

Calcule em \(s = 2\) de duas maneiras:
1. Série: 1 + 1/4 + 1/9 + 1/16 já chega a cerca de 1,42, subindo em direção ao limite.
2. Forma fechada: \(\zeta(2) = \pi^2/6\), aproximadamente 1,64.
3. A soma parcial fica abaixo do limite, como deve ocorrer em uma série de termos positivos.

Assim, \(\zeta(2)\) é o valor estabelecido dos inversos dos quadrados: a resposta de Basileia na linguagem da zeta.

## Resolvido: produto de Euler em 2

Fatore o mesmo valor sobre os primos:
1. O fator \(p = 2\) é \((1-1/4)^{-1} = 4/3\).
2. Vezes o fator \(p = 3\), \((1-1/9)^{-1} = 9/8\): o produto corrente é \(4/3 \cdot 9/8 = 3/2\).
3. Mais primos empurram 3/2 para cima em direção a \(\pi^2/6\): o produto sobre todos os primos é igual à soma sobre todos os inteiros.

Assim, a fatoração em primos dos inteiros se torna uma fórmula de produto para \(\zeta\): a análise encontra a aritmética.

## Resolvido: polo e zeros

Localize o polo e as duas famílias de zeros:
1. Em \(s = 1\) a série harmônica diverge, então \(\zeta\) tem um polo ali com resíduo 1.
2. Os zeros triviais ficam nos inteiros pares negativos -2, -4 e assim por diante.
3. Conjectura-se que os zeros restantes estejam sobre a reta \(\Re(s) = 1/2\): a hipótese de Riemann.

Assim, um polo, zeros triviais previsíveis e uma famosa reta aberta: a anatomia de \(\zeta\) em três fatos.
