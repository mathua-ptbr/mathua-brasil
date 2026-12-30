# A Transformada Rápida de Fourier

## Raízes da Unidade

A transformada discreta de Fourier calcula o valor de um polinômio nas raízes complexas da unidade. Essas raízes têm uma simetria especial: elevar uma raiz ao quadrado resulta em outra raiz de ordem metade.

A simetria permite que uma transformada de comprimento n seja dividida em duas transformadas de comprimento n/2. Uma trata das amostras de índice par e a outra trata das amostras de índice ímpar.

A divisão é repetida recursivamente até que as transformadas tenham comprimento um. Nesse ponto, a transformada é apenas a própria amostra, e os resultados são combinados no caminho de volta.

## Dividir e Conquistar

A etapa de combinação multiplica a transformada ímpar por um fator de rotação e então soma ou subtrai as duas metades. Esta é a operação borboleta.

Cada estágio da recursão realiza n/2 borboletas. O número total de estágios é o logaritmo na base dois de n, de modo que o trabalho é n log n em vez de n ao quadrado.

A transformada é invertida trocando-se o sinal do expoente e dividindo-se por n. A mesma estrutura de borboleta serve para ambas as direções.

## Contagem de Operações

Uma transformada direta de comprimento n precisa de cerca de n ao quadrado multiplicações complexas. A transformada rápida reduz isso para cerca de n log na base dois de n multiplicações, mais um número semelhante de adições.

Para um comprimento de mil e vinte e quatro, a economia é de aproximadamente um fator de cem. É por isso que a transformada rápida tornou práticos os métodos espectrais e o processamento digital de sinais.

A transformada é geralmente implementada de forma iterativa, com uma permutação de inversão de bits no início. A forma iterativa evita a sobrecarga da recursão e usa a mesma pequena rotina de borboleta em cada estágio.
