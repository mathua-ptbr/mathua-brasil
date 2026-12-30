# Hashing universal

O hashing universal escolhe uma função de hash ao acaso de uma família com um limite de colisão demonstrado. A aleatoriedade substitui o conhecimento que o adversário tem da função.

## A família

Para um primo p e um tamanho de tabela m, as funções a x mais b módulo p, e então módulo m, formam uma família universal quando a é diferente de zero.

## Probabilidade de colisão

Para quaisquer duas chaves distintas, a probabilidade de que um membro aleatório da família colida é no máximo um sobre m. Esse limite é o que torna o comprimento esperado da cadeia constante.

## Escolha dos parâmetros

O primo deve ser maior que todas as chaves, e o par de parâmetros varia sobre p vezes p menos um escolhas. Amostrar uniformemente desse conjunto é toda a implementação.

Para verificar sua compreensão, escolha um primo, fixe duas chaves e limite as chaves.

O hashing universal torna o comportamento no pior caso improvável em vez de impossível, e o limite de colisão é sua única promessa.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
