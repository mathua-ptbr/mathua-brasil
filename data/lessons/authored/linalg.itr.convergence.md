# Taxas de convergência

Uma iteração estacionária converge linearmente quando seu erro diminui por um fator fixo a cada passo. O fator é o raio espectral da matriz de iteração.

## Taxa

Após k passos, o erro é limitado pelo raio espectral elevado a k vezes o erro inicial. O logaritmo do inverso fornece a taxa assintótica.

## Dígitos

O número de dígitos decimais corretos ganhos por passo é o logaritmo negativo na base dez do raio espectral. Um raio próximo de um, portanto, significa progresso lento.

## Aceleração

A aceleração de Chebyshev e os métodos de Krylov melhoram a taxa simples usando informações de iteradas anteriores. Eles não alteram o raio espectral subjacente.

Para verificar seu entendimento, eleve o raio a k, calcule o logaritmo na base dez e use iteradas anteriores.

A convergência linear é um decaimento exponencial, e o raio espectral é sua constante de decaimento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um erro de sinal ou de ordem das operações, não uma aproximação.
