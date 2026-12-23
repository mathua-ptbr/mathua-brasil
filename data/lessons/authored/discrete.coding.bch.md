# Códigos BCH

Os códigos BCH são códigos cíclicos cujo polinômio gerador tem um conjunto projetado de raízes consecutivas. A distância projetada garante um limite inferior para a distância mínima.

## Estrutura cíclica

Um deslocamento cíclico de uma palavra-código é outra palavra-código. O código é um ideal em um anel de polinômios módulo \(x^n-1\), gerado por um único polinômio.

## Distância projetada

Se o gerador tem \(d-1\) potências consecutivas de um elemento primitivo como raízes, a distância mínima é pelo menos \(d\).

## Decodificação

As síndromes calculam o valor do polinômio recebido nas raízes projetadas. A decodificação de Berlekamp-Massey ou de Peterson então localiza os erros.

Para verificar sua compreensão, desloque uma palavra-código, conte as raízes consecutivas e calcule as síndromes.

Os códigos BCH transformam um padrão algébrico de raízes em uma garantia de distância. A distância projetada muitas vezes é atingida exatamente para comprimentos pequenos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
