# Domínios de Integridade

**Domínio de integridade:** Um anel comutativo com identidade é um domínio de integridade se $1 \neq 0$ e não possui divisores de zero: $ab = 0$ implica $a = 0$ ou $b = 0$. Os inteiros $Z$ e todo corpo são os exemplos padrão.

## Um anel comutativo sem divisores de zero

A propriedade que o define é multiplicativa, e é o que faz o anel se comportar como $Z$: produtos de elementos não nulos permanecem não nulos e o cancelamento está disponível. A condição $1 \neq 0$ exclui o anel nulo. O anel de polinômios sobre um domínio de integridade é novamente um domínio de integridade, pois o coeficiente líder de um produto é o produto dos coeficientes líderes.

## Resolvido: Z_7 é um domínio, M_2(R) não é

1. $Z_7$ é um corpo, e todo corpo é um domínio de integridade: um $a$ não nulo tem inverso, então $ab = 0$ dá $b = a^{-1} \cdot 0 = 0$.
2. No anel das matrizes reais 2x2, tome uma matriz com um 1 na sua entrada superior esquerda e uma matriz com um 1 na sua entrada inferior direita.
3. O produto delas é a matriz nula, mas nenhuma das matrizes é nula, então $M_2(R)$ possui divisores de zero e não é um domínio de integridade.

## Domínios finitos são corpos

Se $D$ é um domínio de integridade finito e $a \neq 0$, a aplicação $x \mapsto ax$ é injetora, pois $ax = ay$ implica $a(x - y) = 0$ e, portanto, $x = y$. Uma aplicação injetora de um conjunto finito nele mesmo é sobrejetora, então $ax = 1$ tem solução e $a$ é uma unidade. Todo elemento não nulo é invertível, logo $D$ é um corpo.
