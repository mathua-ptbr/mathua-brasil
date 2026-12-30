# Rotações de Jacobi

O método de Jacobi conduz uma matriz simétrica à forma diagonal por meio de rotações no plano. Cada rotação anula um par fora da diagonal e mantém o espectro inalterado.

## Uma rotação

O ângulo é escolhido de modo que a entrada escolhada fora da diagonal se torne zero. A rotação atua apenas sobre as linhas e colunas \(p\) e \(q\), de modo que o restante da matriz permanece intocado.

## Uma varredura

Uma varredura aplica uma rotação a cada par fora da diagonal, de modo que realiza \(n(n-1)/2\) rotações. Varreduras repetidas convergem quadraticamente quando a matriz está próxima da forma diagonal.

## Garantias

Toda rotação é ortogonal, de modo que os autovalores são preservados exatamente em aritmética exata. O método é mais lento que o QR, mas notavelmente robusto.

Para verificar seu entendimento, escolha o ângulo de rotação, conte os pares e preserve o espectro.

Jacobi compra certeza com uma aritmética fácil de verificar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
