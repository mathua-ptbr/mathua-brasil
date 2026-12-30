# Variedades Topológicas

**Variedade topológica:** Um espaço de Hausdorff, segundo-enumerável e localmente euclidiano: todo ponto tem uma vizinhança homeomorfa a $\mathbb{R}^n$. A dimensão $n$ é um invariante topológico.

## Resolvido: a circunferência como 1-variedade

Cubra $S^1$ com vizinhanças euclidianas:

1. Remova o ponto 1: o arco restante é aplicado homeomorficamente em $\mathbb{R}$ por projeção estereográfica.
2. Gire: remover qualquer outro ponto fornece uma segunda carta que cobre o ponto 1 que faltava.
3. Todo ponto está em alguma carta, logo $S^1$ é localmente euclidiana de dimensão 1.

Assim, a circunferência é uma 1-variedade compacta: localmente um intervalo, globalmente um laço.

## Resolvido: a esfera como 2-variedade

Cubra $S^2$ da mesma forma:

1. Remova o polo norte: a projeção estereográfica fornece um homeomorfismo com o plano $\mathbb{R}^2$.
2. Remova o polo sul para obter uma segunda carta que cobre o polo norte.
3. Ambas as cartas são pedaços euclidianos, logo $S^2$ é localmente $\mathbb{R}^2$.

Assim, a esfera é uma 2-variedade compacta, e o toro $T^2=S^1\times S^1$ é outra: produtos de variedades são variedades.

## Quando a euclidianidade local falha

Teste a cruz (duas retas que se encontram na origem) no plano:

1. Apague o ponto de cruzamento: o restante tem quatro componentes.
2. Apagar qualquer ponto de $\mathbb{R}$ deixa no máximo duas componentes.
3. Nenhuma vizinhança do cruzamento é homeomorfa a $\mathbb{R}$, logo a cruz não é uma 1-variedade.

Assim, pontos de ramificação impedem que o espaço seja uma variedade: ser localmente euclidiano significa que não são permitidas junções.
