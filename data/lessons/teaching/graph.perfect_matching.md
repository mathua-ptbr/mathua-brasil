# Emparelhamentos Perfeitos

**Emparelhamento perfeito:** Um emparelhamento que cobre cada vértice exatamente uma vez. Ele pareia todos os vértices em arestas disjuntas, de modo que o grafo deve ter um número par de vértices. Um grafo com um emparelhamento perfeito o possui quando os vértices podem ser pareados ao longo das arestas existentes.

## Cobrindo cada vértice

Os emparelhamentos perfeitos são a forma mais forte de pareamento. Todo grafo bipartido regular possui um, todo grafo completo com um número par de vértices possui um, e todo ciclo com um número par de vértices possui um. Um caminho ímpar ou um ciclo ímpar não pode, porque um vértice permaneceria descoberto.

## Resolvido: par versus ímpar

1. $P_4$ tem o emparelhamento perfeito formado pelas arestas 1-2 e 3-4.
2. $P_5$ tem um número ímpar de vértices, então não existe emparelhamento perfeito; seu emparelhamento máximo deixa um vértice de fora.
3. $C_6$ tem o emparelhamento perfeito de arestas alternadas.

## Hall e grafos bipartidos regulares

O teorema do casamento de Hall caracteriza os emparelhamentos perfeitos em grafos bipartidos: todo conjunto de vértices de um lado deve ter pelo menos tantos vizinhos no outro. Os grafos bipartidos regulares satisfazem a condição de Hall, portanto possuem emparelhamentos perfeitos. O teorema de Tutte remove a restrição bipartida e caracteriza os emparelhamentos perfeitos em todos os grafos.
