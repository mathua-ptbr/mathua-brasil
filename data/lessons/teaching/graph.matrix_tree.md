# O Teorema da Matriz-Árvore

**Teorema da matriz-árvore:** O número de árvores geradoras de um grafo conexo é o determinante de qualquer cofator de sua laplaciana: elimine uma linha e a mesma coluna de $L$, e o determinante é a contagem de árvores.

## Cofatores e árvores

O determinante é independente de qual linha e coluna são eliminadas, porque todo cofator de $L$ é igual ao mesmo produto dos autovalores não nulos da laplaciana dividido por $n$. Para um grafo conexo o resultado é um número inteiro positivo, o número de árvores geradoras distintas. Isso transforma um problema de contagem em um determinante e é a ferramenta padrão para contagens de árvores em grafos estruturados.

## Exemplo resolvido: K_4

Para $K_4$ a laplaciana é $4I - J$, onde $J$ é a matriz de todos os uns. Eliminar uma linha e uma coluna deixa uma matriz $3 \times 3$ com diagonal 4 e elementos fora da diagonal $-1$, cujo determinante é 16. A fórmula de Cayley confirma: $n^{n-2} = 4^2 = 16$. Cada árvore geradora de $K_4$ é uma árvore rotulada sobre quatro vértices, e há dezesseis delas.

## A fórmula de Cayley e exemplos

A fórmula de Cayley é o caso particular do grafo completo: $K_n$ tem $n^{n-2}$ árvores geradoras, o que dá 3 para $K_3$ e 125 para $K_5$. Um ciclo $C_n$ tem $n$ árvores geradoras, uma para cada aresta removida, e um caminho tem exatamente uma, pois já é uma árvore. O grafo bipartido completo $K_{a,b}$ tem $a^{b-1} b^{a-1}$ árvores geradoras, o que dá $2^2 \cdot 3 = 12$ para $K_{2,3}$.
