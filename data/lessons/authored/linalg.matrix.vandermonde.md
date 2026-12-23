# Matrizes de Vandermonde

Uma matriz de Vandermonde tem potências de nós distintos em cada linha. Seu determinante é o produto de todas as diferenças dois a dois.

## Determinante

Para os nós x, y e z, o determinante de Vandermonde é (y menos x)(z menos x)(z menos y). A ordem dos fatores segue a ordem das linhas. Um nó repetido faz um fator ser zero e o determinante ser zero.

## Entradas

A linha i contém as potências do i-ésimo nó de 0 até n menos 1. A entrada (2,3) é o quadrado do segundo nó. A primeira coluna é sempre toda de uns.

## Posto

Nós distintos dão um determinante não nulo, então a matriz de Vandermonde quadrada tem posto completo. Nós repetidos reduzem o posto. A matriz é a matriz de coeficientes para a interpolação polinomial.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.

Uma resposta completa nomeia a relação, substitui os valores dados e enuncia o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de passar para a próxima questão.
