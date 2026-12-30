# Pré-condicionadores

Um pré-condicionador aproxima a matriz bem o suficiente para que um solucionador iterativo convirja em poucos passos, mas permaneça barato de aplicar. Ele altera o condicionamento da iteração sem alterar a solução.

## À esquerda e à direita

Um pré-condicionador à esquerda atua sobre o resíduo; um à direita atua sobre a atualização. Problemas simétricos precisam de um pré-condicionador dividido para preservar a simetria.

## Jacobi

O pré-condicionador diagonal divide cada entrada do resíduo pela entrada diagonal correspondente. Ele custa uma operação vetorial e remove escalonamentos simples.

## Medida de qualidade

O número de condição de \(M^{-1}A\) governa o número de iterações. Reduzir esse número por um fator de quatro aproximadamente divide o número de passos pela metade.

Para verificar seu entendimento, escolha o lado, leia a diagonal e forme a matriz pré-condicionada.

Um pré-condicionador é julgado pelo condicionamento que deixa para trás e pelo custo que acrescenta.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
