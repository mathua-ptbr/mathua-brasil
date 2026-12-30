# O Complemento de um Grafo

**Complemento:** Para um grafo simples $G$ com $n$ vértices, o complemento $\overline{G}$ tem o mesmo conjunto de vértices e exatamente as arestas que $G$ não possui. Sua contagem de arestas é $\binom{n}{2} - |E(G)|$.

## Arestas que não estão lá

O complemento registra a ausência em vez da presença. Um par de vértices é adjacente em $\overline{G}$ exatamente quando não é adjacente em $G$. Tomar o complemento duas vezes retorna o grafo original. A construção transforma perguntas sobre conjuntos independentes em perguntas sobre cliques, porque um conjunto independente em $G$ é um clique em $\overline{G}$.

## Resolvido: o complemento de P_4

1. O caminho $P_4$ tem 4 vértices e 3 arestas.
2. Um grafo com 4 vértices tem $\binom{4}{2} = 6$ arestas possíveis.
3. Então $\overline{P_4}$ tem $6 - 3 = 3$ arestas: as duas diagonais e a aresta que une os extremos.

Em geral, o complemento de $P_4$ é novamente um caminho, então $P_4$ é autocomplementar.

## Grafos autocomplementares

Um grafo é autocomplementar quando é isomorfo ao seu complemento, o que o obriga a ter exatamente metade das arestas possíveis. $P_4$ é o menor exemplo. Grafos autocomplementares existem apenas quando $n \equiv 0$ ou $1 \pmod 4$, porque $\binom{n}{2}$ deve ser par. O complemento é uma fonte barata de invariantes: um grafo e seu complemento compartilham o mesmo grupo de automorfismos.
