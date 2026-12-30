# Redução de Ordem

**Redução de ordem:** Dada uma solução não nula $y_1$ de uma EDO linear homogênea de segunda ordem, a substituição $y = y_1 v$ produz uma equação de primeira ordem para $v'$. Resolvendo-a e integrando, obtém-se uma segunda solução independente $y_2 = y_1 v$.

## Uma solução garante a segunda

A substituição funciona porque os termos $y_1 v$ se cancelam: $y_1$ já resolve a equação homogênea, então o que resta envolve apenas $v'$ e $v''$. Fazendo $w = v'$, a ordem cai em uma unidade, e $w$ é uma equação linear de primeira ordem ou separável.

## Resolvido: y'' - y = 0

1. Tome $y_1 = e^x$ e faça $y = e^x v$.
2. Então $y'' - y = e^x(v'' + 2v')$, de modo que a equação se reduz a $v'' + 2v' = 0$.
3. Com $w = v'$, temos $w' + 2w = 0$, logo $w = Ce^{-2x}$ e $v = C_1 + C_2 e^{-2x}$.

A segunda solução é $e^x e^{-2x} = e^{-x}$, como esperado.

## A equação reduzida para v

Em geral, o coeficiente de $v$ se anula e a equação se torna $v'' + (2y_1'/y_1 + p)v' = 0$. A identidade do wronskiano transforma o fator integrante em $1/y_1^2$, resultando em $v = \int e^{-\int p\,dx}/y_1^2\,dx$. O método exige que $y_1$ seja não nulo no intervalo, pois divide-se por $y_1$.
