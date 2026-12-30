# O fenômeno de Runge

O fenômeno de Runge mostra que a interpolação de grau elevado em nós igualmente espaçados pode oscilar violentamente perto dos extremos.

## Nós igualmente espaçados

Com \(n+1\) nós igualmente espaçados há \(n\) subintervalos. Os nós se aglomeram perto do centro quando medidos em relação aos extremos.

O erro de interpolação depende da distribuição dos nós, não apenas do número de nós.

Os dois extremos são sempre incluídos, e o espaçamento interno é uniforme.

## Oscilações nos extremos

Para a função de Runge \(1/(1+25x^2)\), o interpolante desenvolve grandes oscilações perto de \(x=\pm1\) à medida que o grau cresce.

As oscilações podem crescer mesmo que a função seja suave. Acrescentar mais nós igualmente espaçados pode piorar o erro máximo.

O efeito não é um erro de arredondamento. Ele vem da própria fórmula de interpolação.

## Escolhendo nós melhores

Os nós de Chebyshev se aglomeram perto dos extremos e controlam a oscilação. Eles tornam a interpolação de grau elevado estável para funções suaves.

A interpolação por partes com peças de grau baixo é outro remédio. Ela evita um único polinômio de grau elevado.

A escolha dos nós é uma decisão de projeto, não um detalhe de implementação.
