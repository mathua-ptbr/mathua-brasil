# Quicksort

O quicksort particiona um vetor em torno de um pivô e, em seguida, ordena os dois lados recursivamente. Seu tempo de execução esperado é linearítmico, e seu pior caso é quadrático.

## Particionamento

Uma passagem de particionamento move todo elemento menor que o pivô para a sua esquerda e todo elemento maior para a sua direita. O pivô então fica em sua posição final.

## Custo esperado

Com pivôs aleatórios, a recorrência é \(T(n)=2T(n/2)+O(n)\), o que dá tempo esperado \(O(n\log n)\). Divisões equilibradas são típicas, não garantidas.

## Pior caso

Um vetor já ordenado com o primeiro elemento como pivô separa um elemento por passagem, de modo que a recorrência degenera para \(T(n)=T(n-1)+O(n)\).

Para verificar seu entendimento, mova os elementos menores para a esquerda, escreva a recorrência e identifique a divisão degenerada.

O quicksort é rápido em expectativa porque pivôs aleatórios equilibram a recursão com alta probabilidade. O pior caso determinístico é o motivo pelo qual implementações de produção aleatorizam ou amostram três pivôs.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um erro de sinal ou de ordem das operações, não uma aproximação.
