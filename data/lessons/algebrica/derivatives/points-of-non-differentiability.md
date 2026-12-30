> Conteúdo adaptado de [Algebrica](https://algebrica.org/points-of-non-differentiability/), CC BY-NC 4.0

## O que são pontos de não diferenciabilidade

No verbete sobre [derivadas](<../derivatives>), vimos que se uma função \( f(x) \) é diferenciável em um ponto \( c \), então a função é [contínua](<../continuous-functions/>) nesse ponto. No entanto, há casos em que uma função é contínua em \( c \) mas não é diferenciável. De modo mais geral, os **pontos de não diferenciabilidade** de uma função \( f(x) \) ocorrem quando:

  * Os [limites](<../limits/>) laterais à direita e à esquerda do [quociente diferencial](<../difference-quotient>) existem e são finitos, mas não são iguais. \[f_{-}' \left( c \right) \neq f_{+}' \left( c \right)\]

  * O limite do quociente diferencial é infinito.


Esses pontos são classificados em três tipos principais, que discutiremos a seguir.

## Ponto de inflexão com tangente vertical

Um **ponto de inflexão** é um ponto onde a concavidade de uma função muda. Neste caso, temos um ponto de não diferenciabilidade \( c \) da função, o que resulta em um [ponto de inflexão](https://algebrica.org/maximum-minimum-and-inflection-points/) com uma tangente paralela ao eixo \( y \) (uma tangente vertical). Em tal ponto, ocorre o seguinte:

![](/diagrams/algebrica/non-differentiable-points-1.png)

Esse comportamento indica que a inclinação da tangente se torna vertical em \( x = c \), enquanto a função pode mudar de concavidade em torno desse ponto. No caso mostrado na figura, temos \[f_{-}' \left (c \right) = f_{+}' \left(c \right) = +\infty \]

Se a curva fosse refletida em relação ao eixo y, teríamos \[f_{-}' \left (c \right) = f_{+}' \left(c \right) = -\infty \]

## Cúspides

No caso das **cúspides**, os limites laterais à direita e à esquerda são infinitos e têm sinais opostos.

![](/diagrams/algebrica/non-differentiable-points-2.png)

No caso mostrado na figura, temos: \[f_{-}' \left( c \right) = -\infty \quad \text{e} \quad f_{+}' \left( c \right) = +\infty \]

Se a cúspide estivesse voltada para cima em vez de para baixo, teríamos: \[f_{-}' \left( c \right) = +\infty \quad \text{e} \quad f_{+}' \left( c \right) = -\infty \]

## Cantos

Um **canto** ocorre quando a derivada à esquerda e a derivada à direita existem, mas não são iguais. No caso dos pontos de canto, há duas tangentes ao gráfico no mesmo ponto, e elas são diferentes entre si.

![](/diagrams/algebrica/non-differentiable-points-3.png)

Neste caso temos:

\[f_{-}' \left (c \right) \neq f_{+}' \left(c \right) \]

Como podemos verificar a diferenciabilidade de uma função sem recorrer ao limite de seu quociente diferencial?

Em geral, seja \( f(x) \) uma função contínua em um intervalo ([a,b]) e diferenciável nesse intervalo, exceto possivelmente no ponto \( x_0 \in [a,b] \). Se os limites \(\lim_{x \to x_0^-} f'(x) \) e \( \lim_{x \to x_0^+} f'(x)\) existem, então:

\[f_{-}' (x_o) = \lim_{x \to x_0^-} f'(x) \quad \text{e} \quad f_{+}' (x_o) = \lim_{x \to x_0^+} f'(x) \]

se \( \underset{x \to x_0^-}{\lim} f{\prime}(x) = \underset{x \to x_0^+}{\lim} f{\prime}(x) = \ell\), com \(\ell \in \mathbb{R}\) então a função é diferenciável em \(x_0\), e segue que \(f'(x_0) = \ell\).
