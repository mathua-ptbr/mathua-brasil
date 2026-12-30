# Domínios Euclidianos

**Domínio euclidiano:** Um domínio de integridade $R$ é euclidiano se existe uma função $N$ de seus elementos não nulos para os inteiros não negativos tal que, para quaisquer $a$ e qualquer $b$ não nulo, existem $q$ e $r$ com $a = qb + r$, onde $r = 0$ ou $N(r) < N(b)$. A função $N$ é a função euclidiana.

## Divisão com resto menor

Todo o conteúdo é a desigualdade: o resto é zero ou estritamente menor que o divisor, medido por $N$. Nos inteiros, $N$ é o valor absoluto, e em um anel de polinômios, $N$ é o grau. Em ambos, substituir repetidamente $a$ pelo resto em relação a $b$ deve terminar, porque $N$ assume valores nos inteiros não negativos e decresce estritamente a cada passo.

## Resolvido: os inteiros e F[x]

1. Em $Z$, divida 17 por 5: $17 = 3 \cdot 5 + 2$, e $|2| < |5|$.
2. Em $F[x]$ para um corpo $F$, divida $x^3 + 1$ por $x + 1$: $x^3 + 1 = (x^2 - x + 1)(x + 1) + 0$, um resto zero.
3. Repetir o passo calcula um máximo divisor comum, que é o gerador único do ideal $(a, b)$.

## Euclidiano implica DIP implica DFU

Todo ideal de um domínio euclidiano é principal: escolha um elemento do ideal de menor $N$, e a divisão força um resto zero. Um domínio de ideais principais tem fatoração única, porque em um DIP um elemento irredutível é primo. As implicações recíprocas falham: $Z[x]$ é um DFU, mas não um DIP, e $Z[\sqrt{-5}]$ não é sequer um DFU.
