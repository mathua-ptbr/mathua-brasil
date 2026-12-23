# A Transformação Integral de Probabilidade

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Uniforme a partir de qualquer FDA contínua

Se $X$ tem função de distribuição $F$ contínua, então

$$U=F(X)$$

tem distribuição uniforme no intervalo de zero a um. Esta é a transformação integral de probabilidade. A razão é que $F$ leva o suporte de $X$ no intervalo unitário e preserva a probabilidade acumulada.

O resultado falha em átomos. Uma variável discreta tem saltos em $F$, e a variável transformada não é contínua, então a conclusão de uniformidade precisa do caso contínuo.

## Simulando a partir de uma distribuição

A transformação funciona ao contrário para simulação. Sorteie $U$ uniforme no intervalo unitário e defina

$$X=F^{-1}(U).$$

Então $X$ tem distribuição $F$. Para uma variável exponencial com taxa $\lambda$, a função quantil é $x=-\ln(1-u)/\lambda$, então um sorteio uniforme se torna um sorteio exponencial após um logaritmo.

A inversa não precisa ter forma fechada. Inversão numérica, amostragem por rejeição ou algoritmos especializados são usados quando ela não tem.

## Verificando um modelo

A transformação também é um diagnóstico. Se uma distribuição ajustada está correta, as observações transformadas devem parecer uniformes. Um histograma ou um gráfico de quantis uniformes que se afasta da planura aponta para uma incompatibilidade nas caudas ou no centro.

A verificação não é uma prova, especialmente com uma amostra pequena, mas é uma maneira rápida de ver se um modelo ajustado é plausível antes de se escolher um teste formal.
