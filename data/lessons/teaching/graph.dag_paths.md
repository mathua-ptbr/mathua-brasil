# Contando caminhos em um DAG

**Contando caminhos em um DAG:** Processe os vértices em ordem topológica e, para cada vértice, defina sua contagem de caminhos como a soma das contagens de caminhos de seus antecessores. A contagem no destino é o número de caminhos direcionados da origem.

## Programação dinâmica em um DAG

Defina a contagem da origem como um e todas as demais contagens como zero. Em ordem topológica, cada aresta $u \to v$ soma a contagem em $u$ à contagem em $v$, de modo que a contagem de um vértice se torna o número de caminhos direcionados da origem até ele. Como todo antecessor aparece antes, um vértice é finalizado antes que qualquer sucessor o leia, e toda a computação leva tempo linear no número de vértices mais o número de arestas.

## Exemplo resolvido: um losango

Considere o DAG com vértices 0, 1, 2, 3 e arestas $0 \to 1$, $0 \to 2$, $1 \to 3$, $2 \to 3$. A ordem 0, 1, 2, 3 é topológica. As contagens começam em 1, 0, 0, 0. Processar 0 resulta nas contagens 1, 1, 1, 0, e processar 1 e 2 atribui à contagem em 3 o valor $1 + 1 = 2$. Os dois caminhos são $0 \to 1 \to 3$ e $0 \to 2 \to 3$, portanto a resposta 2 está correta.

## Por que a aciclicidade importa

Um ciclo direcionado tornaria a contagem de caminhos infinita, pois um caminho poderia dar voltas ao redor do ciclo qualquer número de vezes antes de alcançar o destino, de modo que o problema só está bem formulado em um DAG. A aciclicidade também é o que torna possível a ordem topológica: ela garante que cada vértice seja processado uma única vez, depois de todos os seus antecessores. Para um grafo não direcionado, o mesmo problema de contagem é #P-completo, portanto o caso direcionado acíclico é o tratável.
