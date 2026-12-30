# Limites de sequências recorrentes

Uma sequência recorrente é analisada encontrando seus pontos fixos e depois provando que a iteração se aproxima de um deles. A monotonicidade e a limitação geralmente fornecem a prova.

## Divisão pela metade

Se \(x_{n+1}=x_{n}/2\), cada passo reduz à metade a distância até zero. Partindo de \(k\), o número de passos necessários para cair abaixo de um é o número de divisões pela metade que cabem em \(k\).

## Média

Se \(x_{n+1}=(x_{n}+a)/2\), o limite resolve \(x=(x+a)/2\). O ponto fixo é \(a\), então a sequência converge para a constante que está sendo usada na média.

## Uma aplicação linear

Se \(x_{n+1}=rx_{n}+c\) com \(|r|<1\), o limite é \(c/(1-r)\). Para \(r=1/2\) o limite é \(2c\), o dobro do termo constante.

Para verificar sua compreensão, divida pela metade repetidamente, resolva a equação do ponto fixo e determine o limite.

Encontre primeiro o ponto fixo, depois prove que a iteração o atinge.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a estabilizar, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um erro de sinal ou de ordem das operações, não uma aproximação.
