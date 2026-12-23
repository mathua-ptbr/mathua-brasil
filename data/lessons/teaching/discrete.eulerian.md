# Trilhas eulerianas, ciclos hamiltonianos e testes de grau

**Circuito euleriano:** uma trilha fechada que usa cada aresta exatamente uma vez. Um grafo conexo tem um se, e somente se, todo vértice tem grau par; ele tem uma trilha euleriana (aberta) se, e somente se, zero ou dois vértices têm grau ímpar, e então a trilha vai de um ímpar ao outro. **Ciclo hamiltoniano** é uma exigência diferente: um ciclo que visita cada vértice exatamente uma vez, sem teste de grau.

## Resolvido: $K_3$ é euleriano

Considere o triângulo com vértices $A,B,C$:
1. Cada vértice tem grau 2, todos pares, e o grafo é conexo.
2. Percorra $A\to B\to C\to A$: usa cada uma das 3 arestas exatamente uma vez e retorna a $A$.
3. Essa trilha fechada é o circuito euleriano que o teste de grau par promete.

Assim, um grafo conexo com todos os graus pares sempre se fecha: ao entrar em um vértice por uma aresta não usada, sai-se por uma aresta não usada até que todas as arestas sejam gastas.

## Resolvido: uma trilha entre dois ímpares

Considere o caminho $A-B-C$ com graus 1, 2, 1:
1. Exatamente dois vértices, $A$ e $C$, têm grau ímpar; $B$ é par.
2. Comece em $A$: a única aresta não usada força $A\to B$, depois $B\to C$, usando cada aresta uma vez.
3. A trilha termina em $C$, o outro vértice ímpar, e não pode se fechar, pois $A$ não tem mais aresta não usada.

Assim, com exatamente dois ímpares, a trilha deve começar em um vértice ímpar e terminar no outro; com quatro ou mais ímpares, nenhuma trilha única cobre todas as arestas.

## Euleriano não é hamiltoniano

O grafo de Petersen é conexo com todos os vértices de grau 3, mas não tem ciclo hamiltoniano: nenhum teste de paridade de grau pode certificar um ciclo que cobre vértices. Enquanto isso, $K_{3,3}$ é bipartido, então $\chi(K_{3,3})=2$, e toda árvore também é bipartida. Em geral, questões eulerianas tratam de arestas e paridade, enquanto questões hamiltonianas e de coloração tratam de vértices e exigem argumentos separados.
