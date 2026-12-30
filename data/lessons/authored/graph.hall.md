# Teorema do casamento de Hall

O teorema de Hall caracteriza quando um grafo bipartido tem um emparelhamento que cobre um lado inteiro.

## A condição

Um grafo bipartido com lados \(A\) e \(B\) tem um emparelhamento que cobre \(A\) exatamente quando todo subconjunto \(S\subseteq A\) tem pelo menos \(|S|\) vizinhos em \(B\). A condição é necessária porque um emparelhamento leva vértices distintos a vizinhos distintos.

## Deficiência

Quando a condição falha, o maior emparelhamento deixa \(|A|-\max_S(|S|-|N(S)|)\) vértices de \(A\) sem emparelhar. A deficiência é a pior insuficiência de vizinhanças.

## Grafos bipartidos regulares

Um grafo bipartido \(k\)-regular com lados iguais satisfaz a condição de Hall para todo \(k\ge 1\), logo tem um emparelhamento perfeito. Repetindo o argumento após remover um emparelhamento perfeito, decompõe-se as arestas em \(k\) emparelhamentos perfeitos.

Para verificar sua compreensão, escolha um subconjunto de um dos lados, encontre o pior subconjunto e verifique Hall em um grafo regular.

Um emparelhamento que cobre um lado existe exatamente quando nenhum subconjunto desse lado tem falta de vizinhos.
