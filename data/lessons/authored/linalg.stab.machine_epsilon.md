# Épsilon de máquina

O épsilon de máquina é a diferença entre um e o próximo número de ponto flutuante representável. Ele define a escala dos erros de arredondamento em cada operação.

## Valor

Em precisão dupla, o significando tem cinquenta e três bits, então a diferença em um é dois elevado a menos cinquenta e dois. O erro de arredondamento unitário é metade dessa diferença.

## Dígitos

O épsilon de máquina corresponde a cerca de dezesseis dígitos decimais. Toda subtração pode perder dígitos em proporção ao cancelamento.

## Aritmética

O erro relativo de uma única operação arredondada é limitado pelo erro de arredondamento unitário. Cálculos mais longos acumulam esses limites.

Para verificar seu entendimento, conte os bits do significando, converta para decimais e limite uma operação.

O épsilon de máquina é a taxa de câmbio entre operações aritméticas e precisão perdida.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
