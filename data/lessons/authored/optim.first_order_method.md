# Métodos de primeira ordem em escala

Um método de primeira ordem usa apenas gradientes, então cada iteração custa tempo linear e memória constante além das variáveis.

## Iterações baratas

Um gradiente custa aproximadamente o mesmo que um produto matriz-vetor. Nenhuma fatoração é formada, então o custo por passo permanece linear no tamanho do problema.

## Memória

Além das variáveis e de um ou dois vetores, o método precisa de pouco armazenamento. É isso que permite executá-lo em modelos grandes demais para fatorar.

## Convergência

O número de iterações cresce com o número de condição. Um problema bem condicionado converge rapidamente e um mal condicionado precisa de aceleração ou pré-condicionamento.

Para verificar seu entendimento, calcule o custo de um gradiente, conte os vetores e leia o número de condição.

Os métodos de primeira ordem trocam o número de iterações pelo custo por iteração.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
