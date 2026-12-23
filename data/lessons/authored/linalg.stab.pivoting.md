# Estratégias de pivoteamento

O pivoteamento reordena linhas ou colunas durante a eliminação para manter os multiplicadores pequenos. O pivoteamento parcial é o compromisso padrão entre estabilidade e custo.

## Parcial

Em cada coluna, escolha a maior entrada disponível naquela coluna como pivô. Isso garante multiplicadores com módulo não maior que um.

## Completo

O pivoteamento completo busca em toda a submatriz restante. Ele proporciona estabilidade mais forte ao custo de mais comparações.

## Permutações

As trocas de linhas são registradas como uma matriz de permutação. A fatoração se torna P A igual a L U, e a permutação é aplicada na resolução.

Para verificar seu entendimento, percorra a coluna, percorra a submatriz e registre as trocas.

O pivoteamento é uma busca por um multiplicador pequeno, e o escopo da busca é a escolha de projeto.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
