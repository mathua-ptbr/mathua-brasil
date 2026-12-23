# Representação de Zeckendorf

O teorema de Zeckendorf escreve todo número inteiro positivo de forma única como uma soma de números de Fibonacci não consecutivos. A escolha gulosa do maior número de Fibonacci produz a representação.

## O teorema

Use \(F_2=1,F_3=2,\ldots\) e proíba índices consecutivos. Todo número inteiro positivo tem exatamente uma soma desse tipo.

## O algoritmo guloso

Tome o maior número de Fibonacci que não excede o resto, subtraia-o e repita. A diferença deixada é sempre menor que o número de Fibonacci anterior, então os índices não podem ser consecutivos.

## Unicidade

Duas representações difeririam no maior índice usado por uma e não pela outra. A soma restante é, então, pequena demais para alcançar esse número de Fibonacci, o que é uma contradição.

Para verificar seu entendimento, liste os números de Fibonacci, tome o maior termo e compare os maiores termos.

A representação de Zeckendorf é um sistema de numeração com valores posicionais de Fibonacci e uma regra de não consecutividade dos dígitos. Seu algoritmo guloso é ótimo porque os números de Fibonacci crescem rápido o suficiente.
