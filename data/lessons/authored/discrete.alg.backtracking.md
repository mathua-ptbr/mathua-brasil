# Backtracking

O backtracking explora uma árvore de decisões em profundidade e abandona um ramo assim que sua atribuição parcial viola uma restrição. É uma busca exaustiva com poda antecipada.

## A árvore de busca

Cada nível fixa uma decisão. Um nó é uma atribuição parcial, e uma folha é ou uma solução completa ou um beco sem saída.

## A poda

Uma atribuição parcial que já viola uma restrição não pode ser completada, então toda a subárvore é ignorada. Uma boa poda decide se o backtracking é viável na prática.

## As N rainhas

Colocando as rainhas linha por linha, as restrições são a coluna e as duas diagonais. Um tabuleiro parcial com duas rainhas se atacando é podado imediatamente.

Para verificar sua compreensão, fixe uma decisão por nível, detecte uma restrição violada e coloque linha por linha.

O backtracking é completo porque explora todo ramo que sobrevive à poda. Seu custo é governado por quão cedo as restrições falham.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
