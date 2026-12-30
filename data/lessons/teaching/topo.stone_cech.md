# Compactificação de Stone-Cech

**Compactificação de Stone-Cech:** Para $X$ de Tychonoff, a maior compactificação $\beta X$: toda função contínua $f:X\to K$ em um espaço compacto de Hausdorff $K$ se estende de modo único a $\beta X$. Para $X$ discreto, os pontos de $\beta X$ são ultrafiltros.

## Resolvido: a propriedade universal

Estenda $f:\mathbb{N}\to[0, 1]$ a $\beta\mathbb{N}$:

1. $\mathbb{N}$ é discreto, logo de Tychonoff, então $\beta\mathbb{N}$ existe com $\mathbb{N}$ denso nele.
2. $[0, 1]$ é compacto de Hausdorff, então a universalidade fornece uma extensão contínua única $F:\beta\mathbb{N}\to[0, 1]$.
3. A unicidade decorre da densidade: duas extensões que coincidem em $\mathbb{N}$ coincidem em toda parte.

Assim, $\beta X$ é a maior no sentido de que todas as aplicações em espaços compactos de Hausdorff fatoram por ela.

## Resolvido: o crescimento de beta N

Descreva o restante $\mathbb{N}^*=\beta\mathbb{N}$ menos $\mathbb{N}$:

1. Os ultrafiltros livres sobre $\mathbb{N}$ são os novos pontos; os ultrafiltros principais são os inteiros antigos.
2. O restante é não vazio, compacto e enorme: $\beta\mathbb{N}$ tem uma quantidade duplamente exponencial de pontos.
3. Portanto, $\beta\mathbb{R}$ é ainda maior, e nenhum dos dois é metrizável.

Assim, as compactificações de Stone-Cech são gigantescas: um espaço enumerável ganha uma coroa vasta.

## Resolvido: quem é compactificado

Teste quais espaços admitem uma compactificação de Hausdorff:

1. Se $X$ está contido em algum $K$ compacto de Hausdorff, ele herda a regularidade completa de $K$.
2. Reciprocamente, todo $X$ de Tychonoff se imerge em seu próprio $\beta X$.
3. Portanto, ser completamente regular (Tychonoff) é exatamente a condição de imersibilidade.

Assim, Tychonoff significa compactificável: $\beta X$ é o lar compacto de Hausdorff universal.
