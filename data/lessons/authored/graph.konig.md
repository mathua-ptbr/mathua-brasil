# Teorema de König

O teorema de König iguala o emparelhamento máximo e a cobertura por vértices mínima em um grafo bipartido.

## A igualdade

Em um grafo bipartido, o tamanho de um emparelhamento máximo é igual ao tamanho de uma cobertura por vértices mínima. Uma das desigualdades é imediata, pois uma cobertura deve atingir toda aresta de um emparelhamento, e a outra vem de um argumento de caminho aumentante.

## Dualidade

O teorema é o caso integral da dualidade da programação linear para o politopo de emparelhamento. Os problemas de emparelhamento e de cobertura formam um par primal-dual, e a bipartição torna ambos os ótimos inteiros.

## Pequenos exemplos

Um caminho com \(n\) vértices tem emparelhamento máximo \(\lfloor n/2\rfloor\) e cobertura mínima do mesmo tamanho. Um ciclo com \(n\) vértices tem emparelhamento \(\lfloor n/2\rfloor\) e cobertura \(\lfloor n/2\rfloor\). O grafo bipartido completo \(K_{m,n}\) tem ambos iguais a \(\min(m,n)\).

Para verificar seu entendimento, limite uma cobertura inferiormente por um emparelhamento, escreva a PL do emparelhamento e calcule um emparelhamento de caminho.

Emparelhamentos e coberturas por vértices são duais em grafos bipartidos, e seus valores ótimos coincidem.
