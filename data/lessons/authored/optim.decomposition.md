# Decomposição

A decomposição divide um problema grande em subproblemas que estão acoplados por poucas restrições. Os preços sobre essas restrições coordenam os subproblemas.

## Blocos

As variáveis se dividem em grupos que aparecem em restrições separadas. Apenas algumas linhas ligam os grupos, e essas linhas são o acoplamento.

## Coordenação

O problema mestre escolhe os preços e cada subproblema resolve seu próprio bloco. Os preços são atualizados até que as decisões dos subproblemas concordem com as linhas de acoplamento.

## Preços duais

Um preço é o preço sombra de uma linha de acoplamento. Um preço positivo indica aos subproblemas que usem menos do recurso compartilhado.

Para verificar seu entendimento, identifique blocos independentes, defina preços e leia um preço sombra.

A decomposição substitui uma única resolução grande por muitas resoluções pequenas e um laço de preços.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
