# Funções geradoras de momentos

**Função geradora de momentos:** $M(t) = E[e^{tX}]$, definida para os valores de $t$ em que a esperança é finita. Suas derivadas em zero são os momentos de $X$.

## Gerando os momentos

Expandindo $e^{tX}$ como uma série de potências e tomando as esperanças termo a termo, mostra-se que o coeficiente de $t^n/n!$ é o $n$-ésimo momento. Derivar $n$ vezes em zero, portanto, extrai esse momento. A função é chamada de geradora porque uma única expressão codifica toda a sequência de momentos, quando a série converge em torno de zero.

## Resolvido: lendo a normal

A distribuição normal com média $\mu$ e variância $\sigma^2$ tem $M(t) = e^{\mu t + \sigma^2 t^2/2}$. Lendo o expoente, o coeficiente de $t$ é a média e o dobro do coeficiente de $t^2$ é a variância. Para $M(t) = e^{2t + 2t^2}$ a média é dois e a variância é quatro, o que pode ser confirmado derivando duas vezes em zero.

## Somas de variáveis independentes

Se duas variáveis independentes têm funções geradoras de momentos $M_X$ e $M_Y$, então sua soma tem $M_X M_Y$, porque a exponencial de uma soma se fatora e a independência separa a esperança. Isso transforma a distribuição de uma soma em um produto de funções, que é como se mostra que as famílias binomial, de Poisson e normal são fechadas sob as somas apropriadas.
