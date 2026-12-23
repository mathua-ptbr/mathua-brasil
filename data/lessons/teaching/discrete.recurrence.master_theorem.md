# O Teorema Mestre

## A Recorrência de Divisão e Conquista

Um algoritmo de divisão e conquista divide uma entrada de tamanho n em a subproblemas menores, cada um de tamanho n/b, e gasta f(n) trabalho fora das chamadas recursivas. Seu tempo de execução obedece a uma recorrência da forma T(n) = a T(n/b) + f(n).

O teorema mestre compara o crescimento da parte recursiva com o crescimento do trabalho extra. A quantidade-chave é o log de a na base b, a taxa com que o número de subproblemas supera o tamanho decrescente da entrada.

Escreva a recorrência nessa forma padrão antes de aplicar qualquer caso. As constantes fora da recursão pertencem a f(n), e o caso base é tratado separadamente.

## Qual Caso se Aplica

Quando f(n) cresce mais lentamente que n elevado a log de a na base b, a recursão domina e a solução tem esse mesmo expoente. Quando os dois crescem à mesma taxa, a solução ganha um fator logarítmico extra.

Quando f(n) cresce mais rapidamente e satisfaz uma condição de regularidade, o trabalho extra domina e a solução segue f(n). Comparar os expoentes é suficiente para os exemplos polinomiais deste curso.

Uma verificação rápida em uma entrada pequena confirma que o expoente é plausível, mas o próprio teorema fornece a conclusão assintótica.

## Lendo o Expoente

O expoente de n na solução é o maior entre o log de a na base b e o expoente polinomial de f(n), com um desempate logarítmico. Muitas questões de prova pedem apenas esse expoente.

Por exemplo, duas metades com trabalho extra linear dão um expoente igual a um e um fator log extra, enquanto duas metades com trabalho extra quadrático dão um expoente igual a dois. A aritmética está nos expoentes, não nas constantes.

Pratique com vários ternos de a, b e f até que a comparação se torne automática.
