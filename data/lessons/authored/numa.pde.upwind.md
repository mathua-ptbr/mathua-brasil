# Diferenças upwind

O esquema de diferenças upwind (a favor do escoamento) toma a derivada espacial do lado de onde o escoamento vem. Ele mantém o esquema estável ao custo de uma difusão artificial.

## O estêncil

Para velocidade positiva, usa-se a diferença regressiva, de modo que o estêncil se inclina para montante. Para velocidade negativa, usa-se a diferença progressiva.

## Difusão numérica

O termo dominante de truncamento é \(\tfrac{c\Delta x}{2}(1-C)u_{xx}\), uma difusão proporcional ao tamanho da célula. Ele suaviza frentes mesmo quando o problema físico não tem nenhuma.

## Precisão

O esquema é de primeira ordem. Reconstruções upwind de ordem superior reduzem o borramento, mas podem produzir oscilações perto de descontinuidades.

Para verificar seu entendimento, leia a direção do escoamento, identifique o termo de truncamento e diga a ordem.

O upwind se inclina para o escoamento e paga pela estabilidade com o borramento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
