# Decomposição de Benders

A decomposição de Benders mantém as variáveis inteiras difíceis em um problema mestre e as contínuas em um subproblema. Cada resolução do subproblema adiciona um corte ao mestre.

## Variáveis complicadoras

Fixar as variáveis complicadoras deixa um subproblema fácil de resolver. Seu valor ótimo é uma função das variáveis fixadas.

## O corte

O dual do subproblema fornece um hiperplano de suporte dessa função valor. O mestre adiciona o hiperplano como um corte linear.

## A sequência do mestre

O mestre minimiza o modelo de cortes, então o subproblema avalia o ponto escolhido e adiciona outro corte. O processo termina quando o valor do modelo encontra o valor do subproblema.

Para verificar seu entendimento, fixe as variáveis do mestre, calcule os multiplicadores duais e compare o valor do mestre com o valor do subproblema.

Os cortes são válidos para todo ponto viável do mestre. Os cortes de viabilidade mantêm o mestre longe de pontos em que o subproblema não tem solução.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
