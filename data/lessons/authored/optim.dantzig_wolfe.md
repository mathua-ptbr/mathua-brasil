# Decomposição de Dantzig-Wolfe

A decomposição de Dantzig-Wolfe escreve cada bloco como uma combinação convexa de seus pontos extremos. O problema mestre então escolhe os pesos e o problema de precificação é uma otimização de bloco.

## Pontos extremos como colunas

Qualquer ponto de um bloco limitado é uma combinação convexa de seus pontos extremos. As variáveis do problema mestre são os pesos dessas combinações.

## O mestre e a precificação

O problema mestre impõe o acoplamento por meio dos pesos. A precificação maximiza o lucro reduzido sobre um bloco, que é um pequeno problema de programação linear.

## Interpretando o limitante

O problema mestre restrito limita o ótimo completo pelo lado apropriado. A diferença entre esse limitante e o melhor valor conhecido é o gap.

Para verificar seu entendimento, multiplique os pontos extremos por seus pesos, resolva o problema mestre restrito e subtraia o valor conhecido do limitante.

O problema mestre enxerga apenas os pesos. O detalhe do bloco permanece dentro da precificação, e é por isso que o método lida com modelos enormes estruturados em blocos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
