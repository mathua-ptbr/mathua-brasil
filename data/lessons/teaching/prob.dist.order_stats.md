# Estatísticas de ordem

**Estatísticas de ordem:** Para observações $X_1, \dots, X_n$, os valores ordenados $X_{(1)} \le \cdots \le X_{(n)}$ são as estatísticas de ordem. O máximo é $X_{(n)}$ e o mínimo é $X_{(1)}$.

## Ordenando a amostra

As estatísticas de ordem registram as posições das observações em vez de seus rótulos. O máximo e o mínimo são os membros mais utilizados, e suas distribuições são simples para observações independentes. O indicador de que o máximo é no máximo um limiar torna-se a interseção dos indicadores de que cada observação é no máximo esse limiar, e é daí que vem a estrutura de produto.

## Exemplo resolvido: o máximo de uniformes

Se as observações são independentes e uniformes no intervalo unitário, então o máximo é no máximo $x$ exatamente quando todas elas são, de modo que sua função de distribuição é $x^n$. Para três observações, a probabilidade de que o máximo seja no máximo um meio é $(1/2)^3 = 0,125$. O máximo é empurrado em direção a um à medida que a amostra cresce, porque ele deve exceder todas as observações.

## O mínimo e a densidade

O mínimo excede um limiar exatamente quando todas as observações o excedem, de modo que sua função de distribuição é $(1 - x)^n$ no intervalo unitário. Derivar a função de distribuição de uma estatística de ordem fornece sua densidade, que para o máximo é $n x^{n-1}$. Essas fórmulas são a base de testes e estimadores que dependem de extremos em vez de médias.
