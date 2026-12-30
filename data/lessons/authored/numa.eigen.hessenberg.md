# Redução de Hessenberg

A redução de Hessenberg zera todas as entradas abaixo da primeira subdiagonal por meio de transformações de similaridade. O espectro não muda, e o algoritmo QR torna-se muito mais barato.

## Transformações de similaridade

Aplicar \(Q^{-1}AQ\) com um \(Q\) ortogonal preserva os autovalores e a simetria. Um único refletor de Householder zera todo um segmento de coluna de uma só vez.

## O custo

A redução direta custa cerca de \(\tfrac{10}{3}n^{3}\) operações, a mesma ordem de uma fatoração LU densa. Esse custo é pago uma única vez, antes de qualquer iteração começar.

## Por que Hessenberg

Cada passo do QR em uma matriz de Hessenberg custa \(O(n^{2})\), porque apenas a primeira subdiagonal é não nula. Uma matriz não reduzida custaria \(O(n^{3})\) por passo.

Para verificar seu entendimento, aplique uma transformação de similaridade, conte os flops da redução e conte o custo do passo do QR.

A redução altera a representação e nunca os autovalores.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não convergir, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
