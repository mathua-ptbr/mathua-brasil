# Equação de Pell

**Equação de Pell:** Para um inteiro positivo $d$ que não é quadrado perfeito, a equação $x^2 - d y^2 = 1$ tem infinitas soluções inteiras positivas, geradas a partir da menor delas. A menor solução é a solução fundamental, e pode ser encontrada a partir da fração continuada de $\sqrt d$.

## A menor solução não trivial

A solução trivial $(1,0)$ sempre existe, então "menor" significa o menor $x$ com $y > 0$. Para $d$ pequeno, ela pode ser encontrada testando $x = 2, 3, \dots$ e verificando se $(x^2-1)/d$ é um quadrado perfeito.

## Resolvido: d = 2 e d = 5

1. Para $d = 2$, $x = 3$ dá $9 - 2\cdot4 = 1$, então a solução fundamental é $(3,2)$.
2. Para $d = 5$, $x = 9$ dá $81 - 5\cdot16 = 1$, então a solução fundamental é $(9,4)$.
3. Para $d = 3$, $x = 2$ já funciona: $4 - 3\cdot1 = 1$.

## Frações continuadas geram a solução

A fração continuada de $\sqrt d$ é periódica, e a solução fundamental vem de um convergente imediatamente antes de o período se repetir. Multiplicar uma solução por ela mesma no anel $\mathbb{Z}[\sqrt d]$ produz a próxima, então todas as soluções formam uma sequência. A equação de Pell é o exemplo clássico de uma equação diofantina com infinitas soluções produzidas por um grupo de unidades.
