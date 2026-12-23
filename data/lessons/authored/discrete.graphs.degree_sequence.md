# Sequências de graus

A **sequência de graus** de um grafo é a lista dos graus de seus vértices, geralmente escrita em ordem não crescente. Ela registra quantas arestas incidem em cada vértice, sem registrar quais vértices são esses.

## Leitura de uma sequência de graus

Escrever a sequência em ordem não crescente a torna canônica, de modo que dois grafos com a mesma sequência podem ser comparados diretamente. Para \(K_{2,3}\), os dois vértices da parte menor têm grau três cada um e os três da parte maior têm grau dois cada um, então a sequência é \(3, 3, 2, 2, 2\).

A sequência é um invariante, não uma descrição completa: grafos não isomorfos podem compartilhar uma mesma sequência, portanto uma sequência de graus coincidente não prova que dois grafos são iguais.

## O lema do aperto de mãos

Cada aresta contribui com um para o grau de cada uma de suas duas extremidades, então os graus somam o dobro do número de arestas: \(\sum_v \deg(v) = 2\lvert E \rvert\). Para a sequência acima, a soma é doze, então o grafo tem seis arestas, o que confere com \(2 \cdot 3 = 6\).

Uma consequência é que o número de graus ímpares é par, pois a soma é par. Uma sequência com um número ímpar de entradas ímpares não pode ser a sequência de graus de nenhum grafo, o que constitui o primeiro teste de viabilidade.

## Viabilidade

O algoritmo de **Havel–Hakimi** decide se uma sequência é gráfica: tome o maior grau \(d\), conecte esse vértice aos \(d\) seguintes maiores, remova-o e repita; a sequência é gráfica exatamente quando o processo termina em todos zeros.

Para \(3, 3, 2, 2, 2\): conecte o primeiro vértice aos três seguintes, restando \(2, 1, 1, 2\); reordene para \(2, 2, 1, 1\); conecte e continue, e o processo chega a zeros. Para \(3, 3, 3, 1\), o mesmo procedimento falha, e nenhum grafo tem essa sequência; o teste do aperto de mãos passa nesse caso, então a viabilidade exige o algoritmo mais forte.
