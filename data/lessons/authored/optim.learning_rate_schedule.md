# Cronogramas de passo

Um cronograma de passo fixa o passo como função da iteração, por divisão, por uma escada ou por uma curva suave.

## Decaimento polinomial

O passo é o passo inicial dividido por um mais a iteração elevada a um expoente. O expoente define quão rápido o passo cai, e um expoente igual a um é o padrão comum.

## Decaimento em escada

O passo é multiplicado por um fator em marcos fixos. Entre os marcos o passo é constante, o que torna o cronograma fácil de analisar.

## Aquecimento

Uma breve fase crescente evita passos iniciais grandes quando as estimativas são ruins. O aquecimento é comum em modelos grandes e raro em problemas convexos pequenos.

Para verificar seu entendimento, calcule um passo polinomial, aplique um fator de marco e aumente o passo gradualmente.

O cronograma faz parte do algoritmo: a mesma atualização com passos diferentes é um método diferente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se estabilizar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
