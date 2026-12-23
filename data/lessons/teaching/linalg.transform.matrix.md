# A Matriz de uma Transformação Linear

Uma transformação linear é determinada pelo que ela faz com uma base. Uma vez conhecidas as imagens dos vetores da base, qualquer outra entrada fica determinada pela linearidade. Uma matriz é simplesmente o registro dessas imagens em um par de bases escolhido.

## Imagens dos Vetores da Base

Seja $T$ linear e sejam $e_1, \ldots, e_n$ a base canônica de $\mathbb{R}^n$. Todo vetor é uma combinação $x = x_1 e_1 + \cdots + x_n e_n$. A linearidade fornece

$$T(x) = x_1 T(e_1) + \cdots + x_n T(e_n).$$

Assim, toda a transformação é conhecida a partir dos $n$ vetores de saída $T(e_j)$.

## Construindo a Matriz Canônica

Coloque $T(e_j)$ na coluna $j$ de uma matriz $A$. Então $T(x) = Ax$ para todo $x$. Por exemplo, uma rotação de ângulo $\theta$ leva $e_1$ em $(\cos\theta, \sin\theta)$ e $e_2$ em $(-\sin\theta, \cos\theta)$, de modo que esses dois vetores são as colunas de sua matriz.

A mesma regra vale para qualquer base. Se $\mathcal{B}$ é uma base, a matriz de $T$ em relação a $\mathcal{B}$ tem como colunas os vetores de coordenadas de $T(b_j)$.

## Matrizes sob uma Mudança de Base

Mudar a base muda a matriz, mas não a transformação. Se $P$ converte coordenadas em $\mathcal{B}$ para coordenadas canônicas, a matriz na nova base é $P^{-1} A P$. Matrizes semelhantes representam a mesma transformação linear em bases diferentes, portanto traço, determinante e autovalores não se alteram.
