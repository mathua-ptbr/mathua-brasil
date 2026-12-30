# Domínios de Fatoração Única

**DFU:** Um domínio de integridade em que todo elemento não nulo e não invertível se fatora em irredutíveis, de forma única a menos da ordem e de unidades. DFU é o sentido preciso em que "a fatoração em primos funciona" e que pode falhar.

## Resolvido: 12 tem três fatores primos em Z

Fatore 12 nos inteiros:
1. $12 = 2 \cdot 6 = 2 \cdot 2 \cdot 3$.
2. 2 e 3 são irredutíveis (logo primos) em $\mathbb Z$.
3. Três fatores primos com multiplicidade e qualquer outra fatoração reagrupa esses mesmos primos.

Assim, fatoração única significa que o multiconjunto de irredutíveis é um invariante do número.

## Resolvido: 6 se decompõe de duas formas em Z[√-5]

Fatore 6 de duas maneiras em $\mathbb Z[\sqrt{-5}]$:
1. $6 = 2 \cdot 3$: ambos os fatores são irredutíveis (não existe fatoração própria).
2. $6 = (1+\sqrt{-5})(1-\sqrt{-5})$: também irredutíveis, genuinamente diferentes (normas: $N(2) = 4$ contra $N(1\pm\sqrt{-5}) = 6$).
3. Duas fatorações distintas: $\mathbb Z[\sqrt{-5}]$ não é um DFU.

Assim, as normas certificam a quebra: mesmo elemento, peças irredutíveis incompatíveis.

## DIP implica DFU

Todo DIP é um DFU (elementos irredutíveis são primos uma vez que ideais principais fornecem Bézout). $\mathbb Z$ e $F[x]$ herdam a unicidade da principalidade.
