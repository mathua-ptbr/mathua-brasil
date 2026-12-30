# Iteração de Jacobi

A iteração de Jacobi atualiza cada bloco a partir da iteração anterior. As atualizações são independentes, então o método se paraleliza entre os blocos.

## Atualizações simultâneas

Cada bloco é resolvido usando os valores do final da varredura anterior. Nenhum bloco enxerga um valor produzido durante a varredura atual.

## A matriz de iteração

Um sistema linear se decompõe em uma parte diagonal e o restante. A matriz de iteração é o inverso da diagonal multiplicado pelo restante.

## Raio espectral

O método converge exatamente quando o raio espectral da matriz de iteração é menor que um. A dominância diagonal é uma condição suficiente barata.

Para verificar seu entendimento, some as magnitudes fora da diagonal em uma linha, aplique uma varredura e leia a iteração anterior.

O preço da independência é uma convergência mais lenta do que uma varredura sequencial. O ganho é que cada bloco pode ser executado ao mesmo tempo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
