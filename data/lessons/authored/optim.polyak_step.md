# O tamanho do passo de Polyak

O passo de Polyak usa uma estimativa do valor ótimo para definir o passo. Ele elimina o ajuste fino que um cronograma decrescente simples exige.

## O ótimo desconhecido

A fórmula do passo divide a lacuna até o ótimo estimado pelo quadrado da norma do subgradiente. A estimativa pode ser o melhor valor observado até o momento.

## A fórmula do passo

Uma lacuna maior resulta em um passo mais longo, e um subgradiente maior resulta em um passo mais curto. O passo é exatamente a distância que alcançaria o alvo ao longo da direção escolhida.

## O teste de parada

Quando o melhor valor está dentro da tolerância da estimativa, o método para. A lacuna também fornece um certificado de quase otimalidade.

Para verificar seu entendimento, calcule a lacuna de valor, compare o novo valor com o melhor e subtraia o melhor valor da estimativa.

A estimativa não deve ficar abaixo do ótimo verdadeiro. Uma estimativa menor torna o passo longo demais e pode desestabilizar o método.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a convergir, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
