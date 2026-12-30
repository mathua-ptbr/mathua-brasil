# Entrelaçamento de autovalores

Excluir um vértice entrelaça os autovalores da matriz de adjacência, o que limita o quanto uma exclusão pode deslocar o espectro.

## Entrelaçamento de Cauchy

Se \(H\) é obtido de \(G\) pela exclusão de um vértice, os autovalores da matriz de adjacência se entrelaçam: \(\lambda_1(G)\ge\lambda_1(H)\ge\lambda_2(G)\ge\cdots\). Cada autovalor do subgrafo fica preso entre dois autovalores consecutivos do grafo maior.

## Exclusão repetida

Excluir \(k\) vértices deixa os autovalores entrelaçados entre os autovalores do grafo original deslocados em no máximo \(k\). O \(i\)-ésimo autovalor do subgrafo fica entre \(\lambda_i(G)\) e \(\lambda_{i+k}(G)\).

## Consequências

O entrelaçamento limita o raio espectral de um subgrafo induzido pelo raio espectral do grafo inteiro. Ele também mostra que o maior autovalor de um subgrafo induzido próprio é estritamente menor quando o grafo é conexo e o autovetor não tem entradas nulas.

Para verificar sua compreensão, exclua um vértice, exclua \(k\) vértices e limite o raio de um subgrafo.

Um subgrafo não pode ter um autovalor fora do intervalo determinado por seu grafo original, e a ordenação é rígida.
