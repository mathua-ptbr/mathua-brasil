# Cohomologia

**Cohomologia:** A teoria dual à homologia: $H^k(X)$ conta os buracos $k$-dimensionais com uma estrutura de anel proveniente do produto cup. A cohomologia de de Rham a calcula por meio de formas diferenciais em variedades diferenciáveis; $H^0$ conta as componentes conexas.

## Resolvido: o toro

Calcule a cohomologia inteira de $T^2$:

1. $H^0=\mathbb{Z}$: o toro é conexo, uma componente.
2. $H^1=\mathbb{Z}^2$: dois 1-ciclos independentes, um por fator circular.
3. $H^2=\mathbb{Z}$: uma classe fundamental, gerada pelo produto cup $a\smile b$ dos dois geradores de $H^1$.

Portanto, a estrutura de anel importa: $H^*(T^2)$ é gerado por $a,b$ em grau 1, com $a\smile b$ gerando $H^2$.

## Resolvido: de Rham na circunferência

Calcule $H^1_{dR}(S^1)$ com formas:

1. As 1-formas fechadas em $S^1$ são múltiplos constantes $c\,dt$ da forma ângulo.
2. As formas exatas integram a 0 ao longo da circunferência, logo $c\,dt$ é exata apenas para $c=0$.
3. Assim, cada $c$ real fornece uma classe: $H^1_{dR}(S^1)$ é unidimensional sobre $\mathbb{R}$.

Portanto, fechadas módulo exatas deixa uma classe por buraco: a integração emparelha formas com ciclos.

## Resolvido: invariância por homotopia

Compare a cohomologia de $\mathbb{R}^2$ menos a origem com $S^1$:

1. O plano perfurado retrai-se por deformação sobre a circunferência unitária.
2. Aplicações homotópicas induzem aplicações iguais na cohomologia, logo os grupos coincidem.
3. Desse modo, $H^1$ do plano perfurado é $\mathbb{Z}$, lido a partir da circunferência.

Portanto, a cohomologia singular é um invariante homotópico, e a dualidade de Poincaré $H^k\cong H_{n-k}$ estende o quadro para $n$-variedades compactas orientáveis.
