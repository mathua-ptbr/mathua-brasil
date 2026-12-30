# Relaxações semidefinidas

Um programa quadrático em um vetor torna-se linear em uma matriz quando o vetor é elevado. Abandonar a condição de posto um deixa um programa semidefinido que limita o original.

## A elevação

O produto do vetor por ele mesmo é uma matriz simétrica de posto um. Toda forma quadrática no vetor torna-se uma função linear dessa matriz.

## Por que a relaxação é mais frouxa

Exige-se apenas que a matriz elevada seja semidefinida positiva, e não de posto um. Esse conjunto maior contém os pontos originais, de modo que seu ótimo só pode melhorar.

## Recuperando um vetor

Uma solução de posto um fatora-se de volta em um vetor. Uma solução de posto maior exige arredondamento, e é na etapa de arredondamento que o fator de aproximação entra.

Para verificar sua compreensão, conte as entradas de uma matriz simétrica, tome o traço da matriz elevada e verifique os menores principais.

A elevação substitui uma condição não convexa de posto por uma condição convexa de cone. O preço é uma folga entre o valor relaxado e o verdadeiro.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a fechar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
