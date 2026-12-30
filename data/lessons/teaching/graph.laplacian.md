# A Matriz Laplaciana

**Laplaciana:** Para um grafo com matriz de graus $D$ e matriz de adjacência $A$, a laplaciana é $L = D - A$. Sua entrada diagonal $L_{ii}$ é o grau do vértice $i$.

## Graus na diagonal

A laplaciana tem os graus dos vértices na diagonal, $-1$ na entrada $(i,j)$ quando $i$ e $j$ são adjacentes, e 0 caso contrário. Cada linha e cada coluna somam zero, então o vetor de todos os uns é um autovetor com autovalor zero. A matriz é simétrica e semidefinida positiva, porque a forma quadrática $x^{\top} L x$ é igual à soma de $(x_i - x_j)^2$ sobre todas as arestas. O nome vem do análogo discreto da laplaciana contínua.

## Resolvido: autovalores nulos

A multiplicidade do autovalor zero é igual ao número de componentes conexas do grafo. Se o grafo é conexo, apenas o vetor de todos os uns está no núcleo, então zero tem multiplicidade um. Duas arestas disjuntas têm duas componentes, e o núcleo é gerado por um vetor indicador por componente, então zero tem multiplicidade dois e os autovalores da laplaciana são 0, 0, 1, 1. Contar autovalores nulos é, portanto, um teste matricial para a conexidade.

## Usando a laplaciana

Escrever a forma quadrática como uma soma sobre as arestas faz da laplaciana uma ponte entre a álgebra linear e a estrutura do grafo. O teorema da matriz-árvore lê o número de árvores geradoras a partir de um cofator de $L$. Seu segundo menor autovalor mede quão bem conectado o grafo está e controla a velocidade das caminhadas aleatórias e a qualidade das partições espectrais, razão pela qual a laplaciana aparece em agrupamento e na análise de redes elétricas.
