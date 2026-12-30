# Torneios

**Torneio:** Um torneio é uma orientação das arestas de um grafo completo: cada par de vértices é ligado por exatamente uma aresta direcionada. Cada par joga exatamente uma partida.

## Orientando um grafo completo

O grafo subjacente é $K_n$, com $\binom{n}{2} = n(n-1)/2$ arestas e o mesmo número de partidas. Cada aresta pode apontar para qualquer um dos dois sentidos, então o número de torneios sobre vértices rotulados é $2^{\binom{n}{2}}$. Um torneio transitivo ordena os vértices de modo que toda aresta aponta do anterior para o posterior, e é o único torneio acíclico a menos de reindexação.

## Resolvido: contando torneios pequenos

Para $n = 4$ há $\binom{4}{2} = 6$ partidas e, portanto, $2^6 = 64$ torneios. Para $n = 5$ há $\binom{5}{2} = 10$ partidas e $2^{10} = 1024$ torneios. A contagem cresce muito rápido, e é por isso que os torneios são estudados por meio de suas propriedades, como a sequência de pontuações, em vez de por enumeração. Para $n = 3$ os oito torneios são os transitivos e as duas ordens cíclicas, a menos de reindexação de um torneio cíclico.

## Pontuações e caminhos hamiltonianos

A pontuação de um vértice é o seu grau de saída, e a sequência de pontuações registra as pontuações em ordem não decrescente. Um torneio é transitivo exatamente quando sua sequência de pontuações é $0, 1, \dots, n-1$, e todo outro torneio contém um triângulo direcionado. O teorema de Rédei diz que todo torneio com $n$ vértices tem um caminho hamiltoniano direcionado, passando por todos os vértices, ainda que não precise ter um ciclo hamiltoniano. Um torneio tem um ciclo hamiltoniano exatamente quando é fortemente conexo.
