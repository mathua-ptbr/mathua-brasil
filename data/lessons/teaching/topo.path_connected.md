# Espaços Conexos por Caminhos

**Conexo por caminhos:** $X$ é conexo por caminhos se quaisquer dois pontos $x,y$ se ligam por um caminho contínuo $p:[0, 1]\to X$ com $p(0)=x$ e $p(1)=y$. Todo espaço conexo por caminhos é conexo; a recíproca é falsa.

## Resolvido: intervalos são conexos por caminhos

Ligue $x$ e $y$ em $(0, 1)$:

1. Defina $p(t)=(1-t)x+ty$, o segmento de reta entre eles.
2. Cada $p(t)$ permanece estritamente entre $x$ e $y$, logo dentro de $(0, 1)$.
3. $p$ é contínua com $p(0)=x$ e $p(1)=y$.

Assim, os intervalos são conexos por caminhos por meio de caminhos lineares, e a mesma fórmula funciona em $\mathbb{R}^n$.

## Resolvido: o plano perfurado permanece conexo por caminhos

Ligue dois pontos em $\mathbb{R}^2$ menos a origem:

1. Se o segmento de reta não passa pela origem, tome-o.
2. Caso contrário, faça um desvio: viaje de $x$ para fora até um círculo que contorne a origem, percorra um arco ao redor e depois siga em direção a $y$.
3. O desvio é uma concatenação de caminhos contínuos, logo um caminho no plano perfurado.

Assim, remover um único ponto não desconecta por caminhos: contorne o buraco.

## Quando conexo não implica conexo por caminhos

Examine a curva seno do topólogo $S=\{(x,\sin(1/x)):x>0\}$ mais o seu segmento limite $L=\{0\}\times[-1, 1]$:

1. $S$ união $L$ é conexo: $L$ é formado por pontos de acumulação de $S$.
2. Qualquer caminho de $S$ para $L$ teria de oscilar infinitamente rápido ao se aproximar de $L$, quebrando a continuidade no ponto final.
3. Logo, nenhum caminho liga a curva ao segmento, embora nenhuma separação aberta os separe.

Portanto, conexo por caminhos é estritamente mais forte: este espaço é conexo mas não é conexo por caminhos, e $\mathbb{Q}$ não é nem um nem outro.
