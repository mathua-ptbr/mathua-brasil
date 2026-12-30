# Kernels de função de base radial

O kernel de função de base radial depende apenas da distância entre pontos. Uma escala de comprimento define a rapidez com que a similaridade decai, e o kernel é positivo definido para toda escala positiva.

## A fórmula

O kernel é \(\exp(-\gamma\|x-y\|^2)\) para um \(\gamma\) positivo. À distância zero, seu valor é um.

## A escala de comprimento

Escrever \(\gamma=1/(2\sigma^2)\) faz de \(\sigma\) a escala de comprimento. Dobrar \(\sigma\) torna pontos distantes mais semelhantes.

## O espaço de características

O kernel se expande em um espaço de características de dimensão infinita. Essa expansão é o motivo pelo qual um conjunto de dados finito ainda pode ser separado por uma fronteira suave.

Para verificar seu entendimento, calcule o valor à distância zero, converta gama em sigma e nomeie a dimensão.

O kernel RBF mede a similaridade com uma protuberância gaussiana em torno de cada ponto.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
