# O teorema da divergência

## Fluxo através de uma superfície fechada

O teorema da divergência transforma o fluxo total através de uma superfície fechada em uma integral de volume da divergência:

\[\iint_S \mathbf{F} \cdot d\mathbf{S} = \iiint_V \nabla \cdot \mathbf{F}\,dV.\]

É o análogo tridimensional do teorema de Green, e os dois são a mesma afirmação lida sobre uma superfície e em um plano.

## Uma caixa

Para um campo linear \((x, 2y, 3z)\) a divergência é \(1 + 2 + 3 = 6\), uma constante. Sobre uma caixa com lados 2, 3 e 4 o volume é 24, então o fluxo é \(6 \times 24 = 144\).

Uma divergência constante transforma a integral de volume em um produto, e é por isso que vale a pena usar o teorema em um campo linear mesmo quando cada face poderia ser calculada separadamente.

## O que o teorema diz

A divergência em um ponto é o fluxo por unidade de volume através de uma pequena caixa ao seu redor, então somar sobre todo o sólido conta as contribuições internas duas vezes, uma na entrada e uma na saída, e elas se cancelam. Apenas a fronteira sobrevive, e é isso que o teorema afirma.

O mesmo cancelamento aparece sempre que uma derivada é integrada: o interior desaparece e a resposta vive na borda.
