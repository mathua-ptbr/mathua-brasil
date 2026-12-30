# A Matriz de Adjacência

**Matriz de adjacência:** Para um grafo simples com $n$ vértices, a matriz de adjacência $A$ é a matriz $n \times n$ com $A_{ij} = 1$ quando $i$ e $j$ são adjacentes e $A_{ij} = 0$ caso contrário.

## Do grafo à matriz

A matriz é simétrica com diagonal nula, e a soma da linha $i$ é o grau do vértice $i$. Um grafo não direcionado sem laços e sua matriz de adjacência carregam a mesma informação, de modo que toda propriedade do grafo pode ser lida a partir da matriz. Para um multigrafo as entradas contam arestas, e para um grafo ponderado elas contêm os pesos. As potências de $A$ contam passeios.

## Resolvido: passeios de comprimento dois

A entrada $(i,j)$ de $A^2$ conta os passeios de comprimento dois de $i$ a $j$. No ciclo $C_4$ com vértices 1, 2, 3, 4 em ordem, $(A^2)_{11} = 2$, proveniente dos passeios $1-2-1$ e $1-4-1$, e $(A^2)_{13} = 2$, proveniente de $1-2-3$ e $1-4-3$. A entrada diagonal $(A^2)_{ii}$ é igual ao grau de $i$, porque cada vizinho fornece um passeio fechado de comprimento dois.

## O que o espectro enxerga

Os autovalores de $A$ são o espectro do grafo, e eles codificam a estrutura. O número de passeios fechados de comprimento $k$ é a soma das $k$-ésimas potências dos autovalores. Um grafo é bipartido exatamente quando seu espectro é simétrico em relação ao zero, de modo que um grafo conexo é bipartido quando seu menor autovalor é $-\rho$. Grafos coespectrais compartilham o espectro, mas podem não ser isomorfos, e é por isso que o espectro sozinho não determina um grafo.
