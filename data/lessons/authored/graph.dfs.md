# Busca em profundidade

A busca em profundidade segue um caminho o mais longe possível antes de retroceder. Seus tempos de descoberta e de término descrevem a estrutura da árvore de busca.

## Tempos de descoberta e de término

Um relógio é incrementado quando um vértice é alcançado pela primeira vez e novamente quando a busca o deixa. O tempo de descoberta é o primeiro incremento e o tempo de término é o segundo. O intervalo entre eles contém os intervalos de todos os descendentes.

## A árvore da DFS

A aresta usada para descobrir um vértice não visitado torna-se uma aresta de árvore. O vértice a partir do qual ele foi descoberto é o pai. A raiz não tem pai e é registrada como menos 1.

## Por que a ordem importa

Visitar os vizinhos em ordem crescente torna a busca determinística. Uma ordem diferente dos vizinhos pode produzir uma árvore diferente. A questão sempre enuncia a ordem, de modo que a resposta é única.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
