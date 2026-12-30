# Convergência em Espaços Métricos

**Convergência:** Uma sequência $x_n$ converge para $x$ quando, para todo $\varepsilon > 0$, existe um $N$ tal que $d(x_n, x) < \varepsilon$ para todo $n > N$. De forma equivalente, toda bola em torno de $x$ contém todos os termos, exceto um número finito deles.

## Eventualmente dentro de toda bola

A definição é uma promessa sobre a cauda: os primeiros finitos termos não importam, e não importa quão pequena seja a tolerância, a sequência eventualmente permanece dentro dela. Em $\mathbb{R}$ essa é a conhecida definição épsilon-N, e em qualquer espaço métrico ela usa a métrica da mesma forma.

## Resolvido: três limites

1. $x_n = 1/n$: dado $\varepsilon$, escolha $N > 1/\varepsilon$; então $1/n < \varepsilon$ para todo $n > N$, logo o limite é 0.
2. $x_n = 3 + 1/n$: a cauda é 3 mais uma correção que tende a zero, logo o limite é 3.
3. $x_n = (7n)/(2n+1)$: divida por $n$ para obter $7/(2 + 1/n)$, que tende a $7/2 = 3,5$.

## Os limites são únicos

Se $x_n$ converge para $x$ e para $y$ com $x$ diferente de $y$, seja $r = d(x, y)/2$. As caudas eventualmente ficam em ambas as bolas de raio $r$, que são disjuntas, uma contradição. Portanto, o limite em um espaço métrico é único, e a notação $\lim x_n = x$ é inequívoca.
