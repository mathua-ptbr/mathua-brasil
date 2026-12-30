# Teorema de Kuratowski

**Teorema de Kuratowski:** Um grafo finito é planar se e somente se não contém uma subdivisão de $K_5$ ou de $K_{3,3}$. Esses dois grafos são o grafo completo com cinco vértices e o grafo bipartido completo com três vértices de cada lado.

## Subdivisões

Uma subdivisão de um grafo substitui uma aresta por um caminho cujos vértices internos são novos e têm grau dois. A subdivisão não cria nem destrói uma imersão planar: esticar uma aresta não pode fazer um desenho se cruzar, e encurtar um caminho de volta a uma aresta não pode remover um cruzamento. O teorema de Kuratowski diz, portanto, que os dois grafos são as únicas obstruções a menos de subdivisão, e que todo grafo não planar esconde um deles.

## Resolvido: por que $K_{3,3}$ não é planar

Suponha que $K_{3,3}$ fosse planar. Ele tem $n = 6$ vértices e $m = 9$ arestas. Uma imersão planar com $n$ vértices e $m$ arestas satisfaz $m \le 3n - 6$ quando $n \ge 3$, o que dá $9 \le 12$, então a cota bruta não resolve a questão. A cota mais precisa para grafos bipartidos resolve: um grafo planar sem triângulos tem toda face com comprimento pelo menos quatro, logo $2m \ge 4f$. Com a fórmula de Euler $n - m + f = 2$, isso dá $m \le 2n - 4 = 8$, e $9 > 8$ é a contradição. Portanto, $K_{3,3}$ não é planar.

## Subdivisões e menores proibidos

O teorema é frequentemente enunciado em termos de menores em vez de subdivisões. O teorema de Wagner diz que um grafo é planar exatamente quando não tem nem $K_5$ nem $K_{3,3}$ como menor. Os dois enunciados são equivalentes porque um grafo contém uma subdivisão de $H$ exatamente quando tem um menor $H$ cujos vértices de ramificação têm grau pelo menos três, e para $K_5$ e $K_{3,3}$ as duas condições coincidem.
