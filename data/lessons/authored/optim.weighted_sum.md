# Escalarização por soma ponderada

Uma soma ponderada transforma vários objetivos em um só, atribuindo um peso a cada um. Minimizar a soma retorna um ponto na fronteira.

## A escalarização

O objetivo combinado é a soma de cada peso multiplicado pelo seu objetivo. Minimizá-lo para pesos positivos retorna um ponto Pareto ótimo.

## Pontos suportados

Todo ótimo de soma ponderada é Pareto ótimo, mas nem todo ponto Pareto é o ótimo de alguma soma ponderada. Pontos escondidos em uma parte não convexa da fronteira são não suportados.

## Pesos e trade-offs

Ao longo de uma fronteira suave, a razão entre dois pesos é igual ao negativo da inclinação entre os objetivos. Os pesos, portanto, codificam uma taxa de troca local.

Para verificar seu entendimento, forme uma soma ponderada, reconheça um ponto suportado e leia uma inclinação.

Uma soma ponderada é simples e rápida, e não consegue enxergar a parte não convexa de uma fronteira.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
