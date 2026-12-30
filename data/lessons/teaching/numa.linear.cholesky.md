# Fatoração de Cholesky

## Matrizes Simétricas Definidas Positivas

Uma matriz simétrica é definida positiva quando todo vetor não nulo v satisfaz v^T A v > 0. Essa condição garante que todos os autovalores são positivos e que a matriz possui um fator de raiz quadrada com entradas reais.

A definitude positiva é o que torna a fatoração de Cholesky confiável. A eliminação de Gauss ainda pode ser aplicada, mas a estrutura especial nos permite reduzir o trabalho pela metade e evitar a busca por pivôs.

Na prática, uma matriz frequentemente é definida positiva porque é uma matriz de Gram ou uma matriz de covariância. Essas construções fazem com que a forma quadrática seja uma soma de quadrados, que é positiva a menos que o vetor seja nulo.

## O Fator de Cholesky

A fatoração escreve A = L L^T com L triangular inferior e entradas diagonais positivas. Para uma matriz dois por dois, a primeira entrada diagonal é a raiz quadrada de a, e a entrada fora da diagonal é b dividido por essa raiz.

A entrada diagonal restante é a raiz quadrada de c menos o quadrado do fator fora da diagonal. Toda quantidade sob uma raiz quadrada é positiva quando A é definida positiva, de modo que o algoritmo não precisa de nenhuma estratégia especial de pivô.

Como apenas um triângulo é armazenado, o método usa cerca da metade da memória e da metade da aritmética de uma fatoração LU geral. O fator é único uma vez que se exige que a diagonal seja positiva.

## Resolvendo com o Fator

Um sistema linear é resolvido em duas passagens triangulares. Primeiro resolve-se L y = b por substituição direta, depois resolve-se L^T x = y por substituição regressiva.

Cada passagem custa O(n^2) operações, de modo que a fatoração domina o custo total. Reutilizar o fator é, portanto, valioso quando vários lados direitos compartilham a mesma matriz.

O mesmo fator também fornece um determinante barato, o produto dos quadrados das entradas diagonais, e um teste para a definitude positiva. Se uma entrada diagonal não for positiva, a matriz não é definida positiva.
