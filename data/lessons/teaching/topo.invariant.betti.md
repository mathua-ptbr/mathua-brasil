# Números de Betti

**Número de Betti:** O $n$-ésimo número de Betti $b_n$ é o posto do $n$-ésimo grupo de homologia, o número de buracos $n$-dimensionais independentes. $b_0$ conta as componentes conexas, $b_1$ conta os laços independentes e $b_2$ conta os vazios fechados.

## Contando buracos independentes

O posto conta geradores, não ciclos brutos: um laço que limita um disco não contribui para $b_1$ porque é uma fronteira. Para um grafo, $b_1 = E - V + 1$, o número de ciclos independentes. Para uma superfície fechada orientável de gênero $g$, $b_1 = 2g$ e $b_2 = 1$.

## Resolvido: o toro e a esfera

1. Uma circunferência tem $b_1 = 1$: um laço independente.
2. Um toro tem $b_0 = 1$, $b_1 = 2$ e $b_2 = 1$: dois laços e um vazio.
3. Uma esfera tem $b_0 = 1$, $b_1 = 0$ e $b_2 = 1$: nenhum laço, um vazio.

## Números de Betti e característica de Euler

A característica de Euler é a soma alternada dos números de Betti: $\chi = b_0 - b_1 + b_2 - \cdots$. Para o toro, $1 - 2 + 1 = 0$; para a esfera, $1 - 0 + 1 = 2$. Os números de Betti carregam mais informação do que $\chi$, porque separam as dimensões que a soma alternada mistura.
