# Codificação one-hot

**Codificação one-hot:** represente uma característica categórica com $C$ categorias por meio de $C$ colunas binárias, colocando 1 na coluna da categoria observada e 0 em todas as outras. É a forma padrão de fornecer rótulos sem ordem a um modelo que multiplica características por pesos.

## Uma coluna por categoria

Códigos inteiros imporiam uma ordem e uma distância que as categorias não possuem: codificar vermelho, verde e azul como 1, 2 e 3 diz ao modelo que azul é o dobro de verde. A codificação one-hot elimina essa aritmética falsa ao tornar cada categoria equidistante de todas as outras.

## Exemplo resolvido: codificando três categorias

1. As categorias vermelho, verde e azul recebem as colunas [1, 0, 0], [0, 1, 0] e [0, 0, 1].
2. Uma linha com a categoria verde torna-se [0, 1, 0].
3. Um modelo linear aprende um peso por coluna, de modo que cada categoria recebe seu próprio efeito.

## A armadilha das variáveis dummy

Com um intercepto, as $C$ colunas one-hot somam a coluna de todos os uns, de modo que a matriz de delineamento tem posto deficiente. Remover uma coluna deixa $C-1$ colunas e elimina a colinearidade; a categoria removida torna-se o nível de referência. Modelos de árvore não precisam dessa remoção, e algumas implementações tratam categorias nativamente.
