# Somas de inteiros consecutivos

Muitos inteiros são somas de dois ou mais inteiros positivos consecutivos. O obstáculo é exatamente uma potência de dois.

## Divisores ímpares

O número de maneiras de escrever n como uma soma de inteiros positivos consecutivos é igual ao número de divisores ímpares de n. Excluindo a soma de um único termo, restam os divisores ímpares maiores que 1. Este é o princípio de contagem por trás da família.

## O bloco mais curto

Um bloco de comprimento k começa em a e termina em a mais k menos 1. Sua soma é k vezes 2a mais k menos 1 dividido por 2. Para encontrar o bloco mais curto, teste k a partir de 2, aumentando até que a seja um inteiro positivo.

## Potências de dois

Um inteiro positivo é uma soma de dois ou mais inteiros positivos consecutivos exatamente quando não é uma potência de dois. As potências de dois não têm divisor ímpar maior que 1. Todo outro inteiro tem pelo menos uma representação desse tipo.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
