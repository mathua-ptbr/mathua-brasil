# Automorfismos de Grafos

## Simetrias de um Grafo

Um automorfismo é uma bijeção de um grafo nele mesmo que preserva a adjacência. Os automorfismos são exatamente os isomorfismos cujo domínio e contradomínio são o mesmo grafo. Eles descrevem as simetrias que permanecem quando os rótulos são ignorados.

A aplicação identidade é sempre um automorfismo, e o conjunto de todos os automorfismos forma um grupo sob composição. Esse grupo registra quantas rotulações distintas do grafo representam a mesma estrutura não rotulada.

## Contagem de Automorfismos

O grafo completo K_n tem n! automorfismos, pois toda permutação de seus vértices preserva a adjacência. O grafo ciclo C_n tem 2n automorfismos, provenientes de n rotações e n reflexões. O grafo caminho P_n tem apenas dois automorfismos, a identidade e a reversão.

Para um grafo bipartido completo com partes de tamanhos diferentes, a contagem é m! vezes n!, pois cada parte deve ser aplicada sobre si mesma. Quando as partes têm o mesmo tamanho, as duas partes também podem ser trocadas, dobrando a contagem.

## Grupos de Automorfismos

Os grupos de automorfismos conectam a teoria dos grafos com a teoria dos grupos: todo grupo finito ocorre como o grupo de automorfismos de algum grafo, embora a construção possa precisar de muitos vértices. Isso faz da simetria de grafos uma rica fonte de exemplos.

A contagem de automorfismos costuma ser feita fixando um pequeno conjunto de vértices que determina o restante da aplicação. A relação órbita-estabilizador então transforma a contagem em um produto de escolhas, e é por isso que grafos altamente simétricos têm grupos de automorfismos grandes.
