# Ordenação por intercalação (merge sort)

A ordenação por intercalação divide o vetor ao meio, ordena cada metade e intercala as duas sequências ordenadas. Em todos os casos o custo é de tempo linearítmico e a intercalação é estável.

## Dividir e intercalar

O vetor é dividido ao meio até que as sequências tenham comprimento um. Em seguida, uma intercalação linear combina duas sequências ordenadas tomando repetidamente o menor elemento da frente.

## A recorrência

Dividir em metades iguais dá \(T(n)=2T(n/2)+O(n)\), que o teorema mestre resolve para \(O(n\log n)\).

## Estabilidade

Tomar o elemento da esquerda em caso de empate preserva a ordem original das chaves iguais, de modo que a ordenação por intercalação é estável sem comparações extras.

Para verificar seu entendimento, divida o vetor ao meio, escreva a recorrência da divisão e desempate sempre para a esquerda.

A ordenação por intercalação troca o vetor extra de uma intercalação por um limite garantido. Essa garantia é o motivo pelo qual ela é a alternativa quando o pior caso do quicksort é inaceitável.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
