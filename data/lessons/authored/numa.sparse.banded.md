# Armazenamento em faixa

Uma matriz em faixa tem todos os elementos não nulos dentro de uma distância fixa da diagonal. Armazenar apenas essa faixa transforma um arranjo n por n em um retângulo de largura p+q+1.

## A faixa

A largura de faixa inferior p e a largura de faixa superior q limitam os deslocamentos que podem ser não nulos. A faixa contém no máximo (p+q+1)n entradas.

## Eliminação

A decomposição LU sem pivoteamento preserva a faixa, de modo que os fatores cabem no mesmo retângulo. O pivoteamento dentro da faixa a mantém; o pivoteamento fora a destrói.

## Custo

A eliminação em faixa custa O(n p ao quadrado) quando p e q são comparáveis. Isso é linear em n para uma faixa fixa.

Para verificar sua compreensão, leia as larguras de faixa, preserve a faixa e conte o trabalho de eliminação.

A faixa é uma promessa que a matriz faz e que o pivoteamento pode quebrar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
