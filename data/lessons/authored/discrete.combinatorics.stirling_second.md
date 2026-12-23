# Números de Stirling do segundo tipo

## Partições em blocos

O número de Stirling do segundo tipo \(S(m,n)\) conta as maneiras de dividir um conjunto de \(m\) itens distintos em exatamente \(n\) grupos não vazios, em que os grupos não são rotulados. Dividir três itens em dois grupos dá \(S(3,2) = 3\).

Os grupos não serem rotulados é a única diferença em relação à contagem de funções sobrejetoras: uma função sobrejetora com \(n\) imagens rotula os grupos por qual imagem é atingida.

## A recorrência

Toda partição de \(m\) itens em \(n\) blocos ou coloca o último item em um bloco sozinho, ou o adiciona a um dos blocos já existentes:

\[S(m,n) = S(m-1,n-1) + n\,S(m-1,n).\]

Os valores iniciais são \(S(m,1) = 1\) e \(S(m,m) = 1\), e a recorrência calcula todos os valores apenas com números inteiros.

## Relação com funções sobrejetoras

Rotular os \(n\) blocos pode ser feito de \(n!\) maneiras, então o número de funções sobrejetoras é \(n!\,S(m,n)\), que é outra forma de escrever a soma por inclusão-exclusão do conceito anterior. As duas fórmulas coincidem porque contam os mesmos objetos, com os rótulos mantidos e descartados.
