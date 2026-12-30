# Subgrafos e Subgrafos Induzidos

**Subgrafo:** Um grafo $H$ é um subgrafo de $G$ quando $V(H) \subseteq V(G)$ e $E(H) \subseteq E(G)$. Um subgrafo gerador mantém todos os vértices. Um subgrafo induzido $G[S]$ mantém um conjunto de vértices $S$ e todas as arestas de $G$ cujas duas extremidades pertencem a $S$.

## Mantendo vértices ou arestas

Há duas maneiras diferentes de reduzir um grafo. Excluir arestas mantém todos os vértices e produz um subgrafo gerador; excluir vértices remove os vértices e todas as suas arestas incidentes. Um subgrafo induzido é determinado inteiramente pelo seu conjunto de vértices, pois nenhuma aresta dentro de $S$ pode ser descartada.

## Resolvido: induzido versus gerador

1. Comece com o quadrado $C_4$ sobre os vértices 1, 2, 3 e 4.
2. Subgrafo gerador: mantenha todos os quatro vértices e apenas as arestas 12 e 34. O resultado são duas arestas disjuntas.
3. Subgrafo induzido sobre $S = \{1,2,3\}$: mantenha as arestas 12 e 23, pois 13 não é uma aresta de $C_4$. O resultado é o caminho $P_3$.

Assim, o mesmo conjunto de vértices pode sustentar subgrafos diferentes, e "induzido" fixa quais arestas sobrevivem.

## Exclusão e contenção

Excluir um vértice $v$ é escrito $G - v$, e isso remove $v$ e todas as arestas incidentes a ele. Excluir uma aresta $e$ é escrito $G - e$ e mantém todos os vértices. Um subgrafo é próprio quando não é o grafo inteiro. Essas operações são os blocos de construção da conectividade: um vértice de corte é um vértice cuja exclusão aumenta o número de componentes, e uma ponte é uma aresta cuja exclusão faz o mesmo.
