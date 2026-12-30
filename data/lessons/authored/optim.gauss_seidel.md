# Iteração de Gauss-Seidel

O método de Gauss-Seidel usa cada novo valor assim que ele é calculado. A ordem sequencial geralmente reduz pela metade o número de iterações do método de Jacobi.

## Atualizações sequenciais

O primeiro bloco usa a varredura anterior, o segundo usa o novo primeiro bloco, e assim por diante. A informação percorre toda a varredura.

## A decomposição triangular

A decomposição mantém o triângulo inferior à esquerda e o triângulo superior estrito à direita. A matriz de iteração é o inverso do triângulo inferior multiplicado pelo superior.

## Comparação com Jacobi

Ambos os métodos convergem para os mesmos sistemas diagonalmente dominantes. O método de Gauss-Seidel normalmente precisa de menos varreduras, mas não pode ser paralelizado entre blocos.

Para verificar sua compreensão, use os valores mais recentes da varredura atual, aplique varreduras até que o resíduo seja pequeno e conte as varreduras de Jacobi.

A ordem da varredura faz parte do algoritmo. Reordenar os blocos altera os iterados, ainda que o ponto fixo seja o mesmo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
