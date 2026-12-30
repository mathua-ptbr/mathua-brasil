# Elementos Algébricos e Transcendentes

**Elemento algébrico:** Seja $F$ um corpo e seja $\alpha$ um elemento de uma extensão de $F$. Então $\alpha$ é algébrico sobre $F$ se for raiz de algum polinômio não nulo com coeficientes em $F$, e transcendente sobre $F$ caso contrário.

## Elementos que satisfazem um polinômio

O teste é de existência: produzir um polinômio não nulo que se anule em $\alpha$. Todo número racional é algébrico sobre $Q$, e o mesmo vale para toda raiz de um polinômio com coeficientes inteiros. A transcendência é uma afirmação negativa e, portanto, mais difícil, pois diz que nenhum polinômio racional não nulo tem o elemento como raiz. Os números $\pi$ e $e$ são transcendentes sobre $Q$, e o mesmo vale para $1/\pi$.

## Resolvido: sqrt(2) é algébrico, pi não é

1. $\sqrt{2}$ satisfaz $x^2 - 2 = 0$, um polinômio não nulo sobre $Q$, logo é algébrico.
2. $\sqrt{3}$ satisfaz $x^2 - 3 = 0$, logo também é algébrico.
3. $\pi$ não satisfaz nenhum polinômio não nulo com coeficientes racionais, logo é transcendente.

## O polinômio minimal determina o grau

Entre os polinômios que se anulam em um $\alpha$ algébrico, o mônico de menor grau é o polinômio minimal, e ele é irredutível sobre $F$. A extensão $F(\alpha)$ consiste em polinômios em $\alpha$ de grau inferior a esse mínimo, de modo que seu grau sobre $F$ é igual ao grau do polinômio minimal. Para $\alpha = \sqrt{2}$, o polinômio minimal $x^2 - 2$ tem grau 2, logo $[Q(\sqrt{2}) : Q] = 2$ e $Q(\sqrt{2})$ é uma extensão finita de $Q$.
