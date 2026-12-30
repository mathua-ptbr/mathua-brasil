# Convergência quadrática

Uma iteração converge quadraticamente quando o erro no passo seguinte é proporcional ao quadrado do erro atual. O número de dígitos corretos dobra a cada passo.

## A definição

\(e_{k+1}\le Ce_k^{2}\) próximo do limite. A constante \(C\) depende da segunda derivada e do condicionamento do jacobiano.

## Contagem de dígitos

Se o erro começa em \(10^{-1}\) e \(C\) é aproximadamente um, a sequência é \(10^{-1},10^{-2},10^{-4},10^{-8}\), de modo que seis passos atingem a precisão de máquina.

## Modos de falha

Uma raiz múltipla reduz a ordem para linear. Um jacobiano impreciso também destrói o termo quadrático e deixa, no melhor caso, convergência superlinear.

Para verificar sua compreensão, escreva a cota de erro, dobre os dígitos e reconheça uma raiz múltipla.

Dobrar os dígitos a cada passo é a assinatura de uma iteração de Newton correta.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
