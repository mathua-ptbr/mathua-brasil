# Métodos sem matriz

Um método sem matriz nunca forma a matriz. Ele pede produtos com vetores e constrói a solução a partir desses produtos.

## Apenas produtos

O método dos gradientes conjugados precisa de um produto por iteração e algumas atualizações de vetores. A matriz pode, portanto, ser uma função que calcula o produto sob demanda.

## Iterações

O método converge em no máximo a dimensão do problema em aritmética exata. Na prática, o número de iterações depende do número de condição.

## Memória

Apenas alguns vetores são armazenados. Uma fatoração armazenaria uma matriz que pode não caber, então a economia de memória é o ponto central.

Para verificar seu entendimento, conte os produtos, limite as iterações exatas e conte os vetores.

Métodos sem matriz substituem armazenamento por multiplicação repetida.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
