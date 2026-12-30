# Monte Carlo Hamiltoniano

O Monte Carlo Hamiltoniano amplia o alvo com uma variável de momento e simula a dinâmica hamiltoniana. Os gradientes conduzem a proposta ao longo de conjuntos de nível, de modo que as propostas são muito menos aleatórias do que em uma caminhada aleatória.

## Passos do leapfrog

Cada passo do leapfrog calcula o gradiente uma vez. Uma trajetória de \(L\) passos custa, portanto, \(L\) cálculos de gradiente.

## A razão de aceitação

A correção de Metropolis compara a hamiltoniana inicial e a final. A conservação de energia faz com que essa razão fique próxima de um para um tamanho de passo estável.

## Tamanho do passo e comprimento da trajetória

Um tamanho de passo pequeno reduz o erro de discretização, mas exige mais passos. O critério de ausência de meia-volta escolhe o comprimento da trajetória de forma adaptativa.

Para verificar sua compreensão, conte as chamadas ao gradiente, compare as energias e equilibre o tamanho do passo.

A dinâmica hamiltoniana transforma a informação do gradiente em propostas distantes e bem aceitas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
