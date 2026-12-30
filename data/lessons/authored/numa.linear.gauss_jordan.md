# Eliminação de Gauss-Jordan

A eliminação de Gauss-Jordan reduz uma matriz aumentada à forma escalonada reduzida por linhas, de modo que a solução é lida diretamente da última coluna.

## A matriz aumentada

Escreva cada equação como uma linha, com as constantes em uma coluna extra. As operações elementares sobre linhas preservam o conjunto solução.

O objetivo é obter um pivô igual a 1 em cada coluna de variável e zeros nas demais entradas dessa coluna.

A troca de linhas é uma operação válida e pode ser necessária para trazer uma entrada não nula à posição do pivô.

## Eliminação e substituição regressiva

A eliminação de Gauss-Jordan elimina variáveis tanto acima quanto abaixo de cada pivô. O resultado não exige uma substituição regressiva separada.

O determinante é o produto dos pivôs antes da normalização, com uma mudança de sinal para cada troca de linhas.

O trabalho extra acima dos pivôs é o que distingue a eliminação de Gauss-Jordan da eliminação de Gauss comum.

## Sistemas singulares

Um pivô nulo com uma constante não nula em sua linha significa que o sistema é inconsistente. Uma linha nula de zeros significa infinitas soluções.

O determinante dos coeficientes é zero exatamente quando o sistema não tem solução única.

Um pivô próximo de zero pode causar instabilidade mesmo quando a matriz não é exatamente singular.
