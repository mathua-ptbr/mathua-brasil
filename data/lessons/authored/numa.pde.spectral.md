# Métodos espectrais

Os métodos espectrais representam a solução em uma base global de funções suaves. Para dados suaves, o erro decai mais rápido do que qualquer potência do espaçamento da malha.

## Base global

Os modos de Fourier são adequados a problemas periódicos; os polinômios de Chebyshev são adequados a intervalos limitados. Os coeficientes são calculados por uma transformada.

## Convergência

O erro decai exponencialmente quando a solução é analítica. Uma descontinuidade destrói a taxa e produz oscilações de Gibbs.

## Custo

Uma transformada custa \(O(N\log N)\) com a FFT, e uma derivada é uma multiplicação diagonal no espaço dos coeficientes. O operador denso nunca é formado.

Para verificar sua compreensão, escolha modos de Fourier, declare o decaimento exponencial e use a FFT.

A precisão espectral é uma recompensa pela suavidade e é retirada sem aviso.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
