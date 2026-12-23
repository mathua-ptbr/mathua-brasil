# O teste t para duas amostras

O teste t para duas amostras compara as médias de dois grupos independentes. Ele pergunta se a diferença observada é maior do que a diferença esperada apenas pela variação amostral.

## Duas amostras independentes

A hipótese nula afirma que as duas médias populacionais são iguais. A hipótese alternativa afirma que elas diferem, ou afirma que uma é maior do que a outra.

A independência é importante. Uma medição no primeiro grupo não deve estar emparelhada com uma medição no segundo grupo. Observações emparelhadas exigem o teste t pareado.

## O erro padrão da diferença

Cada média amostral tem seu próprio erro padrão. Para desvios padrão amostrais $s_1$ e $s_2$ com tamanhos de amostra $n_1$ e $n_2$, o erro padrão da diferença é

$$SE = \sqrt{\frac{s_1^2}{n_1} + \frac{s_2^2}{n_2}}.$$

As variâncias se somam porque as duas amostras são independentes. Amostras maiores tornam o erro padrão menor.

## A estatística t para duas amostras

A estatística de teste é

$$t = \frac{\bar{x}_1 - \bar{x}_2}{SE}.$$

Os graus de liberdade agrupados para a forma de variâncias iguais são $n_1 + n_2 - 2$. Uma estatística t absoluta grande é evidência contra a hipótese nula.
