# Fibonacci e a fórmula de Binet

A sequência de Fibonacci começa com dois uns, e cada termo seguinte é a soma dos dois anteriores. A recorrência é simples o bastante para ser executada à mão, e a fórmula de Binet fornece os mesmos termos na forma fechada.

## A recorrência

A sequência é definida por \(F_1 = 1\), \(F_2 = 1\) e \(F_k = F_{k-1} + F_{k-2}\) para \(k \ge 3\). Os primeiros termos são 1, 1, 2, 3, 5, 8, 13 e 21.

Calcular um termo significa avançar a partir dos dois valores conhecidos. Cada passo usa apenas os dois termos anteriores, então a aritmética permanece pequena mesmo quando o índice cresce.

A recorrência é a maneira prática de calcular um termo específico. Ela é exata, não precisa de arredondamento e funciona para todo índice positivo.

## Termos vizinhos

Dois números de Fibonacci consecutivos determinam o próximo por adição. Se \(F_n = 13\) e \(F_{n+1} = 21\), então \(F_{n+2} = 34\).

O mesmo par também determina o termo anterior por subtração, pois \(F_{n-1} = F_{n+1} - F_n\). Com 13 e 21, o termo anterior é 8.

É por isso que uma tabela de valores de Fibonacci pode ser estendida em qualquer direção. Avançar soma, e retroceder subtrai.

## A soma dos primeiros n termos

As somas parciais têm uma identidade compacta: \(F_1 + F_2 + \cdots + F_n = F_{n+2} - 1\). Somar os cinco primeiros termos dá \(1+1+2+3+5 = 12\), e \(F_7 - 1 = 13 - 1 = 12\).

A identidade pode ser provada por indução. Somar o próximo termo a uma soma parcial desloca o lado direito exatamente por esse termo, pois \(F_{n+3} - F_{n+2} = F_{n+1}\).

A fórmula de Binet expressa a mesma sequência com potências da razão áurea. Ela é útil para estimativas e para provar identidades, enquanto a recorrência continua sendo o caminho mais limpo para um termo exato.
