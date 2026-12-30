# Interpolação baricêntrica

A interpolação baricêntrica escreve o polinômio interpolador como uma média ponderada dos valores dos dados. Os pesos dependem apenas dos nós.

## Pesos baricêntricos

Para os nós \(x_i\), o peso baricêntrico é \(w_i=1/\prod_{j\ne i}(x_i-x_j)\). Para nós igualmente espaçados, o valor absoluto do seu denominador é \(i!(n-i)!\).

Os pesos codificam a geometria dos nós. Alterar os valores dos dados não altera os pesos.

Apenas as razões entre os pesos importam, de modo que um fator de escala comum pode ser descartado.

## Cálculo em um nó

Em um nó \(x_k\), o interpolador é igual ao valor dos dados \(y_k\). A fórmula baricêntrica evita uma divisão por zero tomando o limite.

Entre os nós, o interpolador é uma média ponderada de todos os valores dos dados. Próximo a um nó, o peso desse nó domina.

A forma baricêntrica é estável para calcular porque não constrói os coeficientes do polinômio.

## Grau e número de nós

Um polinômio de grau \(n\) tem \(n+1\) coeficientes, portanto precisa de \(n+1\) nós distintos para ser determinado de forma única.

Mais nós nem sempre significam uma aproximação melhor. A interpolação de grau elevado em nós igualmente espaçados pode oscilar.

A interpolação baricêntrica é uma forma de calcular o polinômio, não uma solução para uma distribuição ruim de nós.
