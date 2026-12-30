# Coloração de Arestas

**Coloração de arestas:** Uma atribuição de cores às arestas de modo que arestas que compartilham um vértice recebam cores diferentes. O número cromático de arestas $\chi'(G)$ é o menor número de cores necessário. Ele satisfaz $\Delta \le \chi' \le \Delta + 1$, em que $\Delta$ é o grau máximo.

## Colorir arestas, não vértices

A coloração de arestas é a coloração de vértices do grafo de linha, mas a estrutura fornece um limite muito mais justo. Toda aresta em um vértice precisa de uma cor diferente, logo $\chi' \ge \Delta$. O teorema de Vizing afirma que uma cor extra sempre é suficiente, o que divide os grafos em classe 1 ($\chi' = \Delta$) e classe 2 ($\chi' = \Delta + 1$).

## Resolvido: grafos completos e ciclos

1. $K_4$ tem $\Delta = 3$ e $\chi' = 3$: uma tabela de confrontos de quatro jogadores em três rodadas.
2. $K_5$ tem $\Delta = 4$, mas $\chi' = 5$, o exemplo clássico de classe 2.
3. Um ciclo par tem $\chi' = 2$; um ciclo ímpar tem $\chi' = 3$.
4. A estrela $K_{1,4}$ tem $\chi' = 4$, porque todas as quatro arestas se encontram no centro.

## Teorema de Vizing

Vizing provou que $\chi' \le \Delta + 1$ para todo grafo simples, e ambos os valores ocorrem. Decidir se um grafo é de classe 1 é NP-difícil em geral. Para grafos bipartidos, o teorema de coloração de arestas de König fornece o valor exato $\chi' = \Delta$, e é por isso que problemas de horários e escalonamento em grafos bipartidos são tratáveis.
