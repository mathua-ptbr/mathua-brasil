# Cografos

Cografos são construídos a partir de vértices isolados por meio de união disjunta e junção. Eles são exatamente os grafos que não possuem caminho induzido com quatro vértices.

## Có-árvores

Uma có-árvore registra como um cografo é construído. As folhas são vértices, e os nós internos são rotulados como união ou junção. Uma có-árvore binária com n folhas possui n menos um nós internos.

## Complemento e junções

O complemento de um cografo é obtido trocando os rótulos de união e junção em sua có-árvore. Uma junção adiciona todas as arestas entre suas duas partes, enquanto uma união não adiciona nenhuma. Contar arestas, portanto, separa-se nas arestas dentro das partes e nas arestas adicionadas pelas junções.

## Grafos livres de P4

Um P4 é um caminho induzido com quatro vértices. Cografos são exatamente os grafos que não contêm nenhum P4 induzido. Verificar cada subconjunto de quatro vértices decide a ausência de P4 em um grafo pequeno.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
