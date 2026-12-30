# Característica de Euler

**Característica de Euler:** Para um complexo celular finito, $\chi = V - E + F$, e, mais geralmente, a soma alternada do número de células em cada dimensão. Para uma superfície fechada orientável, $\chi = 2 - 2g$, em que $g$ é o gênero.

## Vértices menos arestas mais faces

A soma alternada não se altera ao subdividir um complexo celular: acrescentar um vértice a uma aresta acrescenta um vértice e uma aresta, e acrescentar uma aresta sobre uma face acrescenta uma aresta e uma face. Essa invariância é o motivo pelo qual $\chi$ pode ser calculado a partir de qualquer triangulação conveniente.

## Resolvido: o tetraedro e o toro

1. Um tetraedro tem $V = 4$, $E = 6$ e $F = 4$, logo $\chi = 4 - 6 + 4 = 2$.
2. Um toro triangulado tem $V = 9$, $E = 27$ e $F = 18$, logo $\chi = 9 - 27 + 18 = 0$.
3. Um plano projetivo triangulado tem $V = 6$, $E = 15$ e $F = 10$, logo $\chi = 1$.

## Por que é um invariante topológico

A característica de Euler é a soma alternada dos números de Betti, $\chi = b_0 - b_1 + b_2 - \cdots$, e os números de Betti não se alteram por homeomorfismo. Ela, portanto, detecta algumas diferenças: uma esfera tem $\chi = 2$, um toro tem $\chi = 0$, e nenhuma quantidade de dobramento transforma um no outro. Não é um invariante completo: o toro e a garrafa de Klein têm ambos $\chi = 0$, mas não são homeomorfos.
