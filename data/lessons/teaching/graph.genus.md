# Gênero de um grafo

**Gênero:** O gênero de um grafo é o menor número de alças que uma superfície precisa ter para que o grafo possa ser imerso nela sem cruzamentos. A esfera tem gênero zero, o toro tem gênero um, e cada alça acrescenta uma unidade.

## Superfícies de imersão

Uma imersão desenha os vértices como pontos e as arestas como curvas que se encontram apenas nas extremidades compartilhadas. Um grafo planar é imerso na esfera, portanto seu gênero é zero. Um grafo que não pode ser desenhado no plano sem cruzamentos pode ser imerso no toro, que é a esfera com uma alça, e o gênero conta o menor número de alças que é suficiente. O gênero é uma medida de quão distante o grafo está de ser planar.

## Resolvido: K_5 no toro

$K_5$ é não planar, então seu gênero é pelo menos um. Ele é imerso no toro, que tem característica de Euler $2 - 2g = 0$. Com $n = 5$ vértices e $m = 10$ arestas, a fórmula de Euler em uma superfície, $n - m + f = 2 - 2g$, fornece o número de faces como $f = 2 - 2g - n + m = 0 - 5 + 10 = 5$. Cinco faces é consistente com uma imersão no toro, então o gênero de $K_5$ é um. A mesma superfície comporta $K_6$ e $K_7$.

## Fórmulas de gênero

O grafo completo $K_n$ tem gênero $\lceil (n-3)(n-4)/12 \rceil$ para $n \ge 3$, que é um para $n = 5, 6, 7$ e dois para $n = 8$. O grafo bipartido completo $K_{a,b}$ tem gênero $\lceil (a-2)(b-2)/4 \rceil$, que é um para $K_{3,3}$. Grafos planares e ciclos têm gênero zero. Em uma superfície de gênero $g$, a cota para as arestas de um grafo simples é $m \le 3(n + 2g - 2)$.
