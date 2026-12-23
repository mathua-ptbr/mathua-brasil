# A estatística t para uma amostra

**estatística t:** $t = (\bar{x} - \mu_0)/(s/\sqrt{n})$ substitui o desvio padrão populacional desconhecido pelo desvio padrão amostral $s$. A distribuição de referência é a t de Student com $n - 1$ graus de liberdade, que tem caudas mais pesadas que a normal.

## Substituindo sigma por s

Usar $s$ acrescenta variabilidade, porque o próprio $s$ é estimado a partir da mesma amostra. A distribuição t leva em conta essa incerteza extra: ela é mais larga que a normal, especialmente para amostras pequenas, de modo que o mesmo valor de t é menos surpreendente que o mesmo valor de z.

## Resolvido: calculando t

1. Uma amostra de 9 tem média 54, média nula 50 e desvio padrão amostral 6.
2. O erro padrão é $6/\sqrt{9} = 2$.
3. Assim, $t = (54 - 50)/2 = 2$, a ser comparado com uma distribuição t com 8 graus de liberdade.

## Graus de liberdade e caudas mais pesadas

Os graus de liberdade são $n - 1$, um a menos que o tamanho da amostra, porque os desvios são medidos a partir da média estimada. À medida que $n$ cresce, a distribuição t se aproxima da normal, de modo que a distinção importa mais para amostras pequenas. Um teste t é o teste padrão para uma amostra sempre que $\sigma$ é desconhecido.
