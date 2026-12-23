# Grafos bipartidos e emparelhamentos

Um grafo é **bipartido** quando seus vértices se dividem em duas partes e toda aresta liga uma parte à outra. De forma equivalente, ele é bipartido exatamente quando é 2-colorível: pinte uma parte de preto e a outra de branco, e toda aresta une cores diferentes.

## Grafos 2-coloríveis

A equivalência é operacional. Pinte um vértice, pinte seus vizinhos com a outra cor e continue; um conflito significa um ciclo ímpar, e um grafo é bipartido precisamente quando não tem ciclo ímpar. Assim, o caráter bipartido é testável por coloração em largura, e um único ciclo ímpar é a obstrução.

Grafos bipartidos completos \(K_{m,n}\) têm todas as \(mn\) arestas entre as partes e nenhuma dentro delas. Seus graus são lidos a partir das partes: cada um dos \(m\) vértices tem grau \(n\), e cada um dos \(n\) tem grau \(m\).

## Emparelhamentos

Um **emparelhamento** é um conjunto de arestas sem extremidade em comum. Em um grafo bipartido, a questão é quantos pares podem ser formados ao mesmo tempo, e o tamanho do emparelhamento máximo é a resposta a problemas de designação: trabalhadores para tarefas, máquinas para serviços.

Para um grafo pequeno, o máximo é encontrado testando designações: os vértices da esquerda \(a, b, c\) com arestas \(a1, a2, b2, c3\) admitem o emparelhamento \(\{a1, b2, c3\}\), de tamanho três, e nenhum emparelhamento pode ser maior porque há apenas três vértices à esquerda.

## Condição de Hall

O **teorema de Hall** diz que existe um emparelhamento que satura a parte da esquerda exatamente quando todo conjunto \(S\) de vértices da esquerda tem pelo menos \(\lvert S \rvert\) vizinhos. A condição é necessária porque esses vizinhos devem fornecer os parceiros, e é suficiente, o que é a direção difícil e o conteúdo do teorema.

A condição de Hall também é uma forma de *provar* que um máximo não é maior do que é: exiba um conjunto \(S\) cuja vizinhança é menor que \(S\), e nenhum emparelhamento pode saturar \(S\). Esse é o certificado que o estudante pode verificar sem fazer busca.
