# Teorema de Mantel

**Teorema de Mantel:** Um grafo simples sem triângulos com $n$ vértices tem no máximo $\lfloor n^2/4 \rfloor$ arestas, e o limite é atingido por um grafo bipartido completo com partes tão iguais quanto possível.

## Grafos sem triângulos

Um grafo é sem triângulos quando não contém nenhum $K_3$. Todo grafo bipartido é sem triângulos, pois um triângulo exigiria um ciclo ímpar, mas nem todo grafo sem triângulos é bipartido: o ciclo $C_5$ é o menor contraexemplo. O teorema de Mantel afirma que, entre todos os grafos sem triângulos com $n$ vértices, os bipartidos já atingem o número máximo possível de arestas.

## Resolvido: cinco vértices

Com $n = 5$ o limite é $\lfloor 25/4 \rfloor = 6$. O grafo bipartido completo $K_{2,3}$ tem partes de tamanhos dois e três, é sem triângulos e tem $2 \cdot 3 = 6$ arestas. Portanto, o limite é justo aqui. Qualquer grafo com cinco vértices e sete arestas deve conter um triângulo, pois o grau médio seria $14/5 = 2,8$, e um argumento padrão mostra que um grafo sem triângulos com essa densidade não pode existir.

## O exemplo extremal e um esboço de prova

O grafo extremal é o grafo bipartido completo cujas duas partes diferem em tamanho em no máximo uma unidade, de modo que ambas as partes têm tamanho aproximadamente $n/2$ e o número de arestas é aproximadamente $n^2/4$. Uma prova fixa um vértice $v$ e observa que seus vizinhos formam um conjunto independente, pois qualquer aresta entre eles junto com $v$ formaria um triângulo. Somando sobre os vértices e limitando os graus, obtém-se o limite $n^2/4$, que é exatamente o número de arestas do grafo bipartido completo balanceado.
