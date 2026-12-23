# Coordenadas e Mudança de Base

**Coordenadas:** Uma vez fixada uma base $B = (b_1, \dots, b_n)$ de $V$, todo vetor tem uma única lista de coeficientes: $v = c_1 b_1 + \cdots + c_n b_n$. Essa lista é o vetor de coordenadas $[v]_B$, e ela depende da base, embora $v$ não dependa.

## As coordenadas dependem da base

Na base padrão de $\mathbb{R}^2$, o vetor $(3,5)$ é simplesmente $(3,5)$. Na base $(1,1)$ e $(1,-1)$, o mesmo vetor é $4(1,1) - 1(1,-1)$, então suas coordenadas são $(4,-1)$. O vetor não se moveu; a descrição mudou.

## Resolvido: encontrando as coordenadas

1. Escreva $(3,5) = a(1,1) + b(1,-1)$.
2. Isso dá o sistema $a + b = 3$ e $a - b = 5$.
3. Resolvendo, obtemos $a = 4$ e $b = -1$, então as coordenadas são $(4,-1)$.

Cada problema de coordenadas é um sistema linear cuja matriz tem os vetores da base como colunas.

## A matriz de mudança de base

Coloque os vetores da nova base como as colunas de uma matriz $P$. Então $P[v]_B = v$, logo $[v]_B = P^{-1} v$: a matriz de mudança de base é $P^{-1}$. Mudar de uma base não padrão para outra compõe duas transformações desse tipo. O determinante de $P$ deve ser diferente de zero, o que é exatamente a afirmação de que os novos vetores formam uma base.
