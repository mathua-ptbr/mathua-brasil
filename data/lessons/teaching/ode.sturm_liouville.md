# Teoria de Sturm-Liouville

**Sturm-Liouville:** $(py')' + (\lambda w - q)y = 0$ com condições de contorno separadas. O operador é autoadjunto em relação ao peso $w$: autovalores reais $\lambda_n$, autofunções $w$-ortogonais, espectro discreto, base completa.

## Resolvido: modos de y'' + λy = 0

Resolva $y'' + \lambda y = 0$ com $y(0) = y(\pi) = 0$:
1. Solução geral: $y = A\cos(\sqrt{\lambda}\,x) + B\sin(\sqrt{\lambda}\,x)$.
2. $y(0) = 0$ elimina o cosseno: $A = 0$.
3. $y(\pi) = B\sin(\sqrt{\lambda}\,\pi) = 0$ com $B \neq 0$ força $\sqrt{\lambda} = n$, logo $\lambda_n = n^2$ com autofunção $\sin(nx)$.

Assim, o contorno quantiza $\lambda$: apenas os quadrados $1, 4, 9, \dots$ ressoam.

## Resolvido: ortogonalidade de sen x e sen 2x

Verifique $\int_0^{\pi} \sin x \sin 2x \, dx$:
1. Produto para soma: $\sin x \sin 2x = (\cos x - \cos 3x)/2$.
2. Integre: $[\sin x/1 - \sin 3x/3]_0^{\pi} / 2 = 0$.
3. Logo, modos distintos são ortogonais; o produto interno com $w = 1$ elimina os termos cruzados.

Assim, a expansão em autofunções funciona exatamente como uma série de Fourier: projete, depois some.

## Espectro autoadjunto

A autoadjunção torna todo autovalor real e as autofunções de autovalores distintos ortogonais. Em um intervalo finito com condições separadas, o espectro é uma escada discreta infinita $\lambda_1 < \lambda_2 < \cdots$, completa o suficiente para expandir qualquer função razoável; a equação de Legendre ($p = 1 - x^2$) é o membro clássico.
