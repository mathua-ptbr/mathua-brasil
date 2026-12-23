# Funções trigonométricas a partir de exponenciais

A fórmula de Euler \(e^{i\theta} = \cos\theta + i\sin\theta\) fornece a forma exponencial de um número complexo. Somando e subtraindo a fórmula em \(\theta\) e em \(-\theta\), isolamos o cosseno e o seno.

## Cosseno como uma média

Somando as duas fórmulas: \(e^{i\theta} + e^{-i\theta} = 2\cos\theta\), pois os termos em seno se cancelam e os cossenos se somam. Assim, \(\cos\theta = \frac{e^{i\theta} + e^{-i\theta}}{2}\).

Essa é a identidade a saber: o cosseno é a parte par da exponencial, sua média sob \(\theta \mapsto -\theta\).

## Seno como uma diferença

Subtraindo: \(e^{i\theta} - e^{-i\theta} = 2i\sin\theta\), logo \(\sin\theta = \frac{e^{i\theta} - e^{-i\theta}}{2i}\). O \(2i\) no denominador é a parte fácil de se perder.

O seno é a parte ímpar da exponencial, e o \(i\) extra é o que torna o resultado real para \(\theta\) real.

## A fórmula de Euler por trás de ambas

Ambas as identidades são a fórmula de Euler lida duas vezes, e são o caminho padrão da trigonometria para as exponenciais: um produto de senos e cossenos se torna uma soma de exponenciais, e é por isso que as identidades trigonométricas se simplificam tão bem nessa forma.

Para argumentos complexos, as mesmas fórmulas definem \(\cos z\) e \(\sin z\), e então elas são ilimitadas, ao contrário de suas restrições reais.
