# A equação da onda em uma dimensão

A equação da onda descreve uma corda vibrante cujas soluções viajam sem mudar de forma.

## A forma de onda viajante

Com velocidade unitária a equação é \(u_{tt}=u_{xx}\), cuja solução geral é \(f(x-t)+g(x+t)\).

Um perfil se move para a direita e o outro para a esquerda, ambos com velocidade 1. Cada um resolve a equação por si só.

Tome \(f(x)=x^{2}\). Então \(f(x-t)=(x-t)^{2}\) tem segunda derivada em relação ao tempo igual a 2 e segunda derivada em relação ao espaço igual a 2, logo resolve a equação.

## A fórmula de D'Alembert

A solução com posição inicial \(p\) e velocidade \(v\) é \(\frac{p(x-t)+p(x+t)}{2}+\frac{1}{2}\int_{x-t}^{x+t}v(s)\,ds\).

A primeira parte divide a forma inicial em duas metades. A segunda integra a velocidade. Com velocidade nula e \(p(x)=\sin x\) a fórmula dá \(\sin x\cos t\).

Em \(x=\pi/6\) e \(t=\pi/3\) os fatores são 0,5 e 0,5, logo \(u=0,25\).

## Um perfil inicial resolvido

Uma corda solta a partir do repouso mantém sua forma e oscila no lugar, pois as duas metades viajam e depois se recombinam.

Para o perfil senoidal o valor no instante zero é \(\sin x\), como esperado. O pico cai de 1 para 0,5 em \(t=\pi/3\).

Uma corda pinçada se comporta de modo diferente, porque seu canto se divide em dois cantos viajantes.

As duas descrições coincidem em todos os pontos. A escolha entre elas é uma questão de conveniência.
