# Caminhos, Ciclos e Conexidade

Um grafo é mais do que um amontoado de arestas: o que importa é como os vértices se ligam entre si. Esta aula define caminhadas, caminhos e ciclos, e depois os usa para dizer quando um grafo se mantém unido e quão distantes dois vértices estão.

## Caminhadas, Trilhas e Caminhos

Uma **caminhada** é uma sequência de vértices \(v_0, v_1, \dots, v_k\) em que cada par consecutivo é unido por uma aresta. Vértices e arestas podem se repetir. O **comprimento** de uma caminhada é o seu número de arestas, \(k\).

- Uma **trilha** é uma caminhada sem aresta repetida.
- Um **caminho** é uma caminhada sem vértice repetido (exceto que uma caminhada fechada que retorna ao seu início é um **circuito**, e um circuito sem outra repetição é um **ciclo**).

Por exemplo, no grafo com arestas \(\{A-B, B-C, C-D\}\), a sequência \(A-B-C-D\) é um caminho de comprimento 3. A sequência \(A-B-A\) é uma caminhada, mas não um caminho, porque \(A\) se repete.

## Grafos Conexos e Componentes

Um grafo é **conexo** se existe um caminho entre cada par de vértices, e **desconexo** caso contrário. Uma **componente conexa** (ou apenas componente) é uma peça conexa maximal: um vértice sem nenhuma aresta é sua própria componente, um **vértice isolado**.

Por exemplo, o grafo com arestas \(\{A-B, B-C, C-D\}\) é conexo: todo vértice alcança qualquer outro ao longo da cadeia. O grafo com arestas \(\{A-B, C-D\}\) é desconexo, com duas componentes \(\{A, B\}\) e \(\{C, D\}\). Não há caminho de \(A\) até \(D\) nele.

## Distância e Caminhos Mais Curtos

A **distância** \(d(u, v)\) entre dois vértices é o comprimento do caminho mais curto que os une. Se não existe caminho, a distância é indefinida: escrevemos **nenhum**.

Por exemplo, com arestas \(\{A-B, B-C, C-D\}\), a distância de \(A\) até \(D\) é 3, pelo único caminho mais curto \(A-B-C-D\). Com arestas \(\{A-B, C-D\}\), não há caminho de \(A\) até \(D\), então a resposta é nenhum.
