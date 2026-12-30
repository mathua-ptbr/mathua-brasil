# Teorema de Turán

**Teorema de Turán:** Entre todos os grafos com $n$ vértices que não contêm $K_{r+1}$, o número máximo de arestas é atingido pelo grafo $r$-partido completo e balanceado $T_r(n)$.

## O grafo de Turán

O grafo de Turán $T_r(n)$ tem seus $n$ vértices divididos em $r$ partes tão iguais quanto possível, com cada par em partes diferentes conectado. Ele não contém $K_{r+1}$, porque uma clique pode usar no máximo um vértice de cada parte. Sua contagem de arestas é $\lfloor (1 - 1/r) n^2 / 2 \rfloor$. Quando $r = 2$, este é o teorema de Mantel: o grafo extremal livre de triângulos é o grafo bipartido completo e balanceado.

## Resolvido: livre de K_4 em seis vértices

Tome $r = 3$ e $n = 6$. As três partes têm, cada uma, tamanho dois, e cada par em partes diferentes está conectado, dando $3 \cdot (2 \cdot 2) = 12$ arestas. O grafo não contém $K_4$, porque quatro vértices mutuamente adjacentes precisariam de quatro partes diferentes e só existem três. A fórmula do limite confirma: $\lfloor (1 - 1/3) \cdot 36 / 2 \rfloor = \lfloor 12 \rfloor = 12$.

## O limite geral e além

O teorema de Turán é o primeiro resultado extremal: ele diz que proibir um pequeno subgrafo limita a contagem de arestas e identifica o grafo extremal. A fórmula $\lfloor (1 - 1/r) n^2 / 2 \rfloor$ cresce quadraticamente em $n$ para $r$ fixo. Proibir um grafo não bipartido dá um limite quadrático semelhante, enquanto proibir um grafo bipartido permite muito mais arestas, um contraste tornado preciso pelo teorema de Erdős-Stone.
